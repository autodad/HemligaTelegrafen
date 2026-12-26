package morse

import (
	"strings"
	"testing"
)

func TestAlphabetCodes(t *testing.T) {
	letters := Alphabet([]string{"Å", "Ä", "Ö"})
	if len(letters) != 29 {
		t.Fatalf("förväntade 29 bokstäver, fick %d", len(letters))
	}
	want := map[string]string{
		"A": ".-", "E": ".", "T": "-", "Z": "--..", "O": "---",
		"Å": ".--.-", "Ä": ".-.-", "Ö": "---.", "I": "..", "M": "--",
		"S": "...", "N": "-.", "L": ".-..", "R": ".-.", "K": "-.-",
		"D": "-..", "U": "..-",
	}
	byChar := CharMap(letters)
	for ch, code := range want {
		if byChar[ch] != code {
			t.Errorf("%s: fick %q, vill ha %q", ch, byChar[ch], code)
		}
	}
}

func TestAlphabetDefaultIsAZOnly(t *testing.T) {
	if got := Alphabet(nil); len(got) != 26 {
		t.Fatalf("default ska vara 26 bokstäver, fick %d", len(got))
	}
}

func TestTreeMatchesCodes(t *testing.T) {
	letters := Alphabet([]string{"Å", "Ä", "Ö"})
	tree := BuildTree(letters)
	for _, l := range letters {
		node := tree
		for _, sym := range l.Code {
			if sym == '.' {
				node = node.Left
			} else {
				node = node.Right
			}
			if node == nil {
				t.Fatalf("vägen till %s (%s) saknar nod", l.Char, l.Code)
			}
		}
		if node.Char != l.Char || node.Code != l.Code {
			t.Fatalf("noden på vägen %s innehåller %q/%q, vill ha %q/%q",
				l.Code, node.Char, node.Code, l.Char, l.Code)
		}
	}
	// Koder måste vara unika (prefixfritt träd).
	seen := map[string]bool{}
	for _, l := range letters {
		if seen[l.Code] {
			t.Fatalf("dubblerad kod: %s", l.Code)
		}
		seen[l.Code] = true
	}
}

// TestDigitsOnlyInLevel8: siffrorna får bara synas i nivå 8:s eget träd.
func TestDigitsOnlyInLevel8(t *testing.T) {
	var hasDigit func(n *TreeNode) bool
	hasDigit = func(n *TreeNode) bool {
		return n != nil && (strings.ContainsAny(n.Char, "0123456789") || hasDigit(n.Left) || hasDigit(n.Right))
	}
	cfg := Public([]string{"Å", "Ä", "Ö"})
	if hasDigit(cfg.Tree) || len(cfg.Alphabet.Letters) != 29 {
		t.Error("det vanliga trädet och alfabetet ska sakna siffror")
	}
	if r := Public(nil).Radio; hasDigit(r.Letters.Tree) || len(r.Letters.Alphabet.Letters) != 29 ||
		!hasDigit(r.Full.Tree) || len(r.Full.Alphabet.Letters) != 39 {
		t.Error("radion ska ha A–Ö, och siffrorna bara i den fulla uppsättningen")
	}
	for _, l := range cfg.Levels {
		if l.ID < 8 && (l.Tree != nil || l.Alphabet != nil || strings.ContainsAny(strings.Join(l.Letters, ""), "0123456789ÅÄÖ")) {
			t.Errorf("nivå %d ska bara använda A–Z", l.ID)
		}
		if l.ID == 8 && (!hasDigit(l.Tree) || len(l.Alphabet) != 39 || len(CodeMap(l.Alphabet)) != 39) {
			t.Errorf("nivå 8 ska ha ett eget träd med 39 unika koder: %d", len(l.Alphabet))
		}
	}
}

func TestFarnsworthKnownValues(t *testing.T) {
	// Referensvärden för 18/13 WPM: dot ~67 ms, bokstavspaus ~402 ms, ordpaus ~939 ms.
	p := Farnsworth(18, 13)
	if p.UnitMs != 67 {
		t.Errorf("UnitMs = %d, vill ha 67", p.UnitMs)
	}
	if p.LetterGapMs != 402 {
		t.Errorf("LetterGapMs = %d, vill ha 402", p.LetterGapMs)
	}
	if p.WordGapMs != 939 {
		t.Errorf("WordGapMs = %d, vill ha 939", p.WordGapMs)
	}
	// Samma hastighet: ingen Farnsworth-förlängning.
	q := Farnsworth(10, 10)
	if q.LetterGapMs != 360 || q.WordGapMs != 840 {
		t.Errorf("10/10: letter=%d word=%d, vill ha 360/840", q.LetterGapMs, q.WordGapMs)
	}
}

func TestFarnsworthSlowestLevel(t *testing.T) {
	p := Farnsworth(6, 3) // nivå 1
	if p.UnitMs != 200 {
		t.Errorf("UnitMs = %d, vill ha 200", p.UnitMs)
	}
	if p.LetterGapMs < 2000 {
		t.Errorf("nivå 1 ska ha långa bokstavspauser, fick %d", p.LetterGapMs)
	}
}

