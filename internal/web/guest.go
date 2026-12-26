package web

// guest.go – gästläget: träna och skriva hemliga telegram utan konto. Servern ritar bara sidorna; svårighet,
// avatar, stjärnor och märken sparas i webbläsaren (static/js/guest.js).
// Telegrammen ligger helt i länken man delar (static/js/letter.js).
// Samma sidor kan skrivas ut som en fristående webbsida (ExportGuest), så att
// spelet går att spela från t.ex. GitHub Pages utan någon server alls.

import (
	"bytes"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"io"
	"io/fs"
	"maps"
	"net/http"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"slices"
	"strings"

	"hemligatelegrafen/internal/db"
	"hemligatelegrafen/lang"
	webassets "hemligatelegrafen/web"
)

const guestRoot = "/gast/"

var guestDifficulties = []string{"nyborjare", "aspirant", "agent"}

// guestTrainPath: träningssidan ser olika ut per svårighetsgrad, så den finns
// i en version för varje. guest.js väljer rätt.
func guestTrainPath(difficulty string) string {
	if difficulty == "nyborjare" {
		return guestRoot + "trana/"
	}
	return guestRoot + "trana/" + difficulty + "/"
}

// guestSecretPages är sidorna för hemliga telegram, lånade av de vanliga.
var guestSecretPages = map[string]struct{ title, page string }{
	guestRoot + "hemlig/":   {"Hemligt telegram", "secret"},
	guestRoot + "telegram/": {"Telegram", "telegram"},
	guestRoot + "knack/":    {"Kodknäckaren", "crack"},
}

// asGuest är servern med gästens konfiguration (märkestexterna skiljer sig).
func (s *Server) asGuest() *Server {
	g := *s
	professions := map[string]string{}
	for group, name := range agentDifficultyNames {
		professions[group] = s.t(name)
	}
	g.morse = s.morse.ForGuest(professions, s.t("Klara ett skicka-uppdrag."))
	return &g
}

func (s *Server) guestPage(title, page, difficulty string, static bool) Page {
	return Page{
		Title:      title,
		User:       &UserInfo{DisplayName: s.t("Gäst"), Rank: s.morse.RankFor(nil, "")},
		Alphabet:   s.morse.Alphabet.Letters,
		Difficulty: difficulty,
		Data:       map[string]any{"Page": page},
		Guest:      true,
		Static:     static,
	}
}

// guestFile ger innehållet på en av gästlägets adresser.
func (s *Server) guestFile(urlPath string, static bool) ([]byte, error) {
	g := s.asGuest()
	var buf bytes.Buffer
	switch urlPath {
	case guestRoot + "config.json":
		cfg, err := g.configWithWords()
		if err != nil {
			return nil, err
		}
		enc := json.NewEncoder(&buf)
		enc.SetEscapeHTML(false)
		err = enc.Encode(cfg)
		return buf.Bytes(), err
	case guestRoot + "manifest.webmanifest":
		raw, err := s.asset("manifest.webmanifest")
		if err != nil {
			return nil, err
		}
		var m map[string]any
		if err := json.Unmarshal(raw, &m); err != nil {
			return nil, err
		}
		m["id"], m["start_url"], m["scope"] = guestRoot, guestRoot, guestRoot
		m["description"] = s.t("Morsekod-spel för unga agenter.")
		return json.MarshalIndent(m, "", "  ")
	case guestRoot:
		page := g.guestPage("Hem", "home", "nyborjare", static)
		levels, err := g.levelViews(0, "nyborjare")
		if err != nil {
			return nil, err
		}
		g.homeData(&page, levels, nil)
		// Varje pryl finns både som siluett och tjänad; guest.js tar bort den
		// som inte stämmer.
		all := map[string]bool{}
		for _, b := range g.morse.Badges {
			all[b.Key] = true
		}
		page.Data["Gadgets"] = append(g.gadgetBoard(nil), g.gadgetBoard(all)...)
		page.Data["Wall"] = g.earnedExtras(wallSlots, all)
		err = g.tpl["home"].ExecuteTemplate(&buf, "layout", page)
		return buf.Bytes(), err
	}
	if p, ok := guestSecretPages[urlPath]; ok {
		page := g.guestPage(p.title, p.page, "nyborjare", static)
		page.Data["Msg"] = &db.Message{} // fylls i av letter.js ur länken
		err := g.tpl[p.page].ExecuteTemplate(&buf, "layout", page)
		return buf.Bytes(), err
	}
	for _, d := range guestDifficulties {
		if urlPath != guestTrainPath(d) {
			continue
		}
		page := g.guestPage("Träna", "training", d, static)
		levels, err := g.levelViews(0, d)
		if err != nil {
			return nil, err
		}
		g.trainingData(&page, levels)
		err = g.tpl["training"].ExecuteTemplate(&buf, "layout", page)
		return buf.Bytes(), err
	}
	return nil, fs.ErrNotExist
}

