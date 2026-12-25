package db

import (
	"database/sql"
	"errors"
	"path/filepath"
	"testing"
	"time"
)

func testDB(t *testing.T) (*sql.DB, func()) {
	t.Helper()
	path := filepath.Join(t.TempDir(), "test.db")
	handle, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	cleanup := func() { handle.Close() }
	return handle, cleanup
}

func TestUsers(t *testing.T) {
	handle, cleanup := testDB(t)
	defer cleanup()

	id, err := CreateUser(handle, "agent1", "hash1")
	if err != nil {
		t.Fatal(err)
	}
	if id <= 0 {
		t.Fatalf("ogiltigt id %d", id)
	}
	if _, err := CreateUser(handle, "AGENT1", "hash2"); !errors.Is(err, ErrTaken) {
		t.Fatalf("samma namn (skiftlägesokänsligt) ska ge ErrTaken, fick %v", err)
	}
	u, hash, err := GetUserByUsername(handle, "agent1")
	if err != nil || u.Username != "agent1" || hash != "hash1" {
		t.Fatalf("hämtning misslyckades: %v %q %q", err, u.Username, hash)
	}
	if u.Difficulty != "nyborjare" {
		t.Errorf("ny agent ska ha nyborjare som default, fick %q", u.Difficulty)
	}
	if _, _, err := GetUserByUsername(handle, "ghost"); !errors.Is(err, ErrNotFound) {
		t.Fatalf("saknad användare ska ge ErrNotFound, fick %v", err)
	}

	// Svårighetsgraden kan ändras och läsas tillbaka.
	if err := UpdateUserDifficulty(handle, id, "agent"); err != nil {
		t.Fatal(err)
	}
	u2, err := GetUserByID(handle, id)
	if err != nil || u2.Difficulty != "agent" {
		t.Fatalf("svårighetsgrad: %v %+v", err, u2)
	}
	if err := UpdateUserDifficulty(handle, id, "ogiltig"); err == nil {
		t.Error("ogiltig svårighetsgrad ska refuseras av CHECK-constraint")
	}
}

func TestSessions(t *testing.T) {
	handle, cleanup := testDB(t)
	defer cleanup()

	id, err := CreateUser(handle, "agent1", "hash")
	if err != nil {
		t.Fatal(err)
	}
	tokenHash := []byte("0123456789abcdef0123456789abcdef")
	if err := CreateSession(handle, tokenHash, id, "csrf123", time.Hour); err != nil {
		t.Fatal(err)
	}
	s, err := GetSession(handle, tokenHash)
	if err != nil || s.UserID != id || s.CSRF != "csrf123" {
		t.Fatalf("session: %v %+v", err, s)
	}
	// Utgången session ska tas bort.
	if err := CreateSession(handle, []byte("expired-token"), id, "x", -time.Hour); err != nil {
		t.Fatal(err)
	}
	if _, err := GetSession(handle, []byte("expired-token")); !errors.Is(err, ErrNotFound) {
		t.Fatalf("utgången session ska ge ErrNotFound, fick %v", err)
	}
	if err := DeleteSession(handle, tokenHash); err != nil {
		t.Fatal(err)
	}
	if _, err := GetSession(handle, tokenHash); !errors.Is(err, ErrNotFound) {
		t.Fatal("borttagen session ska inte finnas")
	}
}

