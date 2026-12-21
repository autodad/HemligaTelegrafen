package morse

// Level beskriver ett träningsuppdrag. Letters är hela bokstavsuppsättningen
// för nivån (kumulativ), NewLetters är de som är nya just här.
type Level struct {
	ID         int      `json:"id"`
	Name       string   `json:"name"`
	Desc       string   `json:"desc"`
	NewLetters []string `json:"newLetters"`
	Letters    []string `json:"letters"`
	Words      []string `json:"words"`
	Listen     string   `json:"listen"` // nyckel till timing.profiles
	Keyer      string   `json:"keyer"`  // nyckel till timing.keyer
	Requires   int      `json:"requires"`
}

func Levels() []Level {
	return []Level{
		{
			ID: 1, Name: "Signalen",
			Desc:       "Lär dig de två kortaste signalerna: en prick och ett streck.",
			NewLetters: []string{"E", "T"},
			Letters:    []string{"E", "T"},
			Words:      []string{"E", "T", "EE", "ET", "TE", "TET"},
			Listen:     "level1", Keyer: "level1", Requires: 0,
		},
		{
			ID: 2, Name: "Fyra tecken",
			Desc:       "Två nya signaler: I och M. Nu kan du bygga korta ord.",
			NewLetters: []string{"I", "M"},
			Letters:    []string{"E", "T", "I", "M"},
			Words:      []string{"EM", "IT", "ME", "TI", "MET", "MITT"},
			Listen:     "level2", Keyer: "level2", Requires: 1,
		},
		{
			ID: 3, Name: "Kodknäckaren",
			Desc:       "Fler signaler och riktiga svenska ord.",
			NewLetters: []string{"A", "N", "S", "O", "L"},
			Letters:    []string{"E", "T", "I", "M", "A", "N", "S", "O", "L"},
			Words:      []string{"MAT", "MAN", "SOL", "NOS", "SAN", "MOA", "MOT", "TON", "STEN", "NATT", "MATEN"},
			Listen:     "level3", Keyer: "level3", Requires: 2,
		},
		{
			ID: 4, Name: "Mästeragenten",
			Desc:       "Bonusuppdrag för riktiga proffs – lite snabbare tempo.",
			NewLetters: []string{"R", "K", "D", "U"},
			Letters:    []string{"E", "T", "I", "M", "A", "N", "S", "O", "L", "R", "K", "D", "U"},
			Words:      []string{"DU", "KOD", "KUL", "MORSE", "NORD", "RAKET", "RADIO", "DRAKEN"},
			Listen:     "level4", Keyer: "level4", Requires: 3,
		},
	}
}
