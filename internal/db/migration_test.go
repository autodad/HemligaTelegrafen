package db

// migration_test.go – säkerheten vid uppgradering: en databas som är
// migrerad fram till 003 (gammal produktionsdatabas) ska få 004 tillämpad
// utan att tappa data, och en redan migrerad databas ska vara orörd.

import (
	"database/sql"
	"errors"
	"path/filepath"
	"testing"
	"time"
)

// buildLegacyDB skapar en databas med schemat från migration 001–003
// (utan moderator-/filterkolumner) och markera i schema_migrations att
// exakt de tre migreringarna är tillämpade – precis som en databas som
// skapats av en äldre version av programmet.
func buildLegacyDB(t *testing.T, path string) {
	t.Helper()
	handle, err := sql.Open("sqlite", "file:"+path+"?_pragma=busy_timeout(5000)")
	if err != nil {
		t.Fatal(err)
	}
	defer handle.Close()
	stmts := []string{
		`CREATE TABLE schema_migrations (name TEXT PRIMARY KEY, applied_at TEXT NOT NULL DEFAULT (datetime('now')))`,
		`INSERT INTO schema_migrations (name) VALUES ('001_init.sql'), ('002_difficulty.sql'), ('003_avatar.sql')`,
		`CREATE TABLE users (
			id            INTEGER PRIMARY KEY AUTOINCREMENT,
			username      TEXT    NOT NULL COLLATE NOCASE UNIQUE,
			password_hash TEXT    NOT NULL,
			created_at    TEXT    NOT NULL DEFAULT (datetime('now')),
			difficulty    TEXT    NOT NULL DEFAULT 'nyborjare',
			avatar        TEXT    NOT NULL DEFAULT ''
		)`,
		`CREATE TABLE messages (
			id           INTEGER PRIMARY KEY AUTOINCREMENT,
			sender_id    INTEGER NOT NULL,
			recipient_id INTEGER NOT NULL,
			body_text    TEXT    NOT NULL,
			morse        TEXT    NOT NULL,
			created_at   TEXT    NOT NULL DEFAULT (datetime('now')),
			read_at      TEXT,
			decoded_at   TEXT
		)`,
		`INSERT INTO users (username, password_hash, difficulty, avatar) VALUES ('gammal', 'hash', 'agent', 'dino_agent')`,
		`INSERT INTO messages (sender_id, recipient_id, body_text, morse) VALUES (1, 1, 'HEJ', '.... . .---')`,
	}
	for _, s := range stmts {
		if _, err := handle.Exec(s); err != nil {
			t.Fatalf("gammalt schema: %v", err)
		}
	}
}

func TestMigration004UpgradesLegacyDatabase(t *testing.T) {
	path := filepath.Join(t.TempDir(), "upgrade.db")
	buildLegacyDB(t, path)

	handle, err := Open(path) // ska tillämpa 004 och logga det
	if err != nil {
		t.Fatalf("migrering av gammal databas misslyckades: %v", err)
	}
	defer handle.Close()

	// Befintlig data får aldrig tappas bort.
	u, _, err := GetUserByUsername(handle, "gammal")
	if err != nil || u.Username != "gammal" || u.Avatar != "dino_agent" || u.Difficulty != "agent" {
		t.Fatalf("gammal agent ska vara intakt: %v %+v", err, u)
	}
	if u.IsModerator {
		t.Error("befintlig agent ska inte bli moderator av migrationen")
	}
	if u.MutedUntil != "" {
		t.Error("befintlig agent ska inte vara tystad av migrationen")
	}
	msgs, err := ListRecentMessages(handle, 10)
	if err != nil || len(msgs) != 1 || msgs[0].BodyText != "HEJ" {
		t.Fatalf("gammalt telegram ska vara intakt: %v %+v", err, msgs)
	}

	// Nya kolumner och tabeller finns.
	var n int
	if err := handle.QueryRow(`SELECT COUNT(*) FROM filter_words`).Scan(&n); err != nil {
		t.Fatalf("filter_words saknas: %v", err)
	}
	if n < 10 {
		t.Errorf("startlistan med filterord saknas (fick %d ord)", n)
	}
	// (QueryRow i stället för Query – en läckt *Rows skulle med
	// SetMaxOpenConns(1) låsa hela anslutningspoolen.)
	var probe string
	if err := handle.QueryRow(`SELECT agent_name FROM moderation_events LIMIT 1`).Scan(&probe); err != nil && !errors.Is(err, sql.ErrNoRows) {
		t.Errorf("moderation_events saknas: %v", err)
	}

	// Tystnad och moderator kan sättas och läsas tillbaka.
	if err := SetModerator(handle, "gammal", true); err != nil {
		t.Fatal(err)
	}
	u2, err := GetUserByID(handle, u.ID)
	if err != nil || !u2.IsModerator {
		t.Fatalf("moderatorflagga: %v %+v", err, u2)
	}
	future := MuteUntilFormat(time.Now().Add(time.Hour))
	if err := SetMuted(handle, "gammal", &future); err != nil {
		t.Fatal(err)
	}
	if got, _ := MutedUntilByID(handle, u.ID); got == "" {
		t.Error("tystad agent ska ha aktiv tystnad")
	}
	if err := SetMuted(handle, "gammal", nil); err != nil {
		t.Fatal(err)
	}
	if got, _ := MutedUntilByID(handle, u.ID); got != "" {
		t.Error("släppt agent ska inte vara tystad")
	}

	// Ordfilter: lägg till, hitta dubblering, ta bort.
	added, err := AddFilterWord(handle, "testord")
	if err != nil || !added {
		t.Fatalf("nytt ord: %v %v", added, err)
	}
	if added, err := AddFilterWord(handle, "TESTORD"); err != nil || added {
		t.Fatalf("dubbelt ord ska ignoreras: %v %v", added, err)
	}
	if err := DeleteFilterWord(handle, "testord"); err != nil {
		t.Fatal(err)
	}
	if err := DeleteFilterWord(handle, "testord"); !errors.Is(err, ErrNotFound) {
		t.Errorf("borttagning av saknat ord ska ge ErrNotFound, fick %v", err)
	}
}

func TestMigrationsAreIdempotent(t *testing.T) {
	path := filepath.Join(t.TempDir(), "idem.db")
	handle, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	id, _ := CreateUser(handle, "agent1", "hash")
	if err := UpdateUserDifficulty(handle, id, "agent"); err != nil {
		t.Fatal(err)
	}
	if err := handle.Close(); err != nil {
		t.Fatal(err)
	}

	// Ny öppning av SAMMA databas: inga migreringar ska köras igen,
	// inga fel ska uppstå och ingen data ska försvinna.
	handle2, err := Open(path)
	if err != nil {
		t.Fatalf("omöppning: %v", err)
	}
	defer handle2.Close()
	var n int
	if err := handle2.QueryRow(`SELECT COUNT(*) FROM schema_migrations`).Scan(&n); err != nil {
		t.Fatal(err)
	}
	if n != 4 {
		t.Errorf("fyra migreringar ska vara registrerade, fick %d", n)
	}
	u, err := GetUserByID(handle2, id)
	if err != nil || u.Difficulty != "agent" {
		t.Fatalf("data ska finnas kvar efter omöppning: %v %+v", err, u)
	}
	words, _ := FilterWords(handle2)
	if len(words) < 10 {
		t.Errorf("startlistan ska inte dubbleras eller tappas, fick %d ord", len(words))
	}
}
