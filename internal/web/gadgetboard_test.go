package web

import (
	"io/fs"
	"strings"
	"testing"

	webassets "hemligatelegrafen/web"
)

// TestGadgetSlotClassesInStylesheet vaktar utrustningstavlan: saknas en
// koordinatklass i app.css hamnar prylen i full storlek i tavlans hörn.
func TestGadgetSlotClassesInStylesheet(t *testing.T) {
	raw, err := fs.ReadFile(webassets.FS, "static/css/app.css")
	if err != nil {
		t.Fatal(err)
	}
	esc := strings.NewReplacer("[", `\[`, "]", `\]`, ".", `\.`, "%", `\%`)
	for _, sl := range gadgetSlots {
		for _, cls := range strings.Fields(sl.Cls + " " + sl.Full) {
			if !strings.Contains(string(raw), "."+esc.Replace(cls)+"{") {
				t.Errorf("%s: app.css saknar %q – kör `make css`", sl.Key, cls)
			}
		}
	}
}
