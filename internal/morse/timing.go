package morse

import "math"

// Profile är uppspelningstimingen för ett tempo, räknad enligt
// Farnsworth-metoden: tecknen spelas i karakterhastighet men pauserna
// (särskilt mellan ord) är förlängda så att det ska vara lätt att avkoda.
type Profile struct {
	CharWPM      float64 `json:"charWPM"`
	EffWPM       float64 `json:"effWPM"`
	UnitMs       int     `json:"unitMs"`       // prickenheter (1 prick = 1 enhet)
	ElementGapMs int     `json:"elementGapMs"` // paus mellan prick/streck
	LetterGapMs  int     `json:"letterGapMs"`  // paus mellan bokstäver
	WordGapMs    int     `json:"wordGapMs"`    // paus mellan ord
}

// Farnsworth räknar ut timingen. Formeln är standard för Farnsworth:
//
//	unit      = 1200 / charWPM
//	extra     = 60000/effWPM - 60000/charWPM   (fördelning 3:7 enligt ARRL)
//	letterGap = 3*unit + 3/19 * extra
//	wordGap   = 7*unit + 7/19 * extra
func Farnsworth(charWPM, effWPM float64) Profile {
	if charWPM <= 0 {
		charWPM = 10
	}
	if effWPM <= 0 || effWPM > charWPM {
		effWPM = charWPM
	}
	unit := 1200.0 / charWPM
	extra := 60000.0/effWPM - 60000.0/charWPM
	return Profile{
		CharWPM:      charWPM,
		EffWPM:       effWPM,
		UnitMs:       iround(unit),
		ElementGapMs: iround(unit),
		LetterGapMs:  iround(3*unit + extra*3.0/19.0),
		WordGapMs:    iround(7*unit + extra*7.0/19.0),
	}
}

func iround(v float64) int { return int(math.Round(v)) }

// KeyerProfile är toleranserna för telegrafknappen, anpassade per nivå så
// att yngre barn får generösare timing.
type KeyerProfile struct {
	MinPressMs int `json:"minPressMs"` // kortare tryck ignoreras (av misstag)
	DotMaxMs   int `json:"dotMaxMs"`   // <= detta = prick, längre = streck
	PauseMs    int `json:"pauseMs"`    // tystnad innan bufferten låses till bokstav
}
