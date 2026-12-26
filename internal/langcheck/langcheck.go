// Package langcheck samlar ihop spelets texter ur koden och kontrollerar
// översättningarna. Används av cmd/sprak och av testerna.
package langcheck

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"unicode/utf8"

	"hemligatelegrafen/internal/morse"
	"hemligatelegrafen/internal/web"
	"hemligatelegrafen/lang"
)

const goString = "(\"(?:[^\"\\\\\n]|\\\\.)*\"|`[^`]*`)"

var (
	templateRe = regexp.MustCompile("\\{\\{[^}\"`]*?\\bth? " + goString)
	jsRe       = regexp.MustCompile(`\bt\('((?:[^'\\\n]|\\.)*)'`)
	goRe       = regexp.MustCompile("(?:\\bs\\.th?\\(|\\bs\\.writeJSONError\\(w, [\\w.]+, |\\bs\\.httpError\\(w, |\\brenderFail\\(|\\bfail\\(|\\berrors\\.New\\(|\\bs\\.userData\\(|\\bg\\.guestPage\\(|\\bs\\.radioPage\\(w, |\\bTitle: +)" + goString)
)

// Texts ger alla svenska texter i koden under root, i den ordning de står.
func Texts(root string) ([]string, error) {
	seen := map[string]bool{}
	var out []string
	add := func(text string) {
		if strings.TrimSpace(text) != "" && !seen[text] {
			seen[text] = true
			out = append(out, text)
		}
	}
	scan := func(pattern string, re *regexp.Regexp) error {
		files, err := filepath.Glob(filepath.Join(root, pattern))
		if err != nil {
			return err
		}
		if len(files) == 0 {
			return fmt.Errorf("hittar inga filer: %s", filepath.Join(root, pattern))
		}
		for _, f := range files {
			if strings.HasSuffix(f, "_test.go") {
				continue
			}
			raw, err := os.ReadFile(f)
			if err != nil {
				return err
			}
			for _, m := range re.FindAllStringSubmatch(string(raw), -1) {
				text := m[1]
				if re == jsRe {
					text = strings.ReplaceAll(text, `\'`, "'")
				} else if text, err = strconv.Unquote(text); err != nil {
					return fmt.Errorf("%s: %s: %w", f, m[1], err)
				}
				add(text)
			}
		}
		return nil
	}
	for _, name := range []string{"Hemliga Telegrafen", "Telegrafen", "Morsekod-spel och hemlig radio för unga agenter."} {
		add(name) // manifestet
	}
	if err := scan("web/templates/*.html", templateRe); err != nil {
		return nil, err
	}
	if err := scan("web/templates/partials/*.html", templateRe); err != nil {
		return nil, err
	}
	if err := scan("web/static/js/*.js", jsRe); err != nil {
		return nil, err
	}
	morse.Public(nil).Translate(func(text string) string { add(text); return text })
	for _, text := range web.DataTexts() {
		add(text)
	}
	for _, dir := range []string{"web", "auth", "db", "morse"} {
		if err := scan("internal/"+dir+"/*.go", goRe); err != nil {
			return nil, err
		}
	}
	return out, nil
}

// Report är läget för ett språk.
type Report struct {
	Missing  []string // texter utan översättning: svenskan visas
	Stale    []string // översättningar av texter som inte finns längre
	Problems []string // fel som måste rättas
}

var (
	placeholderRe = regexp.MustCompile(`\{\d\}|%[sS]`)
	tagRe         = regexp.MustCompile(`<[^>]*>`)
)

func marks(re *regexp.Regexp, text string) string {
	found := re.FindAllString(text, -1)
	for i := range found {
		found[i] = strings.ReplaceAll(found[i], "%S", "%s")
	}
	slices.Sort(found)
	return strings.Join(found, " ")
}

