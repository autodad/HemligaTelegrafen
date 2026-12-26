package morse

// PublicConfig är hela den delade konfigurationen som backend genererar och
// frontend hämtar via GET /api/config. Allt spelbehov (alfabet, träd,
// timing, nivåer, märken) definieras här – ingen dubbel sanning i JS.
type PublicConfig struct {
	Alphabet struct {
		Letters      []Letter `json:"letters"`
		ExtraEnabled bool     `json:"extraEnabled"`
	} `json:"alphabet"`
	Tree   *TreeNode         `json:"tree"`
	Timing TimingSet         `json:"timing"`
	Levels []Level           `json:"levels"`
	Badges []Badge           `json:"badges"`
	Limits Limits            `json:"limits"`
	Chat   map[string]string `json:"chat"`
	Radio  RadioSigns        `json:"radio"`
	// Ciphers är chiffren i den hemliga radion.
	Ciphers []Cipher    `json:"ciphers"`
	Guest   *GuestRules `json:"guest,omitempty"`

	ranks []rankTrack // på spelets språk
	first string      // graden innan något uppdrag är klarat
}

// GuestRules är det som gästläget behöver för att räkna grad och märken i
// webbläsaren (guest.js). Reglerna är desamma som servern använder.
type GuestRules struct {
	Beginner    string            `json:"beginner"`
	Ranks       []rankTrack       `json:"ranks"`
	Milestones  []Milestone       `json:"milestones"`
	Professions map[string]string `json:"professions"` // avatargrupp -> yrke
}

// ForGuest ger konfigurationen för gästläget. En gäst kan inte sända telegram,
// så märket för det första telegrammet gäller det första skicka-uppdraget.
func (c *PublicConfig) ForGuest(professions map[string]string, firstContact string) *PublicConfig {
	guest := *c
	guest.Guest = &GuestRules{Beginner: c.first, Ranks: c.ranks, Milestones: Milestones, Professions: professions}
	guest.Badges = append([]Badge(nil), c.Badges...)
	for i := range guest.Badges {
		if guest.Badges[i].Key == "first_contact" {
			guest.Badges[i].Desc = firstContact
		}
	}
	return &guest
}

// SignSet är en teckenuppsättning med sitt träd. JSON-formen är densamma som
// i PublicConfig, så frontend kan använda den i stället för hela konfigen.
type SignSet struct {
	Alphabet struct {
		Letters []Letter `json:"letters"`
	} `json:"alphabet"`
	Tree *TreeNode `json:"tree"`
}

// RadioSigns är tecknen i radion och telegrammen, oavsett HT_EXTRA_LETTERS.
// Letters är A–Ö; Full har även siffrorna, som visas först när man ber om dem.
type RadioSigns struct {
	Letters SignSet `json:"letters"`
	Full    SignSet `json:"full"`
}

func newSignSet(letters []Letter) SignSet {
	set := SignSet{Tree: BuildTree(letters)}
	set.Alphabet.Letters = letters
	return set
}

type TimingSet struct {
	Profiles map[string]Profile      `json:"profiles"`
	Keyer    map[string]KeyerProfile `json:"keyer"`
}

type Limits struct {
	MaxMessageLength int `json:"maxMessageLength"`
	MaxSecretLength  int `json:"maxSecretLength"` // kodad text är jobbigare att nyckla
}

// Translate ger en kopia där namn och beskrivningar har översatts med tr.
func (c *PublicConfig) Translate(tr func(string) string) *PublicConfig {
	out := *c
	out.Levels = append([]Level(nil), c.Levels...)
	for i := range out.Levels {
		l := &out.Levels[i]
		l.Name, l.Desc = tr(l.Name), tr(l.Desc)
	}
	out.Badges = append([]Badge(nil), c.Badges...)
	for i := range out.Badges {
		b := &out.Badges[i]
		b.Name, b.Desc = tr(b.Name), tr(b.Desc)
	}
	out.Ciphers = append([]Cipher(nil), c.Ciphers...)
	for i := range out.Ciphers {
		x := &out.Ciphers[i]
		x.Name, x.Desc = tr(x.Name), tr(x.Desc)
	}
	out.first = tr(c.first)
	out.ranks = append([]rankTrack(nil), c.ranks...)
	for i := range out.ranks {
		steps := append([]rankStep(nil), c.ranks[i].Steps...)
		for j := range steps {
			steps[j].Name = tr(steps[j].Name)
		}
		out.ranks[i].Steps = steps
	}
	return &out
}

// Public bygger konfigurationen på svenska.
func Public(shown []string) *PublicConfig { return PublicFor(Swedish, shown) }

// PublicFor bygger hela konfigurationen för ett språk med bokstäverna extra
// utöver A–Z. shown är de av dem som ska finnas även i det vanliga trädet.
func PublicFor(extra []Letter, shown []string) *PublicConfig {
	letters := AlphabetFor(extra, shown)
	cfg := &PublicConfig{
		Tree: BuildTree(letters),
		Timing: TimingSet{
			Profiles: map[string]Profile{
				// Träningsnivåer: låg karakterhastighet, långa Farnsworth-pauser.
				"level1": Farnsworth(6, 3),
				"level2": Farnsworth(8, 4),
				"level3": Farnsworth(10, 6),
				"level4": Farnsworth(12, 8),
				// Många nya, långa koder: nivå 4:s teckentempo men längre pauser.
				"level5": Farnsworth(12, 7),
				"level6": Farnsworth(12, 7),
				// Meningar: ännu längre pauser (ordpaus ~2,5 s).
				"level7": Farnsworth(12, 6),
				// Siffrorna har fem tecken var: samma lugna tempo som nivå 5 och 6.
				"level8": Farnsworth(12, 7),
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
				"level5": {MinPressMs: 30, DotMaxMs: 260, PauseMs: 1300},
				"level6": {MinPressMs: 30, DotMaxMs: 260, PauseMs: 1300},
				"level7": {MinPressMs: 30, DotMaxMs: 260, PauseMs: 1200},
				"level8": {MinPressMs: 30, DotMaxMs: 260, PauseMs: 1300},
				"chat":   {MinPressMs: 30, DotMaxMs: 260, PauseMs: 1400},
			},
		},
		Levels:  LevelsFor(extra),
		Badges:  Badges,
		Limits:  Limits{MaxMessageLength: 120, MaxSecretLength: 40},
		Ciphers: ciphersFor(extra),
		ranks:   rankTracks,
		first:   beginnerRank,
		Chat: map[string]string{
			"slow":   "chatSlow",
			"medium": "chatMedium",
			"fast":   "chatFast",
		},
	}
	cfg.Radio = RadioSigns{
		Letters: newSignSet(AlphabetFor(extra, chars(extra))),
		Full:    newSignSet(FullAlphabet(extra)),
	}
	cfg.Alphabet.Letters = letters
	cfg.Alphabet.ExtraEnabled = len(letters) > len(baseAlphabet)
	return cfg
}
