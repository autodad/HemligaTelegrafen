package db

import (
	"database/sql"
	"errors"
	"strings"
)

// ErrTaken betyder att agentnamnet redan används.
var ErrTaken = errors.New("agentnamnet är redan upptaget")

// ErrNotFound betyder att raden saknas.
var ErrNotFound = errors.New("hittades inte")

type User struct {
	ID         int64
	Username   string
	CreatedAt  string
	Difficulty string
	Avatar     string
}

func CreateUser(database *sql.DB, username, passwordHash string) (int64, error) {
	res, err := database.Exec(`INSERT INTO users (username, password_hash) VALUES (?, ?)`, username, passwordHash)
	if err != nil {
		if strings.Contains(strings.ToLower(err.Error()), "unique") {
			return 0, ErrTaken
		}
		return 0, err
	}
	return res.LastInsertId()
}

func GetUserByUsername(database *sql.DB, username string) (*User, string, error) {
	var u User
	var hash string
	err := database.QueryRow(`SELECT id, username, password_hash, created_at, difficulty, avatar FROM users WHERE username = ?`, username).
		Scan(&u.ID, &u.Username, &hash, &u.CreatedAt, &u.Difficulty, &u.Avatar)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, "", ErrNotFound
	}
	if err != nil {
		return nil, "", err
	}
	return &u, hash, nil
}

func GetUserByID(database *sql.DB, id int64) (*User, error) {
	var u User
	err := database.QueryRow(`SELECT id, username, created_at, difficulty, avatar FROM users WHERE id = ?`, id).
		Scan(&u.ID, &u.Username, &u.CreatedAt, &u.Difficulty, &u.Avatar)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	return &u, nil
}

// UpdateUserDifficulty sparar agentens svårighetsgrad (valideras av anroparen).
func UpdateUserDifficulty(database *sql.DB, userID int64, difficulty string) error {
	_, err := database.Exec(`UPDATE users SET difficulty = ? WHERE id = ?`, difficulty, userID)
	return err
}

// UpdateUserAvatar sparar agentens valda avatar (valideras av anroparen).
func UpdateUserAvatar(database *sql.DB, userID int64, avatar string) error {
	_, err := database.Exec(`UPDATE users SET avatar = ? WHERE id = ?`, avatar, userID)
	return err
}

// Agent är ett kort namn+avatar-objekt för mottagarlistor i gränssnittet.
type Agent struct {
	Username  string
	Avatar    string
	CreatedAt string
}

// ListAgents returnerar alla agentnamn (med avatar) utom en själv, sorterade.
func ListAgents(database *sql.DB, excludeID int64) ([]Agent, error) {
	rows, err := database.Query(`SELECT username, avatar, created_at FROM users WHERE id <> ? ORDER BY username`, excludeID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []Agent
	for rows.Next() {
		var a Agent
		if err := rows.Scan(&a.Username, &a.Avatar, &a.CreatedAt); err != nil {
			return nil, err
		}
		out = append(out, a)
	}
	return out, rows.Err()
}

// ListUsernames returnerar alla agentnamn utom en själv, sorterade.
func ListUsernames(database *sql.DB, excludeID int64) ([]string, error) {
	rows, err := database.Query(`SELECT username FROM users WHERE id <> ? ORDER BY username`, excludeID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []string
	for rows.Next() {
		var name string
		if err := rows.Scan(&name); err != nil {
			return nil, err
		}
		out = append(out, name)
	}
	return out, rows.Err()
}

func UserExists(database *sql.DB, username string) (bool, error) {
	var n int
	err := database.QueryRow(`SELECT COUNT(*) FROM users WHERE username = ?`, username).Scan(&n)
	return n > 0, err
}

func UpdatePassword(database *sql.DB, username, passwordHash string) error {
	res, err := database.Exec(`UPDATE users SET password_hash = ? WHERE username = ?`, passwordHash, username)
	if err != nil {
		return err
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return ErrNotFound
	}
	return nil
}

func DeleteUser(database *sql.DB, username string) error {
	res, err := database.Exec(`DELETE FROM users WHERE username = ?`, username)
	if err != nil {
		return err
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return ErrNotFound
	}
	return nil
}
