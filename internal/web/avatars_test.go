package web

import (
	"io/fs"
	"testing"

	"hemligatelegrafen/internal/db"
	webassets "hemligatelegrafen/web"
)

// TestAvatarFiles kontrollerar att varje valbar avatar har båda bilderna och
// hör till en grupp med eget yrke, och att ingen bild saknas i listan.
func TestAvatarFiles(t *testing.T) {
	for _, a := range db.ValidAvatars {
		for _, path := range []string{"static/img/avatar/" + a + ".png", "static/img/avatar/stor/" + a + ".webp"} {
			if _, err := fs.Stat(webassets.FS, path); err != nil {
				t.Errorf("avatar %s saknar bild: %v", a, err)
			}
		}
		if agentDifficultyNames[avatarGroup(a)] == "" {
			t.Errorf("avatar %s har okänd grupp %q", a, avatarGroup(a))
		}
	}
	files, err := fs.Glob(webassets.FS, "static/img/avatar/*.png")
	if err != nil || len(files) != len(db.ValidAvatars) {
		t.Errorf("%d bilder men %d avatarer i listan (%v)", len(files), len(db.ValidAvatars), err)
	}
}
