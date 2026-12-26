package langcheck

import (
	"testing"

	"hemligatelegrafen/lang"
	"hemligatelegrafen/themes"
)

// TestLanguages: engelskan ska vara komplett, för den översätter andra ifrån.
// Andra språk får sakna texter (svenskan visas), men inte ha fel i sig.
func TestLanguages(t *testing.T) {
	texts, err := Texts("../..")
	if err != nil {
		t.Fatal(err)
	}
	if len(texts) < 400 {
		t.Fatalf("hittade bara %d texter i koden", len(texts))
	}
	for _, code := range lang.Codes() {
		if code == lang.Source {
			continue
		}
		l, err := lang.Load(code)
		if err != nil {
			t.Error(err)
			continue
		}
		r := Check(l, texts)
		for _, p := range r.Problems {
			t.Errorf("%s: %s", code, p)
		}
		if code == "en" && len(r.Missing)+len(r.Stale) > 0 {
			t.Errorf("engelskan stämmer inte med koden. Kör go run ./cmd/sprak -synk en och fyll i.\nSaknas: %q\nFinns inte längre: %q", r.Missing, r.Stale)
		}
	}
}

func TestThemesLoad(t *testing.T) {
	for _, name := range append(themes.Names(), "") {
		if _, err := themes.Load(name); err != nil {
			t.Error(err)
		}
	}
	if _, err := themes.Load("finns-inte"); err == nil {
		t.Error("okänt tema ska ge fel")
	}
}
