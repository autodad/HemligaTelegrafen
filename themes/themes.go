// Package themes innehåller spelets teman. Ett tema är en mapp:
//
//	themes/<namn>/theme.json  namn och webbläsarens färger
//	themes/<namn>/theme.css   färgerna, som CSS-variabler (frivilligt)
//	themes/<namn>/img/        bilder som ersätter dem i web/static/img (frivilligt)
//
// Det som saknas i temat hämtas från originalet.
package themes

import (
	"embed"
	"encoding/json"
	"fmt"
	"io/fs"
	"slices"
	"strings"
)

//go:embed */*
var files embed.FS

// Theme är ett inläst tema.
type Theme struct {
	Name       string `json:"name"`
	Color      string `json:"color"`      // webbläsarens ram (theme-color)
	Background string `json:"background"` // startskärmen i den installerade appen
	Files      fs.FS  `json:"-"`          // nil för originalet
}

// Load läser ett tema. Tomt namn ger originalet.
func Load(name string) (*Theme, error) {
	t := &Theme{Color: "#191e14", Background: "#14110d"}
	name = strings.ToLower(strings.TrimSpace(name))
	if name == "" {
		return t, nil
	}
	if !slices.Contains(Names(), name) {
		return nil, fmt.Errorf("temat %q finns inte, välj ett av %s (eller tomt för originalet)", name, strings.Join(Names(), ", "))
	}
	raw, err := files.ReadFile(name + "/theme.json")
	if err != nil {
		return nil, err
	}
	if err := json.Unmarshal(raw, t); err != nil {
		return nil, fmt.Errorf("themes/%s/theme.json: %w", name, err)
	}
	t.Files, err = fs.Sub(files, name)
	return t, err
}

// Names ger alla teman utom originalet.
func Names() []string {
	entries, _ := files.ReadDir(".")
	var out []string
	for _, e := range entries {
		if e.IsDir() {
			out = append(out, e.Name())
		}
	}
	return out
}
