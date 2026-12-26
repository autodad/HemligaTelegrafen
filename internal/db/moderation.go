package db

// moderation.go – barnskydds-data: moderatorer, tystning, ordfilter och
// logg över stoppade försök. Allt läggs på av migration 004 och hanteras
// av vuxna via /admin och /mod.

import (
	"database/sql"
	"errors"
	"time"
)

// sqlTime är formatet SQLite datetime('now') skriver (UTC).
const sqlTime = "2006-01-02 15:04:05"

// activeMutedUntil normaliserar muted_until: tomt om värdet saknas eller
// har passerat, annars tidsstämpeln (för visning "tystad till ...").
func activeMutedUntil(until sql.NullString) string {
	if !until.Valid || until.String == "" {
		return ""
	}
	t, err := time.ParseInLocation(sqlTime, until.String, time.UTC)
	if err != nil || !time.Now().UTC().Before(t) {
		return ""
	}
	return until.String
}

// SetModerator ger (eller tar) en agent moderatorrätten.
func SetModerator(database *sql.DB, username string, on bool) error {
	res, err := database.Exec(`UPDATE users SET is_moderator = ? WHERE username = ?`, boolInt(on), username)
	if err != nil {
		return err
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return ErrNotFound
	}
	return nil
}

// IsModeratorByID rapporterar om agenten är utsedd moderator.
func IsModeratorByID(database *sql.DB, userID int64) (bool, error) {
	var n int
	err := database.QueryRow(`SELECT is_moderator FROM users WHERE id = ?`, userID).Scan(&n)
	if errors.Is(err, sql.ErrNoRows) {
		return false, ErrNotFound
	}
	return n != 0, err
}

// SetMuted tystar en agent till ett klockslag (SQLite-format, UTC).
// nil = släpp fram igen (NULL).
func SetMuted(database *sql.DB, username string, until *string) error {
	var arg any
	if until != nil {
		arg = *until
	}
	res, err := database.Exec(`UPDATE users SET muted_until = ? WHERE username = ?`, arg, username)
	if err != nil {
		return err
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return ErrNotFound
	}
	return nil
}

// MutedUntilByID rapporterar tystnadsklockslaget om agenten är tystad
// just nu, annars tomt.
func MutedUntilByID(database *sql.DB, userID int64) (string, error) {
	var muted sql.NullString
	err := database.QueryRow(`SELECT muted_until FROM users WHERE id = ?`, userID).Scan(&muted)
	if errors.Is(err, sql.ErrNoRows) {
		return "", ErrNotFound
	}
	if err != nil {
		return "", err
	}
	return activeMutedUntil(muted), nil
}

// MuteUntilFormat formaterar en tidpunkt till SQLite-klockslag.
func MuteUntilFormat(t time.Time) string {
	return t.UTC().Format(sqlTime)
}

// boolInt SQLite-sanningsvärde: sant = 1.
func boolInt(b bool) int {
	if b {
		return 1
	}
	return 0
}

// ModMessage är ett telegram sett från moderatorns sida: samma data som
// mottagaren ser, plus avsändarens moderator-/tystnads-status.
type ModMessage struct {
	ID                int64
	Sender            string // visningsnamn, liksom Recipient
	SenderUsername    string // agentnamnet, för att tysta rätt agent
	SenderAvatar      string
	SenderMuted       string // tomt = får sända
	SenderIsMod       bool
	Recipient         string
	RecipientUsername string
	BodyText          string
	Morse             string
	CreatedAt         string
	Read              bool
	// Telegram från den hemliga radion: BodyText är den kodade texten.
	Cipher, CipherKey, PlainText string
}

const modMessageCols = `m.id, su.username, COALESCE(NULLIF(su.display_name, ''), su.username), su.avatar, su.muted_until, su.is_moderator,
	COALESCE(NULLIF(ru.display_name, ''), ru.username), ru.username, m.body_text, m.morse, m.created_at, (m.read_at IS NOT NULL),
	m.cipher, m.cipher_key, m.plain_text`

func scanModMessage(scan func(dest ...any) error) (*ModMessage, error) {
	var m ModMessage
	var muted sql.NullString
	if err := scan(&m.ID, &m.SenderUsername, &m.Sender, &m.SenderAvatar, &muted, &m.SenderIsMod,
		&m.Recipient, &m.RecipientUsername, &m.BodyText, &m.Morse, &m.CreatedAt, &m.Read,
		&m.Cipher, &m.CipherKey, &m.PlainText); err != nil {
		return nil, err
	}
	m.SenderMuted = activeMutedUntil(muted)
	return &m, nil
}

