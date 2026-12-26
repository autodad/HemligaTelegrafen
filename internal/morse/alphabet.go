// Package morse är den gemensamma sanningskällan för alfabet, binärträd,
// timing och nivåer. Samma konfig serialiseras till frontend via /api/config.
package morse

import "slices"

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

// Swedish är de svenska bokstäverna utöver A–Z. Andra språk har sina i
// lang/<kod>/lang.json. De kan slås på i det vanliga trädet via
// HT_EXTRA_LETTERS (default är bara A–Z).
var Swedish = []Letter{{"Å", ".--.-"}, {"Ä", ".-.-"}, {"Ö", "---."}}

// AlphabetFor returnerar A–Z plus de av språkets bokstäver som finns i shown,
// i språkets ordning.
func AlphabetFor(extra []Letter, shown []string) []Letter {
	out := append([]Letter(nil), baseAlphabet...)
	for _, l := range extra {
		if slices.Contains(shown, l.Char) {
			out = append(out, l)
		}
	}
	return out
}

// Alphabet är AlphabetFor på svenska.
func Alphabet(shown []string) []Letter { return AlphabetFor(Swedish, shown) }

// digits är siffrorna. De ingår bara i nivå 8 och i radion (där man själv
// tar fram dem), aldrig i det vanliga alfabetet eller trädet: för nybörjare
// blir det för mycket på en gång.
var digits = []Letter{
	{"1", ".----"}, {"2", "..---"}, {"3", "...--"}, {"4", "....-"}, {"5", "....."},
	{"6", "-...."}, {"7", "--..."}, {"8", "---.."}, {"9", "----."}, {"0", "-----"},
}

// FullAlphabet är A–Z, språkets bokstäver och siffrorna, oavsett HT_EXTRA_LETTERS.
func FullAlphabet(extra []Letter) []Letter {
	return append(AlphabetFor(extra, chars(extra)), digits...)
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
