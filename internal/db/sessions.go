package db

import (
	"database/sql"
	"errors"
	"time"
)

// Session innehåller det minimum servern behöver: ingen IP, ingen
// user-agent – bara vem inloggningen gäller, en CSRF-token och vilken
// svårighetsgrad agenten har (framstegen räknas per svårighetsgrad).
type Session struct {
	UserID     int64
	Username   string
	Difficulty string
	CSRF       string
	ExpiresUTC time.Time
}

func CreateSession(database *sql.DB, tokenHash []byte, userID int64, csrf string, ttl time.Duration) error {
	expires := time.Now().UTC().Add(ttl).Format("2006-01-02 15:04:05")
	_, err := database.Exec(`INSERT INTO sessions (token_hash, user_id, csrf_token, expires_at) VALUES (?, ?, ?, ?)`,
		tokenHash, userID, csrf, expires)
	return err
}

func GetSession(database *sql.DB, tokenHash []byte) (*Session, error) {
	var s Session
	var expires string
	err := database.QueryRow(`
		SELECT s.user_id, u.username, u.difficulty, s.csrf_token, s.expires_at
		FROM sessions s JOIN users u ON u.id = s.user_id
		WHERE s.token_hash = ?`, tokenHash).
		Scan(&s.UserID, &s.Username, &s.Difficulty, &s.CSRF, &expires)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	exp, err := time.ParseInLocation("2006-01-02 15:04:05", expires, time.UTC)
	if err != nil {
		return nil, err
	}
	s.ExpiresUTC = exp
	if !time.Now().UTC().Before(exp) {
		_ = DeleteSession(database, tokenHash)
		return nil, ErrNotFound
	}
	return &s, nil
}

func DeleteSession(database *sql.DB, tokenHash []byte) error {
	_, err := database.Exec(`DELETE FROM sessions WHERE token_hash = ?`, tokenHash)
	return err
}

func DeleteExpiredSessions(database *sql.DB) error {
	_, err := database.Exec(`DELETE FROM sessions WHERE expires_at < datetime('now')`)
	return err
}
