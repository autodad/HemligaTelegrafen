package morse

// PublicConfig är hela den delade konfigurationen som backend genererar och
// frontend hämtar via GET /api/config. Allt spelbehov (alfabet, träd,
// timing, nivåer, märken) definieras här – ingen dubbel sanning i JS.
type PublicConfig struct {
	Alphabet struct {
		Letters      []Letter `json:"letters"`
		ExtraEnabled bool     `json:"extraEnabled"`
	} `json:"alphabet"`
	Tree    *TreeNode               `json:"tree"`
	Timing  TimingSet               `json:"timing"`
	Levels  []Level                 `json:"levels"`
	Mission MissionConfig           `json:"mission"`
	Ranks   []Rank                  `json:"ranks"`
	Badges  []Badge                 `json:"badges"`
	Limits  Limits                  `json:"limits"`
	Chat    map[string]string       `json:"chat"`
}

type TimingSet struct {
	Profiles map[string]Profile      `json:"profiles"`
	Keyer    map[string]KeyerProfile `json:"keyer"`
}

type MissionConfig struct {
	Prompts int `json:"prompts"`
}

type Limits struct {
	MaxMessageLength int `json:"maxMessageLength"`
}

// Public bygger hela konfigurationen. extra styr om Å/Ä/Ö ska finnas med.
func Public(extra []string) *PublicConfig {
	letters := Alphabet(extra)
	cfg := &PublicConfig{
		Tree: BuildTree(letters),
		Timing: TimingSet{
			Profiles: map[string]Profile{
				// Träningsnivåer: låg karakterhastighet, långa Farnsworth-pauser.
				"level1": Farnsworth(6, 3),
				"level2": Farnsworth(8, 4),
				"level3": Farnsworth(10, 6),
				"level4": Farnsworth(12, 8),
				// Chatten: barnet väljer tempo själv.
				"chatSlow":   Farnsworth(8, 5),
				"chatMedium": Farnsworth(12, 8),
				"chatFast":   Farnsworth(16, 12),
				// Uppspelning av en enskild bokstav (klick i kodboken).
				"pattern": Farnsworth(10, 10),
			},
			Keyer: map[string]KeyerProfile{
				// Auto-låsning efter 1,0–1,5 s tystnad – barnet slipper en
				// "skicka"-knapp och får generösa men korta pauser.
				"level1": {MinPressMs: 30, DotMaxMs: 300, PauseMs: 1500},
				"level2": {MinPressMs: 30, DotMaxMs: 300, PauseMs: 1400},
				"level3": {MinPressMs: 30, DotMaxMs: 260, PauseMs: 1300},
				"level4": {MinPressMs: 30, DotMaxMs: 260, PauseMs: 1200},
				"chat":   {MinPressMs: 30, DotMaxMs: 260, PauseMs: 1400},
			},
		},
		Levels:  Levels(),
		Mission: MissionConfig{Prompts: 5},
		Ranks:   Ranks,
		Badges:  Badges,
		Limits:  Limits{MaxMessageLength: 120},
		Chat: map[string]string{
			"slow":   "chatSlow",
			"medium": "chatMedium",
			"fast":   "chatFast",
		},
	}
	cfg.Alphabet.Letters = letters
	cfg.Alphabet.ExtraEnabled = len(extra) > 0
	return cfg
}
