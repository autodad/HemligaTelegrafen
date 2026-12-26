package morse

// Level beskriver ett träningsuppdrag. Letters är hela bokstavsuppsättningen
// för nivån (kumulativ), NewLetters är de som är nya just här.
type Level struct {
	ID         int      `json:"id"`
	Name       string   `json:"name"`
	Desc       string   `json:"desc"`
	NewLetters []string `json:"newLetters"`
	Letters    []string `json:"letters"`
	Words      []string `json:"words"`   // fylls från tabellen wordlists av webblagret
	Prompts    int      `json:"prompts"` // antal uppgifter per uppdrag
	Listen     string   `json:"listen"`  // nyckel till timing.profiles
	Keyer      string   `json:"keyer"`   // nyckel till timing.keyer
	Requires   int      `json:"requires"`
	// Alphabet och Tree finns bara på nivåer som använder andra tecken än
	// det gemensamma alfabetet; annars gäller PublicConfig.Alphabet och Tree.
	Alphabet []Letter  `json:"alphabet,omitempty"`
	Tree     *TreeNode `json:"tree,omitempty"`
}

// StarsFor räknar stjärnor: allt rätt på första försöket = 3, ett fel = 2,
// minst 60 % (avrundat nedåt) = 1, annars 0.
func StarsFor(firstTry, total int) int {
	switch {
	case firstTry >= total:
		return 3
	case firstTry >= total-1:
		return 2
	case firstTry >= total*3/5:
		return 1
	}
	return 0
}

// allLetters är hela grundalfabetet A–Z.
func allLetters() []string { return chars(baseAlphabet) }

func chars(letters []Letter) []string {
	out := make([]string, len(letters))
	for i, l := range letters {
		out[i] = l.Char
	}
	return out
}

// Levels är nivåerna på svenska.
func Levels() []Level { return LevelsFor(Swedish) }

// LevelsFor är nivåerna för ett språk. A–Z introduceras i samma ordning på alla
// språk; språkets egna bokstäver kommer i nivå 8.
func LevelsFor(extra []Letter) []Level {
	full := FullAlphabet(extra)
	return []Level{
		{
			ID: 1, Name: "Signalen",
			Desc:       "Lär dig de två kortaste signalerna: en prick och ett streck.",
			NewLetters: []string{"E", "T"},
			Letters:    []string{"E", "T"},
			Prompts:    5,
			Listen:     "level1", Keyer: "level1", Requires: 0,
		},
		{
			ID: 2, Name: "Fyra tecken",
			Desc:       "Två nya signaler. Nu kan du bygga korta ord.",
			NewLetters: []string{"I", "M"},
			Letters:    []string{"E", "T", "I", "M"},
			Prompts:    5,
			Listen:     "level2", Keyer: "level2", Requires: 1,
		},
		{
			ID: 3, Name: "Kodknäckaren",
			Desc:       "Fler signaler och riktiga svenska ord.",
			NewLetters: []string{"A", "N", "S", "O", "L"},
			Letters:    []string{"E", "T", "I", "M", "A", "N", "S", "O", "L"},
			Prompts:    5,
			Listen:     "level3", Keyer: "level3", Requires: 2,
		},
		{
			ID: 4, Name: "Mästeragenten",
			Desc:       "Fyra nya signaler, längre ord och lite snabbare tempo.",
			NewLetters: []string{"R", "K", "D", "U"},
			Letters:    []string{"E", "T", "I", "M", "A", "N", "S", "O", "L", "R", "K", "D", "U"},
			Prompts:    5,
			Listen:     "level4", Keyer: "level4", Requires: 3,
		},
		{
			ID: 5, Name: "Signalspanaren",
			Desc:       "Sju nya signaler – och massor av nya ord.",
			NewLetters: []string{"B", "F", "G", "H", "J", "P", "V"},
			Letters: []string{"E", "T", "I", "M", "A", "N", "S", "O", "L", "R", "K", "D", "U",
				"B", "F", "G", "H", "J", "P", "V"},
			Prompts: 5,
			Listen:  "level5", Keyer: "level5", Requires: 4,
		},
		{
			ID: 6, Name: "Hela alfabetet",
			Desc:       "De sista, kluriga bokstäverna – nu kan du sända vilka ord som helst.",
			NewLetters: []string{"C", "Q", "W", "X", "Y", "Z"},
			Letters:    allLetters(),
			Prompts:    5,
			Listen:     "level6", Keyer: "level6", Requires: 5,
		},
		{
			ID: 7, Name: "Korta meningar",
			Desc:    "Sänd och avkoda hela hemliga meddelanden.",
			Letters: allLetters(),
			// En mening är lång – tre räcker för ett uppdrag.
			Prompts: 3,
			Listen:  "level7", Keyer: "level7", Requires: 6,
		},
		{
			ID: 8, Name: "Siffror och ÅÄÖ",
			Desc:       "De sista tecknen – nu kan du sända tal och hemliga koder.",
			NewLetters: chars(full[len(baseAlphabet):]),
			Letters:    chars(full),
			Prompts:    5,
			Listen:     "level8", Keyer: "level8", Requires: 7,
			Alphabet: full, Tree: BuildTree(full),
		},
	}
}
