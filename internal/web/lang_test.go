package web

import (
	"io"
	"log"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"hemligatelegrafen/internal/config"
	"hemligatelegrafen/internal/db"
	"hemligatelegrafen/internal/morse"
	"hemligatelegrafen/lang"
)

func englishServer(t *testing.T, theme string) *Server {
	t.Helper()
	database, err := db.Open(filepath.Join(t.TempDir(), "en.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { database.Close() })
	en, err := lang.Load("en")
	if err != nil {
		t.Fatal(err)
	}
	for range 2 { // andra starten ska vara ofarlig
		if err := db.SeedLanguage(database, en.Code, en.Words, en.Filter); err != nil {
			t.Fatal(err)
		}
	}
	s, err := New(database, config.Config{Lang: "en", Theme: theme}, morse.PublicFor(en.Letters, nil))
	if err != nil {
		t.Fatal(err)
	}
	s.logger = log.New(io.Discard, "", 0)
	return s
}

var (
	swedishRe = regexp.MustCompile("[^\\n<>\"]*[åäöÅÄÖ][^\\n<>\"]*")
	commentRe = regexp.MustCompile("(?s)<!--.*?-->")
)

// TestEnglishGuest skriver ut hela gästläget på engelska och letar efter
// svenska som blivit kvar.
func TestEnglishGuest(t *testing.T) {
	s := englishServer(t, "marin")
	out := t.TempDir()
	if err := s.ExportGuest(out, "/spel/en"); err != nil {
		t.Fatal(err)
	}
	read := func(name string) string {
		raw, err := os.ReadFile(filepath.Join(out, name))
		if err != nil {
			t.Fatal(err)
		}
		return string(raw)
	}
	for _, p := range guestPaths() {
		name := strings.TrimPrefix(p, guestRoot)
		if name == "" || strings.HasSuffix(name, "/") {
			name += "index.html"
		}
		if left := swedishRe.FindString(commentRe.ReplaceAllString(read(name), "")); left != "" {
			t.Errorf("%s: svensk text kvar: %q", name, left)
		}
	}
	for name, want := range map[string]string{
		"index.html":           `<html lang="en">`,
		"config.json":          "MEET ME AT NOON",
		"manifest.webmanifest": `"lang": "en"`,
		"static/js/lang.js":    `letters = "ABCDEFGHIJKLMNOPQRSTUVWXYZ"`,
		"static/css/theme.css": "--phosphor:",
		"sw.js":                "ht-gast-en-",
	} {
		if !strings.Contains(read(name), want) {
			t.Errorf("%s saknar %q", name, want)
		}
	}
	if !strings.Contains(read("index.html"), `content="#0f1b2a"`) {
		t.Error("temats färg saknas i sidhuvudet")
	}
}

func TestEnglishServer(t *testing.T) {
	s := englishServer(t, "")
	get := func(path string) string {
		rec := httptest.NewRecorder()
		s.Routes().ServeHTTP(rec, httptest.NewRequest(http.MethodGet, path, nil))
		if rec.Code != http.StatusOK && rec.Code != http.StatusUnauthorized {
			t.Fatalf("%s: %d", path, rec.Code)
		}
		return rec.Body.String()
	}
	for path, want := range map[string]string{
		"/login":                       "Continue as guest",
		"/offline":                     "No contact with base",
		"/api/config":                  "You are not logged in.",
		"/static/js/lang.js":           "Listen carefully",
		"/static/manifest.webmanifest": "The Secret Telegraph",
	} {
		if body := get(path); !strings.Contains(body, want) {
			t.Errorf("%s saknar %q", path, want)
		}
	}
	// En ny engelsk server har inte de svenska startorden: FAN är en fläkt.
	words, err := db.FilterWords(s.db)
	if err != nil || filterHit("I AM A FAN", words) != "" || filterHit("YOU IDIOT", words) == "" {
		t.Errorf("ordfiltret på engelska: %v (%v)", words, err)
	}
	if out, err := s.morse.Encipher("spegel", "", "ABZ"); err != nil || out != "ZYA" {
		t.Errorf("spegeln på engelska: %q (%v)", out, err)
	}
	if _, err := s.morse.Encipher("caesar", "26", "ABZ"); err == nil {
		t.Error("26 steg är ett helt varv på engelska och ska inte gå")
	}
}

func TestUnknownLanguageAndTheme(t *testing.T) {
	database, err := db.Open(filepath.Join(t.TempDir(), "x.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer database.Close()
	for _, cfg := range []config.Config{{Lang: "xx"}, {Lang: "../en"}, {Theme: "finns-inte"}} {
		if _, err := New(database, cfg, morse.Public(nil)); err == nil {
			t.Errorf("%+v ska ge ett begripligt fel vid start", cfg)
		}
	}
}