func guestPaths() []string {
	paths := []string{guestRoot, guestRoot + "config.json", guestRoot + "manifest.webmanifest"}
	for _, d := range guestDifficulties {
		paths = append(paths, guestTrainPath(d))
	}
	for p := range guestSecretPages {
		paths = append(paths, p)
	}
	slices.Sort(paths) // samma ordning varje gång ger samma innehållssumma
	return paths
}

func (s *Server) handleGuest(w http.ResponseWriter, r *http.Request) {
	body, err := s.guestFile(r.URL.Path, false)
	if err != nil {
		s.logger.Printf("gästläget: %v", err)
		s.httpError(w, "internt fel", http.StatusInternalServerError)
		return
	}
	ct := "text/html; charset=utf-8"
	switch path.Ext(r.URL.Path) {
	case ".json":
		ct = "application/json; charset=utf-8"
	case ".webmanifest":
		ct = "application/manifest+json"
	}
	w.Header().Set("Content-Type", ct)
	w.Header().Set("Cache-Control", "no-cache")
	_, _ = w.Write(body)
}

var precacheRe = regexp.MustCompile(`(?s)const PRECACHE = \[.*?\];`)

// ExportGuest skriver gästläget som en fristående webbsida i mappen out.
// base är sidans adress på värden, t.ex. "/HemligaTelegrafen" (tom = roten).
func (s *Server) ExportGuest(out, base string) error {
	base = strings.TrimSuffix(base, "/")
	rebase := strings.NewReplacer("/static/", base+"/static/", guestRoot, base+"/", "'/sw.js'", "'"+base+"/sw.js'")
	sum := sha256.New()
	var precache []string
	save := func(name string, body []byte) error {
		switch path.Ext(name) {
		case ".html", ".js", ".css", ".json", ".webmanifest":
			body = []byte(rebase.Replace(string(body)))
		}
		fmt.Fprintf(sum, "%s %d ", name, len(body))
		sum.Write(body)
		file := filepath.Join(out, filepath.FromSlash(name))
		if err := os.MkdirAll(filepath.Dir(file), 0o755); err != nil {
			return err
		}
		return os.WriteFile(file, body, 0o644)
	}
	for _, p := range guestPaths() {
		body, err := s.guestFile(p, true)
		if err != nil {
			return err
		}
		name := strings.TrimPrefix(p, guestRoot)
		precache = append(precache, base+"/"+name)
		if name == "" || strings.HasSuffix(name, "/") {
			name += "index.html"
		}
		if err := save(name, body); err != nil {
			return err
		}
	}
	// Originalets filer och de som bara finns i språket eller temat.
	names := map[string]bool{}
	for name := range s.assets {
		names[name] = true
	}
	err := fs.WalkDir(webassets.FS, "static", func(p string, d fs.DirEntry, err error) error {
		if err == nil && !d.IsDir() {
			names[strings.TrimPrefix(p, "static/")] = true
		}
		return err
	})
	if err != nil {
		return err
	}
	delete(names, "sw.js")
	delete(names, "manifest.webmanifest")
	for _, name := range slices.Sorted(maps.Keys(names)) {
		p := "static/" + name
		body, err := s.asset(name)
		if err != nil {
			return err
		}
		// De stora avatarerna sparas för offline först när de visats.
		if !strings.HasPrefix(p, "static/img/avatar/stor/") {
			precache = append(precache, base+"/"+p)
		}
		if err := save(p, body); err != nil {
			return err
		}
	}
	f, err := webassets.FS.Open("static/sw.js")
	if err != nil {
		return err
	}
	defer f.Close()
	raw, err := io.ReadAll(f)
	if err != nil {
		return err
	}
	list, err := json.Marshal(precache)
	if err != nil {
		return err
	}
	// Ny innehållssumma ger en ny cache, så att uppdateringar slår igenom. Flera
	// språk på samma adress har var sin.
	cacheLang := ""
	if s.lang.Code != lang.Source {
		cacheLang = s.lang.Code + "-"
	}
	sw := strings.ReplaceAll(string(raw), "'/offline'", "'"+guestRoot+"'")
	sw = strings.Replace(sw, "'ht-v2'", fmt.Sprintf("'ht-gast-%s%x'", cacheLang, sum.Sum(nil)[:6]), 1)
	sw = precacheRe.ReplaceAllLiteralString(sw, "const PRECACHE = [];")
	sw = rebase.Replace(sw)
	sw = strings.Replace(sw, "const PRECACHE = [];", "const PRECACHE = "+string(list)+";", 1)
	if err := os.WriteFile(filepath.Join(out, "sw.js"), []byte(sw), 0o644); err != nil {
		return err
	}
	// GitHub Pages ska servera filerna som de är.
	return os.WriteFile(filepath.Join(out, ".nojekyll"), nil, 0o644)
}
