package morse

import "testing"

func TestEncipher(t *testing.T) {
	cases := []struct{ id, key, text, want string }{
		{"caesar", "3", "HEJ Ö7", "KHM C7"},
		{"skytale", "3", "ABC DEFG", "ADGBECF"},
		{"spegel", "", "HEJ", "VYT"},
		{"staket", "3", "ABCDEFG", "AEBDFCG"},
		{"kodord", "BC", "HE J", "IG K"},
	}
	for _, c := range cases {
		if got, err := Public(nil).Encipher(c.id, c.key, c.text); err != nil || got != c.want {
			t.Errorf("%s %q: %q %v, vill ha %q", c.id, c.key, got, err, c.want)
		}
	}
	for _, c := range [][3]string{
		{"okänt", "1", "HEJ"}, {"caesar", "0", "HEJ"}, {"caesar", "29", "HEJ"}, {"caesar", "03", "HEJ"},
		{"skytale", "9", "HEJSAN"}, {"skytale", "8", "HEJ"}, {"spegel", "1", "HEJ"}, {"spegel", "", "O"},
		{"staket", "6", "HEJ"}, {"kodord", "A", "HEJ"}, {"kodord", "AA", "HEJ"}, {"kodord", "B1", "HEJ"},
	} {
		if got, err := Public(nil).Encipher(c[0], c[1], c[2]); err == nil {
			t.Errorf("%v ska avvisas, gav %q", c, got)
		}
	}
}
