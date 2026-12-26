// gast skriver ut gästläget som en fristående webbsida, utan server.
//
//	go run ./cmd/gast -base /HemligaTelegrafen -out dist/gast -lang en -theme marin
package main

import (
	"flag"
	"log"
	"os"
	"path/filepath"

	"hemligatelegrafen/internal/config"
	"hemligatelegrafen/internal/db"
	"hemligatelegrafen/internal/morse"
	"hemligatelegrafen/internal/web"
	"hemligatelegrafen/lang"
)

func main() {
	out := flag.String("out", "dist/gast", "mapp att skriva till (skapas, måste vara tom)")
	base := flag.String("base", "", "sidans adress på värden, t.ex. /HemligaTelegrafen")
	langCode := flag.String("lang", "sv", "språk, en mapp i lang/")
	theme := flag.String("theme", "", "tema, en mapp i themes/ (tomt = originalet)")
	flag.Parse()
	if err := run(*out, *base, config.Config{Lang: *langCode, Theme: *theme}); err != nil {
		log.Fatalf("gast: %v", err)
	}
	log.Printf("Gästläget ligger i %s", *out)
}

func run(out, base string, cfg config.Config) error {
	language, err := lang.Load(cfg.Lang)
	if err != nil {
		return err
	}
	// Orden finns i migreringarna, så en tillfällig databas räcker.
	tmp, err := os.MkdirTemp("", "gast")
	if err != nil {
		return err
	}
	defer os.RemoveAll(tmp)
	database, err := db.Open(filepath.Join(tmp, "gast.db"))
	if err != nil {
		return err
	}
	defer database.Close()
	if err := db.SeedLanguage(database, language.Code, language.Words, language.Filter); err != nil {
		return err
	}
	server, err := web.New(database, cfg, morse.PublicFor(language.Letters, nil))
	if err != nil {
		return err
	}
	return server.ExportGuest(out, base)
}