func TestProgressAndBadges(t *testing.T) {
	handle, cleanup := testDB(t)
	defer cleanup()

	id, _ := CreateUser(handle, "agent1", "hash")
	if err := UpsertProgress(handle, id, 1, "nyborjare", "send", 2, 40); err != nil {
		t.Fatal(err)
	}
	if err := UpsertProgress(handle, id, 1, "nyborjare", "send", 3, 100); err != nil {
		t.Fatal(err)
	}
	rows, err := GetProgress(handle, id, "nyborjare")
	if err != nil || len(rows) != 1 {
		t.Fatalf("progress: %v %v", err, rows)
	}
	r := rows[0]
	if r.Completions != 2 || r.BestStars != 3 || r.BestAccuracy != 100 {
		t.Fatalf("upsert: %+v", r)
	}
	send, listen, err := LevelStars(handle, id, 1, "nyborjare")
	if err != nil || send != 3 || listen != 0 {
		t.Fatalf("LevelStars: %d %d %v", send, listen, err)
	}

	// Framsteg räknas per svårighetsgrad: agent-spåret är otestat.
	agentRows, err := GetProgress(handle, id, "agent")
	if err != nil || len(agentRows) != 0 {
		t.Fatalf("agent-spåret ska vara tomt: %v %v", err, agentRows)
	}
	if err := UpsertProgress(handle, id, 1, "agent", "send", 3, 100); err != nil {
		t.Fatal(err)
	}
	if n, _ := LevelCompletions(handle, id, 1, "nyborjare"); n != 2 {
		t.Errorf("nyborjare-körningar: %d", n)
	}
	if n, _ := LevelCompletions(handle, id, 1, "agent"); n != 1 {
		t.Errorf("agent-körningar: %d", n)
	}

	new1, err := GrantBadge(handle, id, "first_contact")
	if err != nil || !new1 {
		t.Fatalf("första utdelningen: %v %v", new1, err)
	}
	new2, err := GrantBadge(handle, id, "first_contact")
	if err != nil || new2 {
		t.Fatalf("andra utdelningen ska vara false: %v %v", new2, err)
	}
	badges, _ := GetBadges(handle, id)
	if len(badges) != 1 || badges[0] != "first_contact" {
		t.Fatalf("badges: %v", badges)
	}
}

func TestHideSecretMessage(t *testing.T) {
	handle, cleanup := testDB(t)
	defer cleanup()
	aid, _ := CreateUser(handle, "agent1", "hash")
	bid, _ := CreateUser(handle, "agent2", "hash")
	id, err := InsertSecretMessage(handle, aid, bid, "KHM", "-.- .... --", "caesar", "3", "HEJ")
	if err != nil {
		t.Fatal(err)
	}
	if err := HideMessage(handle, id, "BORTA", "-"); err != nil {
		t.Fatal(err)
	}
	m, err := GetMessageForRecipient(handle, id, bid)
	if err != nil || m.BodyText != "BORTA" || m.Cipher != "" || m.CipherKey != "" || m.PlainText != "" {
		t.Fatalf("ett borttaget telegram ska inte lämna något kvar: %v %+v", err, m)
	}
}

func TestMessages(t *testing.T) {
	handle, cleanup := testDB(t)
	defer cleanup()

	aid, _ := CreateUser(handle, "agent1", "hash")
	bid, _ := CreateUser(handle, "agent2", "hash")

	mid, err := InsertMessage(handle, aid, bid, "MORSE", "-- --- .-. ... .")
	if err != nil {
		t.Fatal(err)
	}

	// Avsändaren kan inte läsa mottagarens telegram.
	if _, err := GetMessageForRecipient(handle, mid, aid); !errors.Is(err, ErrNotFound) {
		t.Fatal("avsändaren ska inte ha tillgång till telegrammet")
	}
	n, err := UnreadCount(handle, bid)
	if err != nil || n != 1 {
		t.Fatalf("olästa: %d %v", n, err)
	}
	inbox, err := ListInbox(handle, bid)
	if err != nil || len(inbox) != 1 || inbox[0].Sender != "agent1" || inbox[0].Read {
		t.Fatalf("inkorg: %v %+v", err, inbox)
	}
	if err := MarkRead(handle, mid, bid); err != nil {
		t.Fatal(err)
	}
	if n, _ := UnreadCount(handle, bid); n != 0 {
		t.Fatal("läst telegram räknas inte som oläst")
	}
	if err := MarkDecoded(handle, mid, bid); err != nil {
		t.Fatal(err)
	}
	m, err := GetMessageForRecipient(handle, mid, bid)
	if err != nil || !m.Decoded || m.BodyText != "MORSE" {
		t.Fatalf("telegram: %v %+v", err, m)
	}
	sent, err := ListSent(handle, aid)
	if err != nil || len(sent) != 1 || sent[0].Recipient != "agent2" {
		t.Fatalf("skickade: %v %+v", err, sent)
	}
}
