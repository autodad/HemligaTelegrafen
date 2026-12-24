package db

import (
	"slices"
	"strings"
	"testing"

	"hemligatelegrafen/internal/morse"
)

// TestSeededWordsUseOnlyLevelLetters vaktar innehållet i databasen: varje
// ord får bara använda nivåns bokstäver, meningar dessutom mellanslag. På nivå
// 4–6 ska varje ord dessutom ha minst två av de nya bokstäverna.
func TestSeededWordsUseOnlyLevelLetters(t *testing.T) {
	handle, cleanup := testDB(t)
	defer cleanup()

	// Minsta/största antal rader per nivå.
	want := map[int][2]int{1: {8, 20}, 2: {8, 30}, 3: {40, 60}, 4: {50, 110}, 5: {50, 80}, 6: {50, 80}, 7: {25, 40}, 8: {50, 80}}
	for _, lvl := range morse.Levels() {
		rows, err := handle.Query(`SELECT text, kind FROM wordlists WHERE language = 'sv' AND level = ? AND enabled = 1`, lvl.ID)
		if err != nil {
			t.Fatal(err)
		}
		allowed := strings.Join(lvl.Letters, "")
		n := 0
		used := ""
		for rows.Next() {
			var text, kind string
			if err := rows.Scan(&text, &kind); err != nil {
				t.Fatal(err)
			}
			n++
			used += text
			words := strings.Split(text, " ")
			if lvl.ID == 7 {
				if kind != "sentence" || len(words) < 3 || len(words) > 6 {
					t.Errorf("nivå 7: %q (%s) ska vara en mening på 3–6 ord", text, kind)
				}
			} else if kind != "word" || len(words) != 1 {
				t.Errorf("nivå %d: %q (%s) ska vara ett ord", lvl.ID, text, kind)
			}
			if lvl.ID >= 4 && lvl.ID <= 6 {
				fresh := 0
				for _, ch := range lvl.NewLetters {
					fresh += strings.Count(text, ch)
				}
				if fresh < 2 {
					t.Errorf("nivå %d: %q har färre än två nya bokstäver", lvl.ID, text)
				}
			}
			for _, w := range words {
				if w == "" {
					t.Errorf("nivå %d: tomt ord eller dubbelt mellanslag i %q", lvl.ID, text)
				}
				for _, ch := range w {
					if !strings.ContainsRune(allowed, ch) {
						t.Errorf("nivå %d: %q innehåller %q som inte hör till nivån", lvl.ID, text, ch)
					}
				}
			}
		}
		if err := rows.Err(); err != nil {
			t.Fatal(err)
		}
		rows.Close()
		for _, ch := range lvl.NewLetters {
			if !strings.Contains(used, ch) {
				t.Errorf("nivå %d: inget ord övar den nya bokstaven %s", lvl.ID, ch)
			}
		}
		if lim := want[lvl.ID]; n < lim[0] || n > lim[1] {
			t.Errorf("nivå %d: %d rader, vill ha %d–%d", lvl.ID, n, lim[0], lim[1])
		}
	}
}

func TestTrainingWordsFiltersLanguageAndEnabled(t *testing.T) {
	handle, cleanup := testDB(t)
	defer cleanup()

	for _, stmt := range []string{
		`INSERT INTO wordlists (language, level, text) VALUES ('en', 1, 'TEE')`,
		`UPDATE wordlists SET enabled = 0 WHERE language = 'sv' AND level = 1 AND text = 'TT'`,
		// Samma seed-rad igen ska vara ofarlig.
		`INSERT OR IGNORE INTO wordlists (language, level, text) VALUES ('sv', 1, 'ET')`,
	} {
		if _, err := handle.Exec(stmt); err != nil {
			t.Fatal(err)
		}
	}
	sv, err := TrainingWords(handle, DefaultLanguage, 1)
	if err != nil {
		t.Fatal(err)
	}
	if len(sv) != 7 || slices.Contains(sv, "TT") || slices.Contains(sv, "TEE") {
		t.Errorf("svenska nivå 1 = %v", sv)
	}
	en, err := TrainingWords(handle, "en", 1)
	if err != nil || !slices.Equal(en, []string{"TEE"}) {
		t.Errorf("engelska nivå 1 = %v (%v)", en, err)
	}
	if none, err := TrainingWords(handle, "xx", 1); err != nil || none == nil || len(none) != 0 {
		t.Errorf("okänt språk ska ge tom lista, fick %v (%v)", none, err)
	}
}