func TestEncodeText(t *testing.T) {
	m := CharMap(Alphabet(nil))
	got, err := EncodeText("MAT", m)
	if err != nil {
		t.Fatal(err)
	}
	if got != "-- .- -" {
		t.Errorf("MAT = %q, vill ha %q", got, "-- .- -")
	}
	got, err = EncodeText("SAN  MAT", m)
	if err != nil {
		t.Fatal(err)
	}
	if got != "... .- -. / -- .- -" {
		t.Errorf("SAN MAT = %q", got)
	}
	if _, err := EncodeText("MAT1", m); err == nil {
		t.Error("siffror ska inte kunna kodas utan att finnas i alfabetet")
	}
}

func TestNormalizeText(t *testing.T) {
	if got := NormalizeText("  hej   på  dig "); got != "HEJ PÅ DIG" {
		t.Errorf("NormalizeText = %q", got)
	}
}

func TestStarsFor(t *testing.T) {
	for _, c := range []struct{ firstTry, total, want int }{
		{5, 5, 3}, {4, 5, 2}, {3, 5, 1}, {2, 5, 0}, {0, 5, 0},
		{3, 3, 3}, {2, 3, 2}, {1, 3, 1}, {0, 3, 0},
	} {
		if got := StarsFor(c.firstTry, c.total); got != c.want {
			t.Errorf("StarsFor(%d, %d) = %d, vill ha %d", c.firstTry, c.total, got, c.want)
		}
	}
}

func TestLevelsChain(t *testing.T) {
	byID := map[int]bool{}
	for _, l := range Levels() {
		byID[l.ID] = true
	}
	for _, l := range Levels() {
		if l.Requires != 0 && !byID[l.Requires] {
			t.Errorf("nivå %d kräver okänd nivå %d", l.ID, l.Requires)
		}
	}
}

func TestRankFor(t *testing.T) {
	cases := []struct {
		beginner, aspirant, agent int
		profession, name          string
		stars                     int
	}{
		{0, 0, 0, "Agent", "Nybörjare", 0},
		{1, 0, 0, "Agent", "Rekryt", 1},
		{3, 0, 0, "Agent", "Rekryt", 1},
		{4, 0, 0, "Agent", "Spanare", 1},
		{8, 0, 0, "Agent", "Kodknäckare", 1},
		{14, 0, 0, "Agent", "Telegrafist", 1},
		{14, 1, 0, "Agent", "Signalist", 2},
		{0, 14, 0, "Agent", "Mästertelegrafist", 2},
		{14, 14, 1, "Spökjägare", "Fältspökjägare", 3},
		{0, 0, 14, "Agent", "Hemlig agent", 3},
		{0, 0, 14, "Detektiv", "Hemlig detektiv", 3},
		{0, 0, 14, "Spökjägare", "Hemlig spökjägare", 3},
		{0, 0, 14, "Spion", "Hemlig spion", 3},
	}
	for _, c := range cases {
		got := Public(nil).RankFor(map[string]int{"nyborjare": c.beginner, "aspirant": c.aspirant, "agent": c.agent}, c.profession)
		if got.Name != c.name || got.Stars != c.stars {
			t.Errorf("%d/%d/%d %s: %q med %d stjärnor, vill ha %q med %d",
				c.beginner, c.aspirant, c.agent, c.profession, got.Name, got.Stars, c.name, c.stars)
		}
	}
	// Högsta graden kräver nivå 1–7 (Skicka + Lyssna), men inte nivå 8.
	for _, track := range rankTracks {
		if last := track.Steps[len(track.Steps)-1].Missions; last != 2*7 {
			t.Errorf("%s: högsta graden kräver %d uppdrag, vill ha 14", track.Difficulty, last)
		}
	}
}

func TestPublicConfigConsistent(t *testing.T) {
	cfg := Public([]string{"Ö"})
	if len(cfg.Alphabet.Letters) != 27 {
		t.Fatalf("alfabetets storlek: %d", len(cfg.Alphabet.Letters))
	}
	if cfg.Tree == nil || cfg.Tree.Left == nil || cfg.Tree.Right == nil {
		t.Fatal("trädet saknar rotgrenar")
	}
	for _, l := range cfg.Levels {
		if l.Prompts < 1 {
			t.Errorf("nivå %d saknar antal uppgifter", l.ID)
		}
		if _, ok := cfg.Timing.Profiles[l.Listen]; !ok {
			t.Errorf("nivå %d: okänd uppspelningsprofil %q", l.ID, l.Listen)
		}
		if _, ok := cfg.Timing.Keyer[l.Keyer]; !ok {
			t.Errorf("nivå %d: okänd nyckelprofil %q", l.ID, l.Keyer)
		}
	}
	if cfg.Timing.Profiles["level1"].UnitMs != 200 {
		t.Error("nivå 1: 6 WPM = 200 ms per enhet")
	}
}