// Check jämför ett språk med texterna från Texts.
func Check(l *lang.Language, texts []string) Report {
	var r Report
	problem := func(format string, args ...any) { r.Problems = append(r.Problems, fmt.Sprintf(format, args...)) }
	known := map[string]bool{}
	for _, text := range texts {
		known[text] = true
		tr := l.Texts[text]
		if tr == "" {
			r.Missing = append(r.Missing, text)
			continue
		}
		if a, b := marks(placeholderRe, text), marks(placeholderRe, tr); a != b {
			problem("%q ska ha platserna %q men har %q", tr, a, b)
		}
		if a, b := marks(tagRe, text), marks(tagRe, tr); a != b {
			problem("%q ska ha taggarna %s", tr, a)
		}
	}
	for text := range l.Texts {
		if !known[text] {
			r.Stale = append(r.Stale, text)
		}
	}
	slices.Sort(r.Stale)

	codes := morse.CodeMap(morse.FullAlphabet(nil))
	for _, x := range l.Letters {
		if utf8.RuneCountInString(x.Char) != 1 || strings.ToUpper(x.Char) != x.Char {
			problem("letters: %q ska vara en stor bokstav", x.Char)
		}
		if x.Code == "" || strings.Trim(x.Code, ".-") != "" {
			problem("letters: %s har ogiltig morsekod %q", x.Char, x.Code)
		}
		if other, taken := codes[x.Code]; taken {
			problem("letters: %s har samma morsekod som %s", x.Char, other)
		}
		codes[x.Code] = x.Char
	}
	r.Problems = append(r.Problems, checkWords(l)...)
	return r
}

// checkWords ser till att orden går att spela: bara nivåns bokstäver, och
// alla nya bokstäver övas.
func checkWords(l *lang.Language) []string {
	var out []string
	for _, lvl := range morse.LevelsFor(l.Letters) {
		words := l.Words[lvl.ID]
		if len(words) < 8 {
			out = append(out, fmt.Sprintf("words: nivå %d har %d ord, minst 8 behövs", lvl.ID, len(words)))
			continue
		}
		seen := map[string]bool{}
		for _, w := range words {
			if seen[w] {
				out = append(out, fmt.Sprintf("words: nivå %d: %q finns två gånger", lvl.ID, w))
			}
			seen[w] = true
			parts := strings.Split(w, " ")
			if lvl.ID == 7 && (len(parts) < 2 || len(parts) > 6) {
				out = append(out, fmt.Sprintf("words: nivå 7: %q ska vara en mening på 2–6 ord", w))
			} else if lvl.ID != 7 && len(parts) != 1 {
				out = append(out, fmt.Sprintf("words: nivå %d: %q ska vara ett ord", lvl.ID, w))
			}
			for _, part := range parts {
				if part == "" {
					out = append(out, fmt.Sprintf("words: nivå %d: tomt ord eller dubbelt mellanslag i %q", lvl.ID, w))
				}
				for _, ch := range part {
					if !slices.Contains(lvl.Letters, string(ch)) {
						out = append(out, fmt.Sprintf("words: nivå %d: %q har %c, som inte hör till nivån", lvl.ID, w, ch))
					}
				}
			}
		}
		all := strings.Join(words, "")
		for _, ch := range lvl.NewLetters {
			if !strings.Contains(all, ch) {
				out = append(out, fmt.Sprintf("words: nivå %d: inget ord övar %s", lvl.ID, ch))
			}
		}
	}
	return out
}

// WriteTexts skriver texts.json i samma ordning som texterna står i koden, så
// att språkens filer går att läsa sida vid sida. Saknade får en tom rad.
func WriteTexts(path string, texts []string, translated map[string]string) error {
	var b strings.Builder
	enc := json.NewEncoder(&b)
	enc.SetEscapeHTML(false)
	quote := func(s string) string {
		b.Reset()
		_ = enc.Encode(s)
		return strings.TrimSpace(b.String())
	}
	lines := make([]string, len(texts))
	for i, text := range texts {
		lines[i] = "  " + quote(text) + ": " + quote(translated[text])
	}
	return os.WriteFile(path, []byte("{\n"+strings.Join(lines, ",\n")+"\n}\n"), 0o644)
}
