package db

import "database/sql"

// DefaultLanguage är språket (ISO 639-1) som träningen använder tills
// agenter kan välja språk själva.
const DefaultLanguage = "sv"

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
