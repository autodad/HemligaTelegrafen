package db

import (
	"path/filepath"
	"slices"
	"testing"
)

func TestSeedLanguage(t *testing.T) {
	words := map[int][]string{1: {"TEE"}, 7: {"MEET ME"}}
	for _, withUser := range []bool{false, true} {
		database, err := Open(filepath.Join(t.TempDir(), "t.db"))
		if err != nil {
			t.Fatal(err)
		}
		defer database.Close()
		if withUser {
			if _, err := database.Exec("INSERT INTO users (username, password_hash) VALUES ('eda', 'x')"); err != nil {
				t.Fatal(err)
			}
		}
		before, _ := FilterWords(database)
		if err := SeedLanguage(database, "en", words, []string{"IDIOT", "DUMMY"}); err != nil {
			t.Fatal(err)
		}
		after, _ := FilterWords(database)
		if !slices.Contains(after, "DUMMY") || slices.Contains(after, before[0]) != withUser && before[0] != "IDIOT" {
			t.Errorf("konton finns: %v, filter före %v, efter %v", withUser, before, after)
		}
		// Ett avstängt ord och ett borttaget filterord kommer inte tillbaka.
		if _, err := database.Exec("UPDATE wordlists SET enabled = 0 WHERE text = 'TEE'; DELETE FROM filter_words"); err != nil {
			t.Fatal(err)
		}
		if err := SeedLanguage(database, "en", words, []string{"DUMMY"}); err != nil {
			t.Fatal(err)
		}
		level1, _ := TrainingWords(database, "en", 1)
		filter, _ := FilterWords(database)
		if len(level1) != 0 || len(filter) != 0 {
			t.Errorf("andra starten ändrade: ord %v, filter %v", level1, filter)
		}
	}
}
