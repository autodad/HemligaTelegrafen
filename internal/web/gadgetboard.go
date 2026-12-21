package web

// gadgetboard.go – utrustningstavlan på Hem: en hemlig agent-pegboard
// där barnets märken materialiseras som riktiga civilagent-gadgets.
// Tavlan (agent-board-empty.png) ligger som bas; gadgets överlaysas med
// procentkoordinater. Tjänat märke = verklig pryl, olåst = mörk siluett
// så att barnet ser att det finns mer att samla.

import (
	"fmt"
	"strconv"
)

// gadgetSlot är en fast plats på tavlan. Left/Top/Width är procent av
// brädans bredd (brädan är 16:9, höjden följer av aspect-ratio:n).
// Koordinaterna matchar konstverket – justera här, inte i mallen.
type gadgetSlot struct {
	Key   string // bild: /static/img/gadget-<key>.png
	Name  string // svenskt namn (tooltip)
	Badge string // märke som låser upp gadjet
	Left  float64
	Top   float64
	Width float64
}

var gadgetSlots = []gadgetSlot{
	// Koordinaterna = gadgetens trimmade rektangel i brädan (procent),
	// härledda ur konstverket så att överlagsten träffar pixelexakt.
	{"lupp", "Förstoringsglas", "first_contact", 9.6, 21.96, 9.19},
	{"kikare", "Kikare", "listener", 18.72, 21.56, 13.54},
	{"ficklampa", "Ficklampa", "star_shooter", 9.33, 53.11, 7.96},
	{"handbojor", "Handbojor", "level1", 16.22, 52.45, 9.12},
	{"anteckningsbok", "Anteckningsbok", "level2", 22.69, 53.9, 10.08},
	{"morsenyckel", "Morsenyckel", "level3", 69.53, 24.6, 8.26},
	{"horlurar", "Hörlurar", "level4", 77.72, 21.63, 12.95},
	{"losskagg", "Lösskägg", "master_agent", 69.87, 51.98, 10.38},
	// Kompassen låses upp av nivå 4-miljömärkena (×10 och uppåt) och
	// visar hur långt barnet kommit i bonus-spåret.
	{"kompass", "Kompass", "lvl4_m10", 81.88, 55.49, 10.01},
}

// gadgetView är en rad för template:n.
type gadgetView struct {
	Img    string
	Name   string
	Tip    string
	Left   string
	Top    string
	Width  string
	Earned bool
}

// pct formaterar en procentandel som template-vänlig sträng ("9.5%").
func pct(v float64) string {
	return strconv.FormatFloat(v, 'f', 1, 64) + "%"
}

// gadgetBoard bygger tavlans rader. Låsta gadgets visas som mörka
// silhuetter med låst-tooltip; tjänade som verkliga verktyg.
func (s *Server) gadgetBoard(earned map[string]bool, lvl4Count int) []gadgetView {
	badgeTip := map[string]string{}
	for _, b := range s.morse.Badges {
		badgeTip[b.Key] = b.Name + ": " + b.Desc
	}
	out := make([]gadgetView, 0, len(gadgetSlots))
	for _, sl := range gadgetSlots {
		g := gadgetView{
			Img:    "/static/img/gadget-" + sl.Key + ".png",
			Name:   sl.Name,
			Left:   pct(sl.Left),
			Top:    pct(sl.Top),
			Width:  pct(sl.Width),
			Earned: earned[sl.Badge],
		}
		if sl.Badge == "lvl4_m10" {
			// Kompassen: nedräkningen av bonusnivå-körningar.
			g.Earned = earned["lvl4_m10"]
			g.Tip = fmt.Sprintf("Nivå 4 klarad %d gång(er) – samla märkena vid 10, 20, 30, 40 och 50!", lvl4Count)
		} else if g.Earned {
			g.Tip = "Tjänat! " + badgeTip[sl.Badge]
		} else {
			g.Tip = "Låst – " + badgeTip[sl.Badge]
		}
		out = append(out, g)
	}
	return out
}
