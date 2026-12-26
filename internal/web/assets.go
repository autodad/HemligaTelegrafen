package web

// assets.go – filerna under /static. Språket och temat kan byta ut filer utan
// att originalen i web/static ändras.

import (
	"bytes"
	"encoding/json"
	"html"
	"html/template"
	"io/fs"
	"net/http"
	"path"
	"strings"
	"time"

	webassets "hemligatelegrafen/web"
)

// t översätter en svensk text till serverns språk.
func (s *Server) t(text string, args ...any) string { return s.lang.T(text, args...) }

// th är som t, för texter med HTML i. Argumenten skyddas, texten är betrodd.
func (s *Server) th(text string, args ...any) template.HTML {
	safe := make([]any, len(args))
	for i, a := range args {
		switch v := a.(type) {
		case template.HTML:
			safe[i] = v
		case string:
			safe[i] = html.EscapeString(v)
		default:
			safe[i] = a
		}
	}
	return template.HTML(s.lang.T(text, safe...))
}

// buildAssets samlar filerna som ersätter originalen, med namn som i
// web/static. Temat går före språket, som går före originalet.
func (s *Server) buildAssets() error {
	s.assets = map[string][]byte{}
	add := func(files fs.FS, prefix string, rename map[string]string) error {
		if files == nil {
			return nil
		}
		return fs.WalkDir(files, ".", func(p string, d fs.DirEntry, err error) error {
			if err != nil || d.IsDir() {
				return err
			}
			name := prefix + p
			if to, ok := rename[p]; ok {
				name = to
			} else if !strings.HasPrefix(name, "img/") {
				return nil
			}
			body, err := fs.ReadFile(files, p)
			s.assets[name] = body
			return err
		})
	}
	if err := add(s.lang.Images(), "img/", nil); err != nil {
		return err
	}
	if err := add(s.theme.Files, "", map[string]string{"theme.css": "css/theme.css"}); err != nil {
		return err
	}
	if err := s.buildManifest(); err != nil {
		return err
	}
	return s.buildLangJS()
}

func (s *Server) buildManifest() error {
	raw, err := fs.ReadFile(webassets.FS, "static/manifest.webmanifest")
	if err != nil {
		return err
	}
	var m map[string]any
	if err := json.Unmarshal(raw, &m); err != nil {
		return err
	}
	for _, key := range []string{"name", "short_name", "description"} {
		m[key] = s.t(m[key].(string))
	}
	m["lang"], m["theme_color"], m["background_color"] = s.lang.Code, s.theme.Color, s.theme.Background
	s.assets["manifest.webmanifest"], err = json.MarshalIndent(m, "", "  ")
	return err
}

// buildLangJS skriver js/lang.js med de texter som JavaScripten använder.
func (s *Server) buildLangJS() error {
	names, err := fs.Glob(webassets.FS, "static/js/*.js")
	if err != nil {
		return err
	}
	var code strings.Builder
	for _, n := range names {
		raw, err := fs.ReadFile(webassets.FS, n)
		if err != nil {
			return err
		}
		code.Write(raw)
	}
	used := map[string]string{}
	for from, to := range s.lang.Texts {
		if strings.Contains(code.String(), from) {
			used[from] = to
		}
	}
	letters, err := json.Marshal(s.morse.CipherLetters())
	if err != nil {
		return err
	}
	texts, err := json.Marshal(used) // nycklarna i bokstavsordning: samma fil varje gång
	if err != nil {
		return err
	}
	s.assets["js/lang.js"] = []byte("// Skapad av servern ur lang/" + s.lang.Code + ".\nexport const letters = " +
		string(letters) + ";\nexport const texts = " + string(texts) + ";\n")
	return nil
}

// asset ger en fil ur web/static, eller språkets eller temats i stället.
func (s *Server) asset(name string) ([]byte, error) {
	if body, ok := s.assets[name]; ok {
		return body, nil
	}
	return fs.ReadFile(webassets.FS, "static/"+name)
}

// handleStatic serverar /static/.
func (s *Server) handleStatic(files http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if body, ok := s.assets[r.URL.Path]; ok {
			http.ServeContent(w, r, path.Base(r.URL.Path), time.Time{}, bytes.NewReader(body))
			return
		}
		files.ServeHTTP(w, r)
	})
}
