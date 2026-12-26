package web

// gadgetboard.go – utrustningstavlan på Hem: en hemlig agent-pegboard
// där barnets märken materialiseras som riktiga civilagent-gadgets.
// Tavlan (agent-board-empty.webp) ligger som bas; gadgets överlaysas med
// procentkoordinater. Bilderna klipps ur originalen av scripts/bilder.py. Tjänat märke = verklig pryl, olåst = mörk siluett
// så att barnet ser att det finns mer att samla.

// gadgetSlot är en fast plats på tavlan. Cls är positionen + storleken som
// statiska Tailwind-arbitrary-klasser (bokstavlig text i denna fil, som
// ligger i Tailwinds content-glob – annars purgas klasserna ur CSS:n).
// Koordinaterna = gadgetens trimmade rektangel i konstverket (procent).
type gadgetSlot struct {
	Key   string // bild: gadget-<key>.webp, som låst siluett gadget-<key>.png
	Name  string // svenskt namn (tooltip)
	Badge string // märke som låser upp gadjet
	Cls   string // siluettens plats, t.ex. "left-[9.6%] top-[21.96%] w-[9.19%]"
	Full  string // den målade prylens plats (skrivs ut av scripts/bilder.py)
}

// Extrasakerna (peg-<key>.webp) har ingen siluett, utan dyker upp först när
// märket är taget. De på tavlan hänger ovanpå prylarna som redan finns där.
var extraSlots = []gadgetSlot{
	{Key: "peruk2", Name: "Brun peruk", Badge: "lvl5_m5", Full: "left-[12.5%] top-[35.8%] w-[8.58%]"},
	{Key: "forkladnad", Name: "Förklädnad", Badge: "level7", Full: "left-[75.8%] top-[51.43%] w-[8.87%]"},
	{Key: "peruk1", Name: "Vit peruk", Badge: "level8", Full: "left-[19.26%] top-[55.34%] w-[6.69%]"},
}

// wallSlots sitter på väggen under tavlan, och medaljerna hänger i ramen på
// var sida om avataren (därför räknas deras plats från mitten).
var wallSlots = []gadgetSlot{
	{Key: "map", Name: "Hemlig karta", Badge: "level5",
		Full: "left-0.5 top-10 w-24 sm:left-20 sm:top-16 sm:w-28 lg:left-28 lg:w-32"},
	{Key: "efterlyst", Name: "Efterlyst mästertjuv", Badge: "level6",
		Full: "right-0.5 top-10 w-[4.25rem] sm:right-4 sm:top-16 sm:w-28 lg:right-10 lg:w-36"},
	{Key: "medal1", Name: "Nybörjarmedaljen", Badge: "medal_nyborjare",
		Full: "left-[calc(50%-6rem)] top-6 w-7 sm:left-[calc(50%-8rem)] sm:top-9 sm:w-10 lg:left-[calc(50%-9rem)] lg:w-12"},
	{Key: "medal2", Name: "Aspirantmedaljen", Badge: "medal_aspirant",
		Full: "left-[calc(50%+4.2rem)] top-6 w-7 sm:left-[calc(50%+5.5rem)] sm:top-9 sm:w-10 lg:w-12"},
	{Key: "medal3", Name: "Proffsmedaljen", Badge: "medal_agent",
		Full: "left-[calc(50%+6rem)] top-6 w-7 sm:left-[calc(50%+8.2rem)] sm:top-9 sm:w-10 lg:left-[calc(50%+9rem)] lg:w-12"},
}

var gadgetSlots = []gadgetSlot{
	{"lupp", "Förstoringsglas", "first_contact",
		"left-[9.6%] top-[21.96%] w-[9.19%]",
		"left-[9.41%] top-[21.83%] w-[8.71%]"},
	{"kikare", "Kikare", "listener",
		"left-[18.72%] top-[21.56%] w-[13.54%]",
		"left-[18.34%] top-[22.16%] w-[14.55%]"},
	{"ficklampa", "Ficklampa", "star_shooter",
		"left-[9.33%] top-[53.11%] w-[7.96%]",
		"left-[9.56%] top-[54.50%] w-[5.25%]"},
	{"handbojor", "Handbojor", "level1",
		"left-[16.22%] top-[52.45%] w-[9.12%]",
		"left-[15.74%] top-[51.06%] w-[5.92%]"},
	{"anteckningsbok", "Anteckningsbok", "level2",
		"left-[22.69%] top-[53.90%] w-[10.08%]",
		"left-[22.43%] top-[54.76%] w-[9.49%]"},
	{"morsenyckel", "Morsenyckel", "level3",
		"left-[69.53%] top-[24.60%] w-[8.26%]",
		"left-[68.97%] top-[23.68%] w-[7.81%]"},
	{"horlurar", "Hörlurar", "level4",
		"left-[77.72%] top-[21.63%] w-[12.95%]",
		"left-[77.38%] top-[22.16%] w-[13.88%]"},
	{"losskagg", "Lösskägg", "master_agent",
		"left-[69.87%] top-[51.98%] w-[10.38%]",
		"left-[69.49%] top-[51.06%] w-[11.01%]"},
	{"kompass", "Kompass", "lvl4_m5",
		"left-[81.88%] top-[55.49%] w-[10.01%]",
		"left-[81.40%] top-[57.41%] w-[9.67%]"},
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
	Badge  string
	Earned bool
}

// gadgetBoard bygger tavlans rader. Låsta gadgets visas som mörka
// silhuetter med låst-tooltip; tjänade som verkliga verktyg.
func (s *Server) gadgetBoard(earned map[string]bool) []gadgetView {
	badgeTip := s.badgeTips()
	out := make([]gadgetView, 0, len(gadgetSlots)+len(extraSlots))
	for _, sl := range gadgetSlots {
		g := gadgetView{
			Img:    "/static/img/gadget-" + sl.Key + ".png",
			Name:   s.t(sl.Name),
			Cls:    sl.Cls,
			Badge:  sl.Badge,
			Earned: earned[sl.Badge],
		}
		if g.Earned {
			// Målad ruta med egen skugga, skarp nog för förstoringsglaset.
			g.Img = "/static/img/gadget-" + sl.Key + ".webp"
			g.Cls = sl.Full
			g.Tip = s.t("Tjänat! {0}", badgeTip[sl.Badge])
		} else {
			g.Tip = s.t("Låst – {0}", badgeTip[sl.Badge])
		}
		out = append(out, g)
	}
	return append(out, s.earnedExtras(extraSlots, earned)...)
}

// earnedExtras ger de extrasaker som är upplåsta.
func (s *Server) earnedExtras(slots []gadgetSlot, earned map[string]bool) []gadgetView {
	badgeTip := s.badgeTips()
	var out []gadgetView
	for _, sl := range slots {
		if earned[sl.Badge] {
			out = append(out, gadgetView{
				Img: "/static/img/peg-" + sl.Key + ".webp", Name: s.t(sl.Name), Cls: sl.Full,
				Tip: s.t("Tjänat! {0}", badgeTip[sl.Badge]), Badge: sl.Badge, Earned: true,
			})
		}
	}
	return out
}

func (s *Server) badgeTips() map[string]string {
	tips := map[string]string{}
	for _, b := range s.morse.Badges {
		tips[b.Key] = b.Name + ": " + b.Desc
	}
	return tips
}
