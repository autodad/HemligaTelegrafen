// gast skriver ut gästläget som en fristående webbsida, utan server.
//
//	go run ./cmd/gast -base /HemligaTelegrafen -out dist/gast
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
)

func main() {
	out := flag.String("out", "dist/gast", "mapp att skriva till (skapas, måste vara tom)")
	base := flag.String("base", "", "sidans adress på värden, t.ex. /HemligaTelegrafen")
	flag.Parse()
	if err := run(*out, *base); err != nil {
		log.Fatalf("gast: %v", err)
	}
	log.Printf("Gästläget ligger i %s", *out)
}

func run(out, base string) error {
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
	server, err := web.New(database, config.Config{}, morse.Public(nil))
	if err != nil {
		return err
	}
	return server.ExportGuest(out, base)
}
