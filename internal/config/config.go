// Package config läser serverns miljövariabler.
//
// GDPR: appen samlar aldrig in personuppgifter. Miljövariablerna styr bara
// teknikval (adress, databasfil, cookies, extra bokstäver).
package config

import (
	"os"
	"strings"
)

type Config struct {
	Addr          string   // HT_ADDR, default ":8080"
	DBPath        string   // HT_DB, default "data/telegrafen.db"
	SecureCookies bool     // HT_SECURE_COOKIES=1 bakom HTTPS-reverse-proxy
	ExtraLetters  []string // HT_EXTRA_LETTERS, t.ex. "ÅÄÖ" (default: bara A–Z)
	AdminPassword string   // HT_ADMIN_PASSWORD – låser /admin (minst 12 tecken)
	Lang          string   // HT_LANG, en mapp i lang/ (default "sv")
	Theme         string   // HT_THEME, en mapp i themes/ (tomt = originalet)
}

func Load() Config {
	return Config{
		Addr:          env("HT_ADDR", ":8080"),
		DBPath:        env("HT_DB", "data/telegrafen.db"),
		SecureCookies: env("HT_SECURE_COOKIES", "") == "1",
		ExtraLetters:  parseExtra(env("HT_EXTRA_LETTERS", "")),
		AdminPassword: os.Getenv("HT_ADMIN_PASSWORD"),
		Lang:          env("HT_LANG", "sv"),
		Theme:         env("HT_THEME", ""),
	}
}

func env(key, def string) string {
	if v := strings.TrimSpace(os.Getenv(key)); v != "" {
		return v
	}
	return def
}

// parseExtra delar upp listan. Bokstäver som inte finns i språket hoppas över
// när alfabetet byggs (morse.AlphabetFor).
func parseExtra(s string) []string {
	var out []string
	for _, part := range strings.Split(strings.ToUpper(s), ",") {
		part = strings.TrimSpace(part)
		if part == "" {
			continue
		}
		dup := false
		for _, have := range out {
			if have == part {
				dup = true
			}
		}
		if !dup {
			out = append(out, part)
		}
	}
	return out
}
