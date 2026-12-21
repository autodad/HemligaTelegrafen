package morse

import (
	"fmt"
	"strings"
)

// EncodeText översätter text till kanonisk morsesekvens:
// bokstäver skiljs med mellanslag, ord med " / ".
// T.ex. "MAT" -> "-- .- -", "HEJ SAN" -> ".... . .--- / ... .- -."
func EncodeText(text string, charToCode map[string]string) (string, error) {
	var words []string
	for _, w := range strings.Fields(text) {
		var sb strings.Builder
		for i, r := range w {
			code, ok := charToCode[string(r)]
			if !ok {
				return "", fmt.Errorf("okänd bokstav: %q", r)
			}
			if i > 0 {
				sb.WriteByte(' ')
			}
			sb.WriteString(code)
		}
		words = append(words, sb.String())
	}
	return strings.Join(words, " / "), nil
}

// NormalizeText gör texten klar för jämförelse: trimma, versaler och
// exakt ett mellanslag mellan ord.
func NormalizeText(s string) string {
	fields := strings.Fields(strings.ToUpper(s))
	return strings.Join(fields, " ")
}
