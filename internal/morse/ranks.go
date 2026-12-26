package morse

import "strings"

// Rank är agentens grad. Stars är antalet stjärnor på var sida om namnet:
// en för Nybörjare, två för Aspirant och tre för den svåraste graden.
type Rank struct {
	Key   string `json:"key"`
	Name  string `json:"name"`
	Stars int    `json:"stars"`
}

// StarText är stjärnorna på ena sidan om namnet, t.ex. "★★".
func (r Rank) StarText() string { return strings.Repeat("★", r.Stars) }

// rankStep är en grad som nås efter ett antal klarade uppdrag (Skicka och
// Lyssna var för sig) i sin svårighetsgrad.
type rankStep struct {
	Missions int    `json:"missions"`
	Key      string `json:"key"`
	Name     string `json:"name"`
}

// rankTrack är graderna i en svårighetsgrad.
type rankTrack struct {
	Difficulty string     `json:"difficulty"`
	Steps      []rankStep `json:"steps"`
}

// rankTracks har de svårare spåren sist. Högsta graden kräver nivå 1–7 (14
// uppdrag); nivå 8 kom till senare och ska inte ta graden från någon. I det svåraste byts %s mot
// avatarens yrke: agent, detektiv, spökjägare eller spion. %S är yrket med stor
// bokstav, för språk som skriver det så.
var rankTracks = []rankTrack{
	{"nyborjare", []rankStep{
		{1, "recruit", "Rekryt"},
		{4, "scout", "Spanare"},
		{8, "codebreaker", "Kodknäckare"},
		{14, "telegraphist", "Telegrafist"},
	}},
	{"aspirant", []rankStep{
		{1, "signalist", "Signalist"},
		{4, "courier", "Kurir"},
		{8, "code_master", "Kodmästare"},
		{14, "master_telegraphist", "Mästertelegrafist"},
	}},
	{"agent", []rankStep{
		{1, "field_agent", "Fält%s"},
		{4, "special_agent", "Special%s"},
		{8, "elite_agent", "Elit%s"},
		{14, "secret_agent", "Hemlig %s"},
	}},
}

const beginnerRank = "Nybörjare"

// RankFor ger graden ur antalet klarade uppdrag per svårighetsgrad. Det
// svåraste spåret man klarat något i avgör, så att graden aldrig sjunker
// när man byter tillbaka till en lättare svårighetsgrad.
func (c *PublicConfig) RankFor(cleared map[string]int, profession string) Rank {
	best := Rank{Key: "beginner", Name: c.first}
	for i, track := range c.ranks {
		for _, step := range track.Steps {
			if cleared[track.Difficulty] >= step.Missions {
				best = Rank{
					Key:   step.Key,
					Name:  strings.NewReplacer("%s", strings.ToLower(profession), "%S", profession).Replace(step.Name),
					Stars: i + 1,
				}
			}
		}
	}
	return best
}

// Badge är ett märke som barnet kan tjäna in.
type Badge struct {
	Key  string `json:"key"`
	Name string `json:"name"`
	Desc string `json:"desc"`
}

var Badges = []Badge{
	{"first_contact", "Första kontakten", "Skicka ditt första hemliga telegram."},
	{"listener", "Hemlig lyssnare", "Klara ett lyssna-uppdrag."},
	{"star_shooter", "Stjärnskott", "Få tre stjärnor på ett uppdrag."},
	{"level1", "Signalstyrka", "Klara nivå 1 – Signalen."},
	{"level2", "Dubbelmorse", "Klara nivå 2 – Fyra tecken."},
	{"level3", "Ordknäckare", "Klara nivå 3 – Kodknäckaren."},
	{"level4", "Mästeragent", "Klara nivå 4 – Mästeragenten."},
	{"level5", "Signalspanare", "Klara nivå 5 – Signalspanaren."},
	{"level6", "Alfabetsmästare", "Klara nivå 6 – Hela alfabetet."},
	{"level7", "Meningsmästare", "Klara nivå 7 – Korta meningar."},
	{"level8", "Siffermästare", "Klara nivå 8 – Siffror och ÅÄÖ."},
	{"master_agent", "Telegraflegend", "Klara alla nivåer i båda lägena."},
	// Medaljerna: "medal_" + svårighetsgraden.
	{"medal_nyborjare", "Nybörjarmedaljen", "Klara alla uppdrag som nybörjare."},
	{"medal_aspirant", "Aspirantmedaljen", "Klara alla uppdrag som aspirant."},
	{"medal_agent", "Proffsmedaljen", "Klara alla uppdrag i den svåraste svårighetsgraden."},
	// Märken för att klara samma nivå många gånger (se Milestones).
	{"lvl4_m5", "Mästeragenten ×5", "Klara nivå 4 fem gånger."},
	{"lvl5_m5", "Signalspanaren ×5", "Klara nivå 5 fem gånger."},
	{"lvl6_m5", "Hela alfabetet ×5", "Klara nivå 6 fem gånger."},
	{"lvl6_m10", "Hela alfabetet ×10", "Klara nivå 6 tio gånger."},
	{"lvl7_m10", "Korta meningar ×10", "Klara nivå 7 tio gånger."},
	{"lvl7_m50", "Korta meningar ×50", "Klara nivå 7 femtio gånger."},
}

// Milestone ger ett märke när en nivå klarats Count gånger. Skicka och
// Lyssna räknas tillsammans, men varje svårighetsgrad för sig.
type Milestone struct {
	Level int    `json:"level"`
	Count int    `json:"count"`
	Badge string `json:"badge"`
}

var Milestones = []Milestone{
	{4, 5, "lvl4_m5"},
	{5, 5, "lvl5_m5"},
	{6, 5, "lvl6_m5"},
	{6, 10, "lvl6_m10"},
	{7, 10, "lvl7_m10"},
	{7, 50, "lvl7_m50"},
}