// ListRecentMessages ger de senaste telegrammen (alla agenter) för /mod.
func ListRecentMessages(database *sql.DB, limit int) ([]ModMessage, error) {
	rows, err := database.Query(`SELECT `+modMessageCols+`
		FROM messages m
		JOIN users su ON su.id = m.sender_id
		JOIN users ru ON ru.id = m.recipient_id
		ORDER BY m.created_at DESC, m.id DESC LIMIT ?`, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []ModMessage
	for rows.Next() {
		m, err := scanModMessage(rows.Scan)
		if err != nil {
			return nil, err
		}
		out = append(out, *m)
	}
	return out, rows.Err()
}

// DeleteMessage tar bort ett telegram helt. Det försvinner ur mottagarens
// inkorg och ur avsändarens lista över sända telegram.
func DeleteMessage(database *sql.DB, id int64) error {
	res, err := database.Exec(`DELETE FROM messages WHERE id = ?`, id)
	if err != nil {
		return err
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return ErrNotFound
	}
	return nil
}

// ReassignMessage flyttar ett telegram till en annan mottagare, där det blir
// nytt och oläst. Ger ErrNotFound om telegrammet saknas, redan ligger hos
// mottagaren eller om mottagaren är avsändaren själv.
func ReassignMessage(database *sql.DB, id, recipientID int64) error {
	res, err := database.Exec(`UPDATE messages SET recipient_id = ?, read_at = NULL, decoded_at = NULL, solved_at = NULL
		WHERE id = ? AND recipient_id <> ? AND sender_id <> ?`, recipientID, id, recipientID, recipientID)
	if err != nil {
		return err
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return ErrNotFound
	}
	return nil
}

// ModEvent är ett stoppat sändningsförsök (ordfiltret sprang).
type ModEvent struct {
	ID          int64
	AgentName   string
	Text        string
	MatchedWord string
	CreatedAt   string
}

// InsertModerationEvent loggar ett stoppat försök.
func InsertModerationEvent(database *sql.DB, agentID sql.NullInt64, agentName, text, matchedWord string) error {
	_, err := database.Exec(`INSERT INTO moderation_events (agent_id, agent_name, text, matched_word) VALUES (?, ?, ?, ?)`,
		agentID, agentName, text, matchedWord)
	return err
}

// ListModerationEvents ger de senaste stoppade försöken för /mod.
func ListModerationEvents(database *sql.DB, limit int) ([]ModEvent, error) {
	rows, err := database.Query(`SELECT e.id, COALESCE(NULLIF(u.display_name, ''), e.agent_name), e.text, e.matched_word, e.created_at
		FROM moderation_events e LEFT JOIN users u ON u.id = e.agent_id
		ORDER BY e.created_at DESC, e.id DESC LIMIT ?`, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []ModEvent
	for rows.Next() {
		var e ModEvent
		if err := rows.Scan(&e.ID, &e.AgentName, &e.Text, &e.MatchedWord, &e.CreatedAt); err != nil {
			return nil, err
		}
		out = append(out, e)
	}
	return out, rows.Err()
}

// FilterWords ger hela ordfilterlistan (alfabetisk ordning).
func FilterWords(database *sql.DB) ([]string, error) {
	rows, err := database.Query(`SELECT word FROM filter_words ORDER BY word`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []string
	for rows.Next() {
		var w string
		if err := rows.Scan(&w); err != nil {
			return nil, err
		}
		out = append(out, w)
	}
	return out, rows.Err()
}

// AddFilterWord lägger till ett ord (tomma och långa bitar avvisas av
// anroparen). Returnerar false om ordet redan fanns.
func AddFilterWord(database *sql.DB, word string) (bool, error) {
	res, err := database.Exec(`INSERT OR IGNORE INTO filter_words (word) VALUES (?)`, word)
	if err != nil {
		return false, err
	}
	n, _ := res.RowsAffected()
	return n > 0, nil
}

// DeleteFilterWord tar bort ett ord ur listan.
func DeleteFilterWord(database *sql.DB, word string) error {
	res, err := database.Exec(`DELETE FROM filter_words WHERE word = ?`, word)
	if err != nil {
		return err
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return ErrNotFound
	}
	return nil
}
