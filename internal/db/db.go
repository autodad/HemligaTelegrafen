// Package db hanterar SQLite-anslutningen, migreringar och tabellåtkomst.
package db

import (
	"database/sql"
	"embed"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"

	_ "modernc.org/sqlite" // ren Go-SQLite, ingen CGO
)

//go:embed migrations/*.sql
var migrationsFS embed.FS

// Open öppnar SQLite-databasen (skapar katalogen vid behov), sänder pragmas
// för WAL/fremmande nycklar/busy-timeout och kör migreringarna.
func Open(path string) (*sql.DB, error) {
	if path != ":memory:" {
		if dir := filepath.Dir(path); dir != "" && dir != "." {
			if err := os.MkdirAll(dir, 0o755); err != nil {
				return nil, fmt.Errorf("skapa datakatalog: %w", err)
			}
		}
		if err := checkWritable(path); err != nil {
			return nil, err
		}
	}
	dsn := fmt.Sprintf("file:%s?_pragma=busy_timeout(5000)&_pragma=journal_mode(WAL)&_pragma=foreign_keys(1)&_pragma=synchronous(NORMAL)", path)
	handle, err := sql.Open("sqlite", dsn)
	if err != nil {
		return nil, err
	}
	// En anslutning räcker för denna app och undviker låskonflikter.
	handle.SetMaxOpenConns(1)
	if err := migrate(handle); err != nil {
		handle.Close()
		return nil, err
	}
	return handle, nil
}

// applyStmt kör ett enskilt uttalande. ALTER TABLE ... ADD COLUMN som
// redan är gjord (t.ex. om en kolumn lagts till manuellt i en äldre
// databas) är inte ett fel: den hoppas över så att migreringen ändå
// kan markeras som tillämpad.
func applyStmt(database *sql.DB, migration, stmt string) error {
	_, err := database.Exec(stmt)
	if err != nil && strings.HasPrefix(strings.ToUpper(strings.TrimSpace(stmt)), "ALTER TABLE") &&
		strings.Contains(strings.ToLower(err.Error()), "duplicate column name") {
		fmt.Printf("Migrering %s: kolumnen fanns redan – hoppar över.\n", migration)
		return nil
	}
	return err
}

func migrate(database *sql.DB) error {
	if _, err := database.Exec(`CREATE TABLE IF NOT EXISTS schema_migrations (
		name       TEXT PRIMARY KEY,
		applied_at TEXT NOT NULL DEFAULT (datetime('now'))
	)`); err != nil {
		return fmt.Errorf("schema_migrations: %w", err)
	}
	entries, err := migrationsFS.ReadDir("migrations")
	if err != nil {
		return err
	}
	names := make([]string, 0, len(entries))
	for _, e := range entries {
		if !e.IsDir() && strings.HasSuffix(e.Name(), ".sql") {
			names = append(names, e.Name())
		}
	}
	sort.Strings(names)
	for _, name := range names {
		var n int
		if err := database.QueryRow(`SELECT COUNT(*) FROM schema_migrations WHERE name = ?`, name).Scan(&n); err != nil {
			return err
		}
		if n > 0 {
			continue
		}
		content, err := migrationsFS.ReadFile("migrations/" + name)
		if err != nil {
			return err
		}
		if err := applyMigration(database, name, string(content)); err != nil {
			return err
		}
		fmt.Printf("Migrering tillämpad: %s\n", name)
	}
	return nil
}

// applyMigration kör en migreringsfil i EN transaktion: antingen läggs
// hela steget till, eller så lämnas databasen orörd (aldrig halvklar).
func applyMigration(database *sql.DB, name, content string) (err error) {
	if _, err = database.Exec(`BEGIN IMMEDIATE`); err != nil {
		return fmt.Errorf("migrering %s: påbörja transaktion: %w", name, err)
	}
	defer func() {
		if err != nil {
			database.Exec(`ROLLBACK`)
		}
	}()
	// Kommentarsrader tas bort FÖRE uppdelningen på ";" – annars kan ett
	// semikolon i en kommentar spränga isär ett uttalande.
	var cleaned []string
	for _, line := range strings.Split(content, "\n") {
		if strings.HasPrefix(strings.TrimSpace(line), "--") {
			continue
		}
		cleaned = append(cleaned, line)
	}
	for _, stmt := range strings.Split(strings.Join(cleaned, "\n"), ";") {
		stmt = strings.TrimSpace(stmt)
		if stmt == "" {
			continue
		}
		if err = applyStmt(database, name, stmt); err != nil {
			return fmt.Errorf("migrering %s: %w", name, err)
		}
	}
	if _, err = database.Exec(`INSERT INTO schema_migrations (name) VALUES (?)`, name); err != nil {
		return fmt.Errorf("migrering %s: markera tillämpad: %w", name, err)
	}
	if _, err = database.Exec(`COMMIT`); err != nil {
		return fmt.Errorf("migrering %s: slutför transaktion: %w", name, err)
	}
	return nil
}

// checkWritable ger ett begripligt fel när datamappen har fel ägare. SQLite
// svarar annars "out of memory (14)", som inte hjälper någon.
func checkWritable(path string) error {
	dir := filepath.Dir(path)
	probe, err := os.CreateTemp(dir, ".skrivtest-*")
	if err == nil {
		probe.Close()
		os.Remove(probe.Name())
		for _, name := range []string{path, path + "-wal", path + "-shm"} {
			f, ferr := os.OpenFile(name, os.O_RDWR, 0)
			if ferr == nil {
				f.Close()
			} else if !os.IsNotExist(ferr) {
				err = ferr
				break
			}
		}
	}
	if err != nil {
		return fmt.Errorf("kan inte skriva i datamappen %s som användare %d:%d. "+
			"Kör sh installera.sh eller se Felsökning i docs/INSTALLERA.md: %w", dir, os.Getuid(), os.Getgid(), err)
	}
	return nil
}
