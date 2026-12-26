package morse

// cipher.go – chiffren i den hemliga radion. Alla ger vanliga bokstäver, så att
// den kodade texten går att nyckla. Klienten har samma regler i cipher.js.

import (
	"errors"
	"slices"
	"strconv"
	"strings"
)

// Cipher beskriver ett chiffer. Min och Max gäller nyckeln: ett tal, eller
// antalet bokstäver i kodordet när Word är satt. Max 0 = ingen nyckel.
type Cipher struct {
	ID   string `json:"id"`
	Name string `json:"name"`
	Desc string `json:"desc"`
	Min  int    `json:"min"`
	Max  int    `json:"max"`
	Word bool   `json:"word,omitempty"`
}

var Ciphers = []Cipher{
	{ID: "caesar", Name: "Caesar", Desc: "Vrid skivan: varje bokstav flyttas lika många steg.", Min: 1, Max: 28},
	{ID: "skytale", Name: "Stavrullen", Desc: "Linda en remsa runt en stav och skriv längs den. Kallas också skytale.", Min: 2, Max: 8},
	{ID: "spegel", Name: "Spegeln", Desc: "Alfabetet baklänges: A blir Ö och B blir Ä."},
	{ID: "staket", Name: "Staketet", Desc: "Skriv i sicksack och läs rad för rad.", Min: 2, Max: 6},
	{ID: "kodord", Name: "Kodordet", Desc: "Ett hemligt ord bestämmer hur långt varje bokstav flyttas. Svårast!", Min: 2, Max: 12, Word: true},
}

// ciphersFor ger chiffren för ett språk: Caesar kan vridas ett varv minus ett steg.
func ciphersFor(extra []Letter) []Cipher {
	out := append([]Cipher(nil), Ciphers...)
	for i := range out {
		if out[i].ID == "caesar" {
			out[i].Max = len(baseAlphabet) + len(extra) - 1
		}
	}
	return out
}

// CipherName ger chiffrets namn, eller tomt om det inte finns.
func (cfg *PublicConfig) CipherName(id string) string {
	for _, c := range cfg.Ciphers {
		if c.ID == id {
			return c.Name
		}
	}
	return ""
}

// CipherLetters är språkets alfabet, som chiffren räknar i.
func (cfg *PublicConfig) CipherLetters() string {
	return strings.Join(chars(cfg.Radio.Letters.Alphabet.Letters), "")
}

var (
	errCipher     = errors.New("Välj ett chiffer ur listan.")
	errCipherKey  = errors.New("Den nyckeln går inte att använda.")
	errCipherSame = errors.New("Chiffret ändrar inte texten – skriv längre eller byt nyckel.")
)

// Encipher kodar en normaliserad text. Felen är skrivna för barnet.
func (cfg *PublicConfig) Encipher(id, key, text string) (string, error) {
	cipherLetters := []rune(cfg.CipherLetters())
	letterIndex := func(r rune) int { return slices.Index(cipherLetters, r) }
	// substitute byter bokstäver; siffror och mellanslag står kvar. nth räknar
	// bara bokstäverna.
	substitute := func(text string, f func(i, nth int) int) string {
		nth := 0
		return strings.Map(func(r rune) rune {
			i := letterIndex(r)
			if i < 0 {
				return r
			}
			out := cipherLetters[f(i, nth)]
			nth++
			return out
		}, text)
	}
	var c Cipher
	for _, x := range cfg.Ciphers {
		if x.ID == id {
			c = x
		}
	}
	if c.ID == "" {
		return "", errCipher
	}
	n := 0
	switch {
	case c.Word:
		k := []rune(key)
		if len(k) < c.Min || len(k) > c.Max {
			return "", errCipherKey
		}
		for _, r := range k {
			if letterIndex(r) < 0 {
				return "", errCipherKey
			}
		}
	case c.Max > 0:
		var err error
		if n, err = strconv.Atoi(key); err != nil || strconv.Itoa(n) != key || n < c.Min || n > c.Max {
			return "", errCipherKey
		}
	case key != "":
		return "", errCipherKey
	}

	var out string
	size := len(cipherLetters)
	switch id {
	case "caesar":
		out = substitute(text, func(i, _ int) int { return (i + n) % size })
	case "spegel":
		out = substitute(text, func(i, _ int) int { return size - 1 - i })
	case "kodord":
		k := []rune(key)
		out = substitute(text, func(i, nth int) int { return (i + letterIndex(k[nth%len(k)])) % size })
	case "skytale":
		// n bokstäver per varv: skriv n rader längs staven, läs varv för varv.
		r := []rune(strings.ReplaceAll(text, " ", ""))
		cols := (len(r) + n - 1) / n
		var b strings.Builder
		for col := 0; col < cols; col++ {
			for i := col; i < len(r); i += cols {
				b.WriteRune(r[i])
			}
		}
		out = b.String()
	case "staket":
		rails := make([]strings.Builder, n)
		period := 2 * (n - 1)
		for i, r := range []rune(strings.ReplaceAll(text, " ", "")) {
			row := i % period
			if row >= n {
				row = period - row
			}
			rails[row].WriteRune(r)
		}
		for i := range rails {
			out += rails[i].String()
		}
	}
	if SameLetters(out, text) {
		return "", errCipherSame
	}
	return out, nil
}

// SameLetters jämför utan mellanslag, som försvinner i flera av chiffren.
func SameLetters(a, b string) bool {
	strip := func(s string) string { return strings.ReplaceAll(NormalizeText(s), " ", "") }
	return strip(a) == strip(b)
}
