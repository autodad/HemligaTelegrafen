// agentctl skapar och hanterar konton i Hemliga Telegrafen.
// Barn kan inte registrera sig själva – en vuxen kör detta verktyg.
//
//	agentctl create <agentnamn>        (AGENT_PASSWORD=valfritt lösenord)
//	agentctl passwd <agentnamn>        (byt lösenord)
//	agentctl list
//	agentctl delete <agentnamn>
//	agentctl seed-demo                 (skapar agent1 och agent2)
package main

import (
	"crypto/rand"
	"database/sql"
	"fmt"
	"math/big"
	"os"
	"strings"

	"hemligatelegrafen/internal/auth"
	"hemligatelegrafen/internal/config"
	"hemligatelegrafen/internal/db"
	"hemligatelegrafen/lang"
)

func main() {
	if len(os.Args) < 2 {
		usage()
	}
	cfg := config.Load()
	database, err := db.Open(cfg.DBPath)
	if err != nil {
		fatal("databas: %v", err)
	}
	defer database.Close()
	// Som i servern, så att språket är på plats även om kontona skapas först.
	language, err := lang.Load(cfg.Lang)
	if err != nil {
		fatal("HT_LANG: %v", err)
	}
	if err := db.SeedLanguage(database, language.Code, language.Words, language.Filter); err != nil {
		fatal("ordlistor: %v", err)
	}

	switch os.Args[1] {
	case "create":
		requireArg("agentnamn")
		createUser(database, os.Args[2])
	case "passwd":
		requireArg("agentnamn")
		setPassword(database, os.Args[2])
	case "list":
		listUsers(database)
	case "delete":
		requireArg("agentnamn")
		if err := db.DeleteUser(database, strings.ToLower(os.Args[2])); err != nil {
			fatal("kunde inte radera: %v", err)
		}
		fmt.Println("Kontot är borta.")
	case "seed-demo":
		seedDemo(database)
	default:
		usage()
	}
}

func usage() {
	fmt.Fprintln(os.Stderr, `användning:
  agentctl create <agentnamn>
  agentctl passwd <agentnamn>
  agentctl list
  agentctl delete <agentnamn>
  agentctl seed-demo`)
	os.Exit(2)
}

func requireArg(name string) {
	if len(os.Args) < 3 {
		fmt.Fprintf(os.Stderr, "saknar %s\n", name)
		usage()
	}
}

// passwordFor hämtar lösenord från AGENT_PASSWORD eller slumpar ett.
func passwordFor() (string, bool) {
	if p := os.Getenv("AGENT_PASSWORD"); p != "" {
		return p, true
	}
	return randomPassword(), false
}

func createUser(database *sql.DB, rawName string) {
	name := strings.ToLower(strings.TrimSpace(rawName))
	if err := auth.ValidateUsername(name); err != nil {
		fatal("%v", err)
	}
	password, fromEnv := passwordFor()
	if !fromEnv {
		password = randomPassword()
	}
	if err := auth.ValidatePassword(password); err != nil {
		fatal("%v", err)
	}
	hash, err := auth.HashPassword(password)
	if err != nil {
		fatal("hash: %v", err)
	}
	if _, err := db.CreateUser(database, name, hash); err != nil {
		fatal("kunde inte skapa konto: %v", err)
	}
	fmt.Printf("Agenten %q är skapad.\n", name)
	if !fromEnv {
		fmt.Printf("Lösenord (skrivs bara ut en gång, spara det!): %s\n", password)
	} else {
		fmt.Println("Lösenordet togs från AGENT_PASSWORD.")
	}
}

func setPassword(database *sql.DB, rawName string) {
	name := strings.ToLower(strings.TrimSpace(rawName))
	password, fromEnv := passwordFor()
	if !fromEnv {
		password = randomPassword()
	}
	if err := auth.ValidatePassword(password); err != nil {
		fatal("%v", err)
	}
	hash, err := auth.HashPassword(password)
	if err != nil {
		fatal("hash: %v", err)
	}
	if err := db.UpdatePassword(database, name, hash); err != nil {
		fatal("kunde inte byta lösenord: %v", err)
	}
	fmt.Printf("Nytt lösenord satt för %q.\n", name)
	if !fromEnv {
		fmt.Printf("Lösenord (skrivs bara ut en gång): %s\n", password)
	}
}

func listUsers(database *sql.DB) {
	rows, err := database.Query(`SELECT username, created_at FROM users ORDER BY username`)
	if err != nil {
		fatal("lista: %v", err)
	}
	defer rows.Close()
	n := 0
	for rows.Next() {
		var name, created string
		if err := rows.Scan(&name, &created); err != nil {
			fatal("lista: %v", err)
		}
		fmt.Printf("%-20s skapad %s\n", name, created)
		n++
	}
	if n == 0 {
		fmt.Println("Inga agenter ännu – skapa med: agentctl create <agentnamn>")
	}
}

func seedDemo(database *sql.DB) {
	for _, name := range []string{"agent1", "agent2"} {
		password := os.Getenv(strings.ToUpper(name) + "_PASSWORD")
		if password == "" {
			password = randomPassword()
		}
		if err := auth.ValidatePassword(password); err != nil {
			fatal("%s: %v", name, err)
		}
		hash, err := auth.HashPassword(password)
		if err != nil {
			fatal("hash: %v", err)
		}
		if _, err := db.CreateUser(database, name, hash); err != nil {
			if err == db.ErrTaken {
				fmt.Printf("Agenten %q finns redan – hoppar över.\n", name)
				continue
			}
			fatal("kunde inte skapa %s: %v", name, err)
		}
		fmt.Printf("Agenten %q skapad. Lösenord (skrivs bara ut en gång): %s\n", name, password)
	}
	fmt.Println("Tips: starta servern och logga in som agent1 i en flik och agent2 i en annan.")
}

const pwAlphabet = "abcdefghjkmnpqrstuvwxyz23456789"

// randomPassword ger ett barnvänligt, slumpat lösenord (8 tecken).
func randomPassword() string {
	out := make([]rune, 8)
	for i := range out {
		n, err := rand.Int(rand.Reader, big.NewInt(int64(len(pwAlphabet))))
		if err != nil {
			fatal("slumptal: %v", err)
		}
		out[i] = rune(pwAlphabet[n.Int64()])
	}
	return string(out)
}

func fatal(format string, args ...any) {
	fmt.Fprintf(os.Stderr, "agentctl: "+format+"\n", args...)
	os.Exit(1)
}
