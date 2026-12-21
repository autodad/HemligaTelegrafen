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
	// Miljömärken för nivå 4 (Mästeragenten) – bonusnivån som är värd att
	// tas om flera gånger. Räknas per svårighetsgrad (båda lägena tillsammans).
	{"lvl4_m10", "Mästeragent ×10", "Gör bonusnivå 4 tio gånger."},
	{"lvl4_m20", "Mästeragent ×20", "Gör bonusnivå 4 tjugo gånger."},
	{"lvl4_m30", "Mästeragent ×30", "Gör bonusnivå 4 trettio gånger."},
	{"lvl4_m40", "Mästeragent ×40", "Gör bonusnivå 4 fyrtio gånger."},
	{"lvl4_m50", "Mästeragent ×50", "Gör bonusnivå 4 femtio gånger."},
}
