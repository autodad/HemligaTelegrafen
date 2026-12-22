package db

import "database/sql"

// ProgressRow är barnets bästa resultat på en nivå i ett läge.
type ProgressRow struct {
	LevelID      int
	Mode         string
	Completions  int
	BestStars    int
	BestAccuracy int
}

// UpsertProgress registrerar ett klarat uppdrag (per svårighetsgrad) och
// behåller bästa resultatet.
func UpsertProgress(database *sql.DB, userID, levelID int64, difficulty, mode string, stars, accuracy int) error {
	_, err := database.Exec(`
		INSERT INTO level_progress (user_id, difficulty, level_id, mode, completions, best_stars, best_accuracy, updated_at)
		VALUES (?, ?, ?, ?, 1, ?, ?, datetime('now'))
		ON CONFLICT (user_id, difficulty, level_id, mode) DO UPDATE SET
			completions   = level_progress.completions + 1,
			best_stars    = max(level_progress.best_stars, excluded.best_stars),
			best_accuracy = max(level_progress.best_accuracy, excluded.best_accuracy),
			updated_at    = datetime('now')`,
		userID, difficulty, levelID, mode, stars, accuracy)
	return err
}

func GetProgress(database *sql.DB, userID int64, difficulty string) ([]ProgressRow, error) {
	rows, err := database.Query(`
		SELECT level_id, mode, completions, best_stars, best_accuracy
		FROM level_progress WHERE user_id = ? AND difficulty = ? ORDER BY level_id, mode`, userID, difficulty)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []ProgressRow
	for rows.Next() {
		var r ProgressRow
		if err := rows.Scan(&r.LevelID, &r.Mode, &r.Completions, &r.BestStars, &r.BestAccuracy); err != nil {
			return nil, err
		}
		out = append(out, r)
	}
	return out, rows.Err()
}

// GrantBadge delar ut ett märke. Returnerar true första gången det erhålls.
func GrantBadge(database *sql.DB, userID int64, key string) (bool, error) {
	res, err := database.Exec(`INSERT OR IGNORE INTO badges (user_id, badge_key) VALUES (?, ?)`, userID, key)
	if err != nil {
		return false, err
	}
	n, _ := res.RowsAffected()
	return n > 0, nil
}

func GetBadges(database *sql.DB, userID int64) ([]string, error) {
	rows, err := database.Query(`SELECT badge_key FROM badges WHERE user_id = ? ORDER BY earned_at`, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []string
	for rows.Next() {
		var k string
		if err := rows.Scan(&k); err != nil {
			return nil, err
		}
		out = append(out, k)
	}
	return out, rows.Err()
}

// LevelStars returnerar bästa stjärnor per läge för en nivå (0 om otestad),
// räknat i den angivna svårighetsgraden.
func LevelStars(database *sql.DB, userID int64, levelID int, difficulty string) (send, listen int, err error) {
	rows, err := database.Query(`SELECT mode, best_stars FROM level_progress WHERE user_id = ? AND level_id = ? AND difficulty = ?`, userID, levelID, difficulty)
	if err != nil {
		return 0, 0, err
	}
	defer rows.Close()
	for rows.Next() {
		var mode string
		var stars int
		if err := rows.Scan(&mode, &stars); err != nil {
			return 0, 0, err
		}
		if mode == "send" {
			send = stars
		} else {
			listen = stars
		}
	}
	return send, listen, rows.Err()
}

// LevelCompletions räknar hur många gånger en nivå klarats (båda lägena
// summerade) i en svårighetsgrad – grunden för upprepningsmärkena.
func LevelCompletions(database *sql.DB, userID int64, levelID int, difficulty string) (int, error) {
	var n int
	err := database.QueryRow(`SELECT COALESCE(SUM(completions), 0) FROM level_progress
		WHERE user_id = ? AND level_id = ? AND difficulty = ?`, userID, levelID, difficulty).Scan(&n)
	return n, err
}

// ClearedMissions räknar klarade uppdrag (minst en stjärna) per
// svårighetsgrad, där Skicka och Lyssna på en nivå är varsitt uppdrag.
func ClearedMissions(database *sql.DB, userID int64, maxLevel int) (map[string]int, error) {
	rows, err := database.Query(`SELECT difficulty, COUNT(*) FROM level_progress
		WHERE user_id = ? AND best_stars >= 1 AND level_id BETWEEN 1 AND ? GROUP BY difficulty`, userID, maxLevel)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := map[string]int{}
	for rows.Next() {
		var difficulty string
		var n int
		if err := rows.Scan(&difficulty, &n); err != nil {
			return nil, err
		}
		out[difficulty] = n
	}
	return out, rows.Err()
}
