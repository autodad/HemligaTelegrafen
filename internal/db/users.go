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
	// Moderator och tystning (barnskydd): IsModerator sätts av vuxna i
	// /admin; MutedUntil är tomt när agenten får sända fritt.
	IsModerator bool
	MutedUntil  string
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

// userCols är kolumnlistan för User-uppslag.
const userCols = `id, username, password_hash, created_at, difficulty, avatar, is_moderator, muted_until`

// scanUser läser en User-rad; muted_until normaliseras till "" när agenten
// inte är tystad just nu (tiden har passerat eller värdet saknas).
func scanUser(scan func(dest ...any) error) (*User, string, error) {
	var u User
	var hash string
	var muted sql.NullString
	if err := scan(&u.ID, &u.Username, &hash, &u.CreatedAt, &u.Difficulty, &u.Avatar, &u.IsModerator, &muted); err != nil {
		return nil, "", err
	}
	u.MutedUntil = activeMutedUntil(muted)
	return &u, hash, nil
}

func GetUserByUsername(database *sql.DB, username string) (*User, string, error) {
	row := database.QueryRow(`SELECT `+userCols+` FROM users WHERE username = ?`, username)
	u, hash, err := scanUser(row.Scan)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, "", ErrNotFound
	}
	if err != nil {
		return nil, "", err
	}
	return u, hash, nil
}

func GetUserByID(database *sql.DB, id int64) (*User, error) {
	row := database.QueryRow(`SELECT `+userCols+` FROM users WHERE id = ?`, id)
	u, _, err := scanUser(row.Scan)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	return u, nil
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
// IsModerator/MutedUntil används i /admin (moderator-markering, tystnad).
type Agent struct {
	ID          int64
	Username    string
	Avatar      string
	CreatedAt   string
	IsModerator bool
	MutedUntil  string
}

// ListAgents returnerar alla agentnamn (med avatar) utom en själv, sorterade.
func ListAgents(database *sql.DB, excludeID int64) ([]Agent, error) {
	rows, err := database.Query(`SELECT id, username, avatar, created_at, is_moderator, muted_until FROM users WHERE id <> ? ORDER BY username`, excludeID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []Agent
	for rows.Next() {
		var a Agent
		var muted sql.NullString
		if err := rows.Scan(&a.ID, &a.Username, &a.Avatar, &a.CreatedAt, &a.IsModerator, &muted); err != nil {
			return nil, err
		}
		a.MutedUntil = activeMutedUntil(muted)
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

// RenameUser byter en agents agentnamn. Allt annat (sessioner, telegram,
// framsteg, märken, avatar) hänger på user-ID, så bytet är säkert – bara
// namntexten ändras. ErrNotFound om agenten saknas, ErrTaken om det nya
// namnet redan används (även skiftlägesvarianter via COLLATE NOCASE).
func RenameUser(database *sql.DB, username, newUsername string) error {
	res, err := database.Exec(`UPDATE users SET username = ? WHERE username = ?`, newUsername, username)
	if err != nil {
		if strings.Contains(strings.ToLower(err.Error()), "unique") {
			return ErrTaken
		}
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
