// Package lang innehåller spelets språk. Varje språk är en mapp:
//
//	lang/<kod>/lang.json   namn, extra bokstäver, månader och ordfiltrets startord
//	lang/<kod>/texts.json  översättningar, med den svenska texten som nyckel
//	lang/<kod>/words.json  träningens ord per nivå
//	lang/<kod>/img/        bilder som ersätter dem i web/static/img (frivilligt)
//
// Svenskan är källspråket: dess texter står i koden och dess ord i
// databasens migreringar, så lang/sv har bara lang.json.
package lang

import (
	"embed"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"regexp"
	"slices"
	"strings"

	"hemligatelegrafen/internal/morse"
)

//go:embed */*
var files embed.FS

// Source är språket som texterna i koden är skrivna på.
const Source = "sv"

// Language är ett inläst språk.
type Language struct {
	Code    string         `json:"-"`
	Name    string         `json:"name"`
	Letters []morse.Letter `json:"letters"` // utöver A–Z, i alfabetisk ordning
	Months  []string       `json:"months"`  // tolv korta namn
	Filter  []string       `json:"filter"`  // startord i ordfiltret (tomt för svenska: de finns i migrering 004)

	Texts map[string]string `json:"-"`
	Words map[int][]string  `json:"-"`
}

var codeRe = regexp.MustCompile(`^[a-z]{2,3}(-[a-z0-9]+)?$`)

// Load läser ett språk. Tom kod ger svenska.
func Load(code string) (*Language, error) {
	code = strings.ToLower(strings.TrimSpace(code))
	if code == "" {
		code = Source
	}
	l := &Language{Code: code, Texts: map[string]string{}, Words: map[int][]string{}}
	if !codeRe.MatchString(code) {
		return nil, fmt.Errorf("ogiltig språkkod %q, välj en av %s", code, strings.Join(Codes(), ", "))
	}
	if err := l.read("lang.json", &l); err != nil {
		if errors.Is(err, fs.ErrNotExist) {
			return nil, fmt.Errorf("språket %q finns inte, välj ett av %s", code, strings.Join(Codes(), ", "))
		}
		return nil, err
	}
	if len(l.Months) != 12 {
		return nil, fmt.Errorf("lang/%s/lang.json: months ska ha tolv namn", code)
	}
	if code == Source {
		return l, nil
	}
	if err := l.read("texts.json", &l.Texts); err != nil {
		return nil, err
	}
	if err := l.read("words.json", &l.Words); err != nil {
		return nil, err
	}
	return l, nil
}

func (l *Language) read(name string, dst any) error {
	raw, err := files.ReadFile(l.Code + "/" + name)
	if err != nil {
		return err
	}
	if err := json.Unmarshal(raw, dst); err != nil {
		return fmt.Errorf("lang/%s/%s: %w", l.Code, name, err)
	}
	return nil
}

// Codes ger alla språk som finns.
func Codes() []string {
	entries, _ := files.ReadDir(".")
	var out []string
	for _, e := range entries {
		if e.IsDir() {
			out = append(out, e.Name())
		}
	}
	slices.Sort(out)
	return out
}

// Images är språkets egna bilder, eller nil.
func (l *Language) Images() fs.FS {
	if _, err := fs.Stat(files, l.Code+"/img"); err != nil {
		return nil
	}
	sub, _ := fs.Sub(files, l.Code+"/img")
	return sub
}

// T översätter en svensk text. Saknas översättningen används svenskan.
// {0}, {1} … byts mot args, så att ett språk kan ha en annan ordföljd.
func (l *Language) T(text string, args ...any) string {
	if tr := l.Texts[text]; tr != "" {
		text = tr
	}
	return Fill(text, args...)
}

// Fill sätter in args i stället för {0}, {1} ….
func Fill(text string, args ...any) string {
	if len(args) == 0 {
		return text
	}
	pairs := make([]string, 0, 2*len(args))
	for i, a := range args {
		pairs = append(pairs, fmt.Sprintf("{%d}", i), fmt.Sprint(a))
	}
	return strings.NewReplacer(pairs...).Replace(text)
}
