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

// digits är siffrorna. De ingår bara i nivå 8 och i radion (där man själv
// tar fram dem), aldrig i det vanliga alfabetet eller trädet: för nybörjare
// blir det för mycket på en gång.
var digits = []Letter{
	{"1", ".----"}, {"2", "..---"}, {"3", "...--"}, {"4", "....-"}, {"5", "....."},
	{"6", "-...."}, {"7", "--..."}, {"8", "---.."}, {"9", "----."}, {"0", "-----"},
}

// FullAlphabet är A–Z, Å, Ä, Ö och siffrorna, oavsett HT_EXTRA_LETTERS.
func FullAlphabet() []Letter {
	return append(Alphabet([]string{"Å", "Ä", "Ö"}), digits...)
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
