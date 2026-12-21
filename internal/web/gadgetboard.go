package web

import (
	"fmt"
)

// gadgetboard.go – utrustningstavlan på Hem: en hemlig agent-pegboard
// där barnets märken materialiseras som riktiga civilagent-gadgets.
// Tavlan (agent-board-empty.png) ligger som bas; gadgets överlaysas med
// procentkoordinater. Tjänat märke = verklig pryl, olåst = mörk siluett
// så att barnet ser att det finns mer att samla.

// gadgetSlot är en fast plats på tavlan. Cls är positionen + storleken som
// statiska Tailwind-arbitrary-klasser (bokstavlig text i denna fil, som
// ligger i Tailwinds content-glob – annars purgas klasserna ur CSS:n).
// Koordinaterna = gadgetens trimmade rektangel i konstverket (procent).
type gadgetSlot struct {
	Key   string // bild: /static/img/gadget-<key>.png
	Name  string // svenskt namn (tooltip)
	Badge string // märke som låser upp gadjet
	Cls   string // t.ex. "left-[9.6%] top-[21.96%] w-[9.19%]"
}

var gadgetSlots = []gadgetSlot{
	{"lupp", "Förstoringsglas", "first_contact",
		"left-[9.6%] top-[21.96%] w-[9.19%]"},
	{"kikare", "Kikare", "listener",
		"left-[18.72%] top-[21.56%] w-[13.54%]"},
	{"ficklampa", "Ficklampa", "star_shooter",
		"left-[9.33%] top-[53.11%] w-[7.96%]"},
	{"handbojor", "Handbojor", "level1",
		"left-[16.22%] top-[52.45%] w-[9.12%]"},
	{"anteckningsbok", "Anteckningsbok", "level2",
		"left-[22.69%] top-[53.90%] w-[10.08%]"},
	{"morsenyckel", "Morsenyckel", "level3",
		"left-[69.53%] top-[24.60%] w-[8.26%]"},
	{"horlurar", "Hörlurar", "level4",
		"left-[77.72%] top-[21.63%] w-[12.95%]"},
	{"losskagg", "Lösskägg", "master_agent",
		"left-[69.87%] top-[51.98%] w-[10.38%]"},
	// Kompassen låses upp av nivå 4-miljömärkena (×10 och uppåt) och
	// visar hur långt barnet kommit i bonus-spåret.
	{"kompass", "Kompass", "lvl4_m10",
		"left-[81.88%] top-[55.49%] w-[10.01%]"},
}

// gadgetView är en rad för template:n. Positionen och storleken kommer som
// statiska Tailwind-arbitrary-klasser (left-[9.6%] etc.) – INTE inline-style,
// eftersom sidans CSP (style-src 'self') stryker inline-style-attribut.
// Klassnamnen finns bokstavligt i denna fil, som ligger i Tailwinds
// content-glob, så de purgas inte.
type gadgetView struct {
	Img    string
	Name   string
	Cls    string
	Tip    string
	Earned bool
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
			Cls:    sl.Cls,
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
