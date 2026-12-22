package morse

// Rank är agentens grad, beräknad av hur många nivåer som är klara (båda
// lägena med minst en stjärna).
type Rank struct {
	Key               string `json:"key"`
	Name              string `json:"name"`
	MinCompletedLevel int    `json:"minCompletedLevel"`
}

var Ranks = []Rank{
	{"recruit", "Rekryt", 0},
	{"scout", "Spanare", 1},
	{"codebreaker", "Kodknäckare", 2},
	{"master_telegraphist", "Mästertelegrafist", 3},
}

// RankFor väljer den högsta graden som uppnåtts.
func RankFor(completedLevels int) Rank {
	best := Ranks[0]
	for _, r := range Ranks {
		if completedLevels >= r.MinCompletedLevel && r.MinCompletedLevel >= best.MinCompletedLevel {
			best = r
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
	{"level4", "Mästeragent", "Klara bonusnivå 4."},
	{"level5", "Signalspanare", "Klara nivå 5 – Signalspanaren."},
	{"level6", "Alfabetsmästare", "Klara nivå 6 – Hela alfabetet."},
	{"level7", "Meningsmästare", "Klara nivå 7 – Korta meningar."},
	{"master_agent", "Telegraflegend", "Klara alla nivåer i båda lägena."},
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
	Level, Count int
	Badge        string
}

var Milestones = []Milestone{
	{4, 5, "lvl4_m5"},
	{5, 5, "lvl5_m5"},
	{6, 5, "lvl6_m5"},
	{6, 10, "lvl6_m10"},
	{7, 10, "lvl7_m10"},
	{7, 50, "lvl7_m50"},
}
