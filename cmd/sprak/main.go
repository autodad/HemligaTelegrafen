// sprak visar hur långt översättningarna har kommit och lägger upp nya språk.
//
//	go run ./cmd/sprak            läget för alla språk
//	go run ./cmd/sprak -ny de     skapar lang/de att fylla i
//	go run ./cmd/sprak -synk de   lägger till nya texter och tar bort gamla
package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"regexp"

	"hemligatelegrafen/internal/langcheck"
	"hemligatelegrafen/lang"
)

func main() {
	log.SetFlags(0)
	create := flag.String("ny", "", "språkkod för ett nytt språk, t.ex. de")
	sync := flag.String("synk", "", "språkkod vars texts.json ska uppdateras")
	flag.Parse()
	texts, err := langcheck.Texts(".")
	if err != nil {
		log.Fatalf("sprak: kör i projektets mapp: %v", err)
	}
	switch {
	case *create != "":
		err = newLanguage(*create, texts)
	case *sync != "":
		var l *lang.Language
		if l, err = lang.Load(*sync); err == nil && l.Code == lang.Source {
			err = fmt.Errorf("svenskan står i koden")
		}
		if err == nil {
			err = langcheck.WriteTexts(filepath.Join("lang", l.Code, "texts.json"), texts, l.Texts)
		}
	default:
		if !status(texts) {
			os.Exit(1)
		}
	}
	if err != nil {
		log.Fatalf("sprak: %v", err)
	}
}

func newLanguage(code string, texts []string) error {
	if !regexp.MustCompile(`^[a-z]{2,3}(-[a-z0-9]+)?$`).MatchString(code) {
		return fmt.Errorf("%q är ingen språkkod", code)
	}
	dir := filepath.Join("lang", code)
	if err := os.Mkdir(dir, 0o755); err != nil {
		return err
	}
	english, err := lang.Load("en")
	if err != nil {
		return err
	}
	english.Name = "TODO"
	for name, v := range map[string]any{
		"lang.json":  english,
		"words.json": map[string][]string{"1": {}, "2": {}, "3": {}, "4": {}, "5": {}, "6": {}, "7": {}, "8": {}},
	} {
		raw, err := json.MarshalIndent(v, "", "  ")
		if err != nil {
			return err
		}
		if err := os.WriteFile(filepath.Join(dir, name), append(raw, '\n'), 0o644); err != nil {
			return err
		}
	}
	fmt.Printf("Skapade %s. Fyll i filerna och kör: go run ./cmd/sprak\n", dir)
	return langcheck.WriteTexts(filepath.Join(dir, "texts.json"), texts, nil)
}

func status(texts []string) bool {
	ok := true
	for _, code := range lang.Codes() {
		if code == lang.Source {
			continue
		}
		l, err := lang.Load(code)
		if err != nil {
			fmt.Printf("%s: %v\n", code, err)
			ok = false
			continue
		}
		r := langcheck.Check(l, texts)
		fmt.Printf("%s (%s): %d av %d texter översatta\n", code, l.Name, len(texts)-len(r.Missing), len(texts))
		for _, list := range []struct {
			title string
			items []string
		}{{"Saknas", r.Missing}, {"Finns inte längre", r.Stale}, {"Fel", r.Problems}} {
			if len(list.items) > 0 {
				fmt.Printf("  %s:\n", list.title)
			}
			for _, item := range list.items {
				fmt.Printf("    %s\n", item)
			}
		}
		ok = ok && len(r.Problems) == 0
	}
	return ok
}
