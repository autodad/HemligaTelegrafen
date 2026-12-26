package web

// DataTexts är texterna som ligger i data i stället för i ett anrop till t:
// prylarnas namn, svårighetsgraderna och sidornas rubriker. Kontrollen av
// översättningarna (internal/langcheck) läser dem här.
func DataTexts() []string {
	var out []string
	for _, slots := range [][]gadgetSlot{gadgetSlots, extraSlots, wallSlots} {
		for _, sl := range slots {
			out = append(out, sl.Name)
		}
	}
	for _, group := range []string{"agent", "detektiv", "ghost", "spion"} {
		out = append(out, agentDifficultyNames[group])
	}
	out = append(out, difficultyName("nyborjare", ""), difficultyName("aspirant", ""))
	for _, p := range []string{"hemlig/", "telegram/", "knack/"} {
		out = append(out, guestSecretPages[guestRoot+p].title)
	}
	return out
}
