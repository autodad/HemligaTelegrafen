// Package morse är den gemensamma sanningskällan för alfabet, binärträd,
// timing och nivåer. Samma konfig serialiseras till frontend via /api/config.
package morse

// Letter är en bokstav och dess morsesevens.
type Letter struct {
	Char string `json:"char"` // "A"
	Code string `json:"code"` // ".-"
}

var baseAlphabet = []Letter{
	{"A", ".-"}, {"B", "-..."}, {"C", "-.-."}, {"D", "-.."}, {"E", "."},
	{"F", "..-."}, {"G", "--."}, {"H", "...."}, {"I", ".."}, {"J", ".---"},
	{"K", "-.-"}, {"L", ".-.."}, {"M", "--"}, {"N", "-."}, {"O", "---"},
	{"P", ".--."}, {"Q", "--.-"}, {"R", ".-."}, {"S", "..."}, {"T", "-"},
	{"U", "..-"}, {"V", "...-"}, {"W", ".--"}, {"X", "-..-"}, {"Y", "-.--"},
	{"Z", "--.."},
}

// extraAlphabet innehåller de svenska bokstäverna. De kan slås på via
// HT_EXTRA_LETTERS (default är bara A–Z).
var extraAlphabet = map[string]Letter{
	"Å": {"Å", ".--.-"},
	"Ä": {"Ä", ".-.-"},
	"Ö": {"Ö", "---."},
}

// Alphabet returnerar A–Z plus begärda extra bokstäver i fast ordning Å, Ä, Ö.
func Alphabet(extra []string) []Letter {
	out := append([]Letter(nil), baseAlphabet...)
	want := map[string]bool{}
	for _, e := range extra {
		want[e] = true
	}
	for _, k := range []string{"Å", "Ä", "Ö"} {
		if want[k] {
			out = append(out, extraAlphabet[k])
		}
	}
	return out
}

// CodeMap mappar morsesevens -> bokstav (t.ex. ".-" -> "A").
func CodeMap(letters []Letter) map[string]string {
	m := make(map[string]string, len(letters))
	for _, l := range letters {
		m[l.Code] = l.Char
	}
	return m
}

// CharMap mappar bokstav -> morsesevens.
func CharMap(letters []Letter) map[string]string {
	m := make(map[string]string, len(letters))
	for _, l := range letters {
		m[l.Char] = l.Code
	}
	return m
}
