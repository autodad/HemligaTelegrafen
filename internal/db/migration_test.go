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
		`INSERT INTO messages (sender_id, recipient_id, body_text, morse) VALUES (1, 1, '[Meddelandet borttaget av radiooperatören]', '-')`,
		`INSERT INTO users (username, password_hash, difficulty) VALUES ('aspirant', 'hash2', 'aspirant')`,
		// Gammal level_progress (utan svårighetsgrad) – ska bäras över till
		// respektive agents NUVARANDE svårighetsgrad av migration 005.
		`CREATE TABLE level_progress (
			user_id       INTEGER NOT NULL,
			level_id      INTEGER NOT NULL,
			mode          TEXT    NOT NULL,
			completions   INTEGER NOT NULL DEFAULT 0,
			best_stars    INTEGER NOT NULL DEFAULT 0,
			best_accuracy INTEGER NOT NULL DEFAULT 0,
			updated_at    TEXT    NOT NULL DEFAULT (datetime('now')),
			PRIMARY KEY (user_id, level_id, mode)
		)`,
		`INSERT INTO level_progress (user_id, level_id, mode, completions, best_stars) VALUES (1, 2, 'send', 3, 2), (2, 1, 'listen', 7, 3)`,
		`CREATE TABLE badges (
			user_id   INTEGER NOT NULL,
			badge_key TEXT    NOT NULL,
			earned_at TEXT    NOT NULL DEFAULT (datetime('now')),
			PRIMARY KEY (user_id, badge_key)
		)`,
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

	// Gamla notiser om borttagna telegram städas bort (015), resten är kvar.
	var texts string
	if err := handle.QueryRow(`SELECT group_concat(body_text) FROM messages`).Scan(&texts); err != nil || texts != "HEJ" {
		t.Errorf("bara det riktiga telegrammet ska vara kvar: %v %q", err, texts)
	}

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

	// Gammalt framsteg bärs över till agentens nuvarande svårighetsgrad:
	// "gammal" (agent) behåller sina stjärnor i agent-spåret, "aspirant"
	// i aspirant-spåret – inget blandas och inget försvinner.
	rows, err := GetProgress(handle, 1, "agent")
	if err != nil || len(rows) != 1 || rows[0].LevelID != 2 || rows[0].BestStars != 2 || rows[0].Completions != 3 {
		t.Fatalf("gammal agents framsteg ska ligga i agent-spåret: %v %+v", err, rows)
	}
	rows, err = GetProgress(handle, 2, "aspirant")
	if err != nil || len(rows) != 1 || rows[0].LevelID != 1 || rows[0].BestStars != 3 || rows[0].Completions != 7 {
		t.Fatalf("aspirantens framsteg ska ligga i aspirant-spåret: %v %+v", err, rows)
	}
	if n, _ := LevelCompletions(handle, 1, 2, "agent"); n != 3 {
		t.Errorf("körningar ska följa med: %d", n)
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
	if n != 15 {
		t.Errorf("femton migreringar ska vara registrerade, fick %d", n)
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

// TestMigration007KeepsProgress: stjärnor och märken från gamla nivå 5
// (hela alfabetet) och 6 (meningar) ska följa med när nivån delas.
func TestMigration007KeepsProgress(t *testing.T) {
	path := filepath.Join(t.TempDir(), "split.db")
	handle, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	id, err := CreateUser(handle, "agent1", "hash")
	if err != nil {
		t.Fatal(err)
	}
	for level, stars := range map[int64]int{4: 3, 5: 2, 6: 1} {
		if err := UpsertProgress(handle, id, level, "aspirant", "send", stars, 80); err != nil {
			t.Fatal(err)
		}
	}
	for _, key := range []string{"level4", "level5", "level6"} {
		if _, err := GrantBadge(handle, id, key); err != nil {
			t.Fatal(err)
		}
	}
	// Låtsas att databasen står kvar på 006 och öppna den igen.
	if _, err := handle.Exec(`DELETE FROM schema_migrations WHERE name LIKE '007%'`); err != nil {
		t.Fatal(err)
	}
	handle.Close()
	if handle, err = Open(path); err != nil {
		t.Fatal(err)
	}
	defer handle.Close()

	for level, want := range map[int]int{4: 3, 5: 2, 6: 2, 7: 1} {
		if got, _, err := LevelStars(handle, id, level, "aspirant"); err != nil || got != want {
			t.Errorf("nivå %d: %d stjärnor (%v), vill ha %d", level, got, err, want)
		}
	}
	badges, _ := GetBadges(handle, id)
	if len(badges) != 4 {
		t.Errorf("märken = %v, vill ha level4–level7", badges)
	}
}

// TestMigration008GrantsMilestones: den som redan klarat en nivå många
// gånger får de nya märkena direkt, räknat per svårighetsgrad.
func TestMigration008GrantsMilestones(t *testing.T) {
	path := filepath.Join(t.TempDir(), "milestones.db")
	handle, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	id, err := CreateUser(handle, "agent1", "hash")
	if err != nil {
		t.Fatal(err)
	}
	run := func(level int64, difficulty, mode string, times int) {
		for i := 0; i < times; i++ {
			if err := UpsertProgress(handle, id, level, difficulty, mode, 3, 100); err != nil {
				t.Fatal(err)
			}
		}
	}
	run(5, "agent", "send", 4) // 4 + 4 i olika svårighetsgrader räcker inte
	run(5, "nyborjare", "send", 4)
	run(6, "agent", "send", 6) // 6 + 4 i samma svårighetsgrad ger ×5 och ×10
	run(6, "agent", "listen", 4)
	if _, err := GrantBadge(handle, id, "lvl4_m10"); err != nil {
		t.Fatal(err)
	}
	if _, err := handle.Exec(`DELETE FROM schema_migrations WHERE name LIKE '008%'`); err != nil {
		t.Fatal(err)
	}
	handle.Close()
	if handle, err = Open(path); err != nil {
		t.Fatal(err)
	}
	defer handle.Close()

	got := map[string]bool{}
	badges, _ := GetBadges(handle, id)
	for _, b := range badges {
		got[b] = true
	}
	for key, want := range map[string]bool{
		"lvl4_m5": true, "lvl5_m5": false, "lvl6_m5": true, "lvl6_m10": true, "lvl7_m10": false,
	} {
		if got[key] != want {
			t.Errorf("%s = %v, vill ha %v (%v)", key, got[key], want, badges)
		}
	}
}

// TestMigration012GrantsMedals: medaljen ges bara där alla 16 uppdrag är
// klarade i samma svårighetsgrad.
func TestMigration012GrantsMedals(t *testing.T) {
	path := filepath.Join(t.TempDir(), "medals.db")
	handle, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	id, err := CreateUser(handle, "agent1", "hash")
	if err != nil {
		t.Fatal(err)
	}
	for level := int64(1); level <= 8; level++ {
		for _, mode := range []string{"send", "listen"} {
			if err := UpsertProgress(handle, id, level, "nyborjare", mode, 1, 80); err != nil {
				t.Fatal(err)
			}
			if level == 8 && mode == "listen" {
				continue // ett uppdrag saknas som aspirant
			}
			if err := UpsertProgress(handle, id, level, "aspirant", mode, 3, 100); err != nil {
				t.Fatal(err)
			}
		}
	}
	if _, err := handle.Exec(`DELETE FROM schema_migrations WHERE name LIKE '012%'`); err != nil {
		t.Fatal(err)
	}
	handle.Close()
	if handle, err = Open(path); err != nil {
		t.Fatal(err)
	}
	defer handle.Close()
	badges, err := GetBadges(handle, id)
	if err != nil || len(badges) != 1 || badges[0] != "medal_nyborjare" {
		t.Errorf("märken = %v (%v), vill ha bara medal_nyborjare", badges, err)
	}
}
