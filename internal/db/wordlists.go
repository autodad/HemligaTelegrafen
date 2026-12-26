package db

import (
	"database/sql"
	"strings"
)

// DefaultLanguage är språket (ISO 639-1) vars ord finns i migreringarna. Andra
// språk läggs in av SeedLanguage.
const DefaultLanguage = "sv"

// SeedLanguage lägger in ett språks ord. Ord som redan finns rörs inte, så ett
// ord som stängts av förblir avstängt. Första gången läggs även startorden till
// i ordfiltret; på en ny server ersätter de de svenska.
func SeedLanguage(database *sql.DB, language string, words map[int][]string, filter []string) error {
	if language == DefaultLanguage {
		return nil
	}
	tx, err := database.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	var seeded, users int
	if err := tx.QueryRow(`SELECT COUNT(*) FROM wordlists WHERE language = ?`, language).Scan(&seeded); err != nil {
		return err
	}
	if err := tx.QueryRow(`SELECT COUNT(*) FROM users`).Scan(&users); err != nil {
		return err
	}
	if seeded == 0 {
		if users == 0 && len(filter) > 0 {
			if _, err := tx.Exec(`DELETE FROM filter_words`); err != nil {
				return err
			}
		}
		for _, w := range filter {
			if _, err := tx.Exec(`INSERT OR IGNORE INTO filter_words (word) VALUES (?)`, w); err != nil {
				return err
			}
		}
	}
	for level, list := range words {
		for _, w := range list {
			kind := "word"
			if strings.Contains(w, " ") {
				kind = "sentence"
			}
			if _, err := tx.Exec(`INSERT OR IGNORE INTO wordlists (language, level, text, kind) VALUES (?, ?, ?, ?)`, language, level, w, kind); err != nil {
				return err
			}
		}
	}
	return tx.Commit()
}

// TrainingWords ger de aktiva orden/meningarna för en nivå på ett språk.
// Tom lista (aldrig nil) om inget finns, så att JSON blir [] och inte null.
func TrainingWords(database *sql.DB, language string, level int) ([]string, error) {
	rows, err := database.Query(`SELECT text FROM wordlists
		WHERE language = ? AND level = ? AND enabled = 1 ORDER BY id`, language, level)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []string{}
	for rows.Next() {
		var text string
		if err := rows.Scan(&text); err != nil {
			return nil, err
		}
		out = append(out, text)
	}
	return out, rows.Err()
}
