package web

import (
	"encoding/json"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

// TestGuestPages: gästläget nås utan inloggning, men öppnar inget annat.
func TestGuestPages(t *testing.T) {
	s, _ := newServer(t)
	c := newClient(t, s.Routes())

	if _, body := c.get(t, "/login"); !strings.Contains(body, `href="/gast/"`) {
		t.Error("inloggningen ska ha en länk till gästläget")
	}
	for _, p := range guestPaths() {
		if code, _ := c.get(t, p); code != http.StatusOK {
			t.Errorf("%s: %d", p, code)
		}
	}
	_, home := c.get(t, "/gast/")
	for _, not := range []string{`href="/radio"`, `href="/inkorg"`, `action="/logout"`, `href="/trana"`} {
		if strings.Contains(home, not) {
			t.Errorf("gästens Hem ska inte ha %s", not)
		}
	}
	for _, p := range []string{"/gast/hemlig/", "/gast/telegram/", "/gast/knack/"} {
		_, page := c.get(t, p)
		for _, not := range []string{`href="/radio`, `href="/inkorg`, "data-recipient"} {
			if strings.Contains(page, not) {
				t.Errorf("%s ska inte ha %s", p, not)
			}
		}
	}
	_, body := c.get(t, "/gast/config.json")
	var cfg map[string]any
	if err := json.Unmarshal([]byte(body), &cfg); err != nil || cfg["guest"] == nil {
		t.Errorf("gästens konfiguration saknar reglerna: %v", err)
	}
	if code, _ := c.get(t, "/api/config"); code != http.StatusUnauthorized {
		t.Errorf("api:et ska fortfarande kräva inloggning, fick %d", code)
	}
	if code, _ := c.get(t, "/gast/finns-inte"); code != http.StatusNotFound {
		t.Errorf("okänd gästsida: %d", code)
	}
}

// TestExportGuest: den fristående sidan får inte peka på något som bara finns
// på en server, och alla filer som sparas för offline ska finnas.
func TestExportGuest(t *testing.T) {
	s, _ := newServer(t)
	out := t.TempDir()
	if err := s.ExportGuest(out, "/Spel"); err != nil {
		t.Fatal(err)
	}
	link := regexp.MustCompile(`(?:href|src|action)="(/[^"]*)"`)
	exists := func(from, url string) {
		name, ok := strings.CutPrefix(url, "/Spel/")
		if !ok {
			t.Errorf("%s länkar utanför sidan: %s", from, url)
			return
		}
		if name == "" || strings.HasSuffix(name, "/") {
			name += "index.html"
		}
		if _, err := os.Stat(filepath.Join(out, filepath.FromSlash(name))); err != nil {
			t.Errorf("%s: %s finns inte", from, url)
		}
	}
	for _, page := range []string{"index.html", "trana/index.html", "trana/aspirant/index.html", "trana/agent/index.html", "hemlig/index.html", "telegram/index.html", "knack/index.html"} {
		raw, err := os.ReadFile(filepath.Join(out, page))
		if err != nil {
			t.Fatal(err)
		}
		for _, m := range link.FindAllStringSubmatch(string(raw), -1) {
			exists(page, m[1])
		}
	}
	raw, err := os.ReadFile(filepath.Join(out, "sw.js"))
	if err != nil {
		t.Fatal(err)
	}
	m := regexp.MustCompile(`const PRECACHE = (\[.*?\]);`).FindSubmatch(raw)
	var list []string
	if m == nil || json.Unmarshal(m[1], &list) != nil || len(list) < 50 {
		t.Fatalf("sw.js saknar listan med filer (%d)", len(list))
	}
	for _, url := range list {
		exists("sw.js", url)
	}
}
