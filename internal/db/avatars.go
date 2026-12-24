package db

// ValidAvatars är de avatarer en agent kan välja (nyckel till bilden
// web/static/img/avatar/<nyckel>.png). Listan styr både valideringen
// och val-griden på Hem.
var ValidAvatars = []string{
	"dino_agent", "dino_detektiv", "dino_ghost", "dino_spion",
	"flicka_agent", "flicka_detektiv", "flicka_ghost", "flicka_spion",
	"pojke_agent", "pojke_detektiv", "pojke_ghost", "pojke_spion",
	"redpanda_agent", "redpanda_detektiv", "redpanda_ghost", "redpanda_spion",
	"grynet_agent", "grynet_detektiv", "grynet_ghost", "grynet_spion", // Neva Masquerade-katten Grynet
}

var avatarSet = func() map[string]bool {
	m := make(map[string]bool, len(ValidAvatars))
	for _, a := range ValidAvatars {
		m[a] = true
	}
	return m
}()

// ValidAvatar rapporterar om avatar-nyckeln finns i den godkända listan.
func ValidAvatar(id string) bool {
	return avatarSet[id]
}
