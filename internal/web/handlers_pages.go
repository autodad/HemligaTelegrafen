package web

import (
	"net/http"
	"strconv"
	"strings"

	"hemligatelegrafen/internal/db"
	"hemligatelegrafen/internal/morse"
)

// levelView är en nivås status för templates.
type levelView struct {
	ID          int
	Name        string
	Desc        string
	NewLetters  []string
	SendStars   int
	ListenStars int
	Locked      bool
}

func (s *Server) levelViews(userID int64, difficulty string) ([]levelView, error) {
	rows, err := db.GetProgress(s.db, userID, difficulty)
	if err != nil {
		return nil, err
	}
	levels := s.morse.Levels
	out := make([]levelView, 0, len(levels))
	prevDone := true
	for _, lvl := range levels {
		view := levelView{ID: lvl.ID, Name: lvl.Name, Desc: lvl.Desc,
			NewLetters: lvl.NewLetters}
		for _, r := range rows {
			if r.LevelID != lvl.ID {
				continue
			}
			if r.Mode == "send" {
				view.SendStars = r.BestStars
			} else {
				view.ListenStars = r.BestStars
			}
		}
		view.Locked = !prevDone
		prevDone = !view.Locked && view.SendStars >= 1 && view.ListenStars >= 1
		out = append(out, view)
	}
	return out, nil
}

// handleOfflinePage är fallback-sidan som tjänstearbetaren visar när
// en sida inte kan nås (offline-läget). Publik – ingen inloggning.
func (s *Server) handleOfflinePage(w http.ResponseWriter, r *http.Request) {
	s.render(w, http.StatusOK, "offline", Page{
		Title: "Offline",
		Data:  map[string]any{"Page": "offline"},
	})
}

// avatarGroup returnerar avatar-gruppen ur en avatar-nyckel:
// "dino_agent" -> "agent", "flicka_detektiv" -> "detektiv" osv.
// Tomt/okänt -> "agent" (defaultgruppen).
func avatarGroup(avatar string) string {
	if i := strings.LastIndex(avatar, "_"); i >= 0 && i+1 < len(avatar) {
		return avatar[i+1:]
	}
	return "agent"
}

// agentDifficultyNames: den svåraste svårighetsgraden ("agent"-nyckeln)
// heter olika beroende på vilken avatar-grupp agenten valt – så att
// spökjägare-avataren spelar som "Spökjägare" och spionen som "Spion".
var agentDifficultyNames = map[string]string{
	"agent":    "Agent",
	"detektiv": "Detektiv",
	"ghost":    "Spökjägare",
	"spion":    "Spion",
}

// difficultyName ger visningsnamnet för en svårighetsgrad.
func difficultyName(key, avatar string) string {
	if key == "agent" {
		if name := agentDifficultyNames[avatarGroup(avatar)]; name != "" {
			return name
		}
	}
	switch key {
	case "nyborjare":
		return "Nybörjare"
	case "aspirant":
		return "Aspirant"
	default:
		return "Agent"
	}
}

func (s *Server) difficultyName(key, avatar string) string { return s.t(difficultyName(key, avatar)) }

func (s *Server) handleHome(w http.ResponseWriter, r *http.Request, session *sess) {
	page, err := s.userData("Hem", "home", session)
	if err != nil {
		s.httpError(w, "internt fel", http.StatusInternalServerError)
		return
	}
	levels, err := s.levelViews(session.UserID, session.Difficulty)
	if err != nil {
		s.httpError(w, "internt fel", http.StatusInternalServerError)
		return
	}
	badges, err := db.GetBadges(s.db, session.UserID)
	if err != nil {
		s.httpError(w, "internt fel", http.StatusInternalServerError)
		return
	}
	earned := map[string]bool{}
	for _, b := range badges {
		earned[b] = true
	}
	s.homeData(&page, levels, earned)
	s.render(w, http.StatusOK, "home", page)
}

// homeData fyller i det som Hem visar.
func (s *Server) homeData(page *Page, levels []levelView, earned map[string]bool) {
	type badgeView struct {
		morse.Badge
		Earned bool
	}
	badgesView := make([]badgeView, 0, len(s.morse.Badges))
	for _, b := range s.morse.Badges {
		badgesView = append(badgesView, badgeView{Badge: b, Earned: earned[b.Key]})
	}
	page.Data["Gadgets"] = s.gadgetBoard(earned)
	page.Data["Wall"] = s.earnedExtras(wallSlots, earned)
	// Svårighetsgradernas namn: det svåraste spåret namnges efter
	// avatar-gruppen (Agent/Detektiv/Spökjägare/Spion).
	diffNames := map[string]string{
		"nyborjare": s.difficultyName("nyborjare", page.User.Avatar),
		"aspirant":  s.difficultyName("aspirant", page.User.Avatar),
		"agent":     s.difficultyName("agent", page.User.Avatar),
	}
	type diffOption struct{ Key, Name, Desc string }
	// Svårighetsgradernas namn: det svåraste spåret namnges efter
	// avatar-gruppen (Agent/Detektiv/Spökjägare/Spion).
	page.Data["Difficulties"] = []diffOption{
		{"nyborjare", diffNames["nyborjare"], s.t("Fusk-lappen är alltid framme, med ordet du ska nyckla eller lyssna på.")},
		{"aspirant", diffNames["aspirant"], s.t("Fusk-lappen öppnar och stänger du själv.")},
		{"agent", diffNames["agent"], s.t("Ingen fusk-lapp – för riktiga proffs.")},
	}
	page.Data["DiffNames"] = diffNames
	page.Data["Avatars"] = db.ValidAvatars
	// Stapeln: Skicka och Lyssna på varje nivå är varsitt uppdrag, klart med
	// minst en stjärna. Den fylls från vänster.
	done := 0
	for _, l := range levels {
		if l.SendStars >= 1 {
			done++
		}
		if l.ListenStars >= 1 {
			done++
		}
	}
	missions := make([]bool, 2*len(levels))
	for i := range missions {
		missions[i] = i < done
	}
	page.Data["Missions"] = missions
	page.Data["MissionsDone"] = done
	page.Data["Badges"] = badgesView
}

func (s *Server) handleTraining(w http.ResponseWriter, r *http.Request, session *sess) {
	page, err := s.userData("Träna", "training", session)
	if err != nil {
		s.httpError(w, "internt fel", http.StatusInternalServerError)
		return
	}
	levels, err := s.levelViews(session.UserID, session.Difficulty)
	if err != nil {
		s.httpError(w, "internt fel", http.StatusInternalServerError)
		return
	}
	s.trainingData(&page, levels)
	s.render(w, http.StatusOK, "training", page)
}

// trainingData fyller i det som träningssidan visar.
func (s *Server) trainingData(page *Page, levels []levelView) {
	page.Data["Levels"] = levels
	// Tecken som bara vissa nivåer använder ligger dolda i kodboken tills
	// en sådan nivå spelas (training.js).
	have := morse.CharMap(s.morse.Alphabet.Letters)
	var extra []morse.Letter
	for _, lvl := range s.morse.Levels {
		for _, l := range lvl.Alphabet {
			if _, ok := have[l.Char]; !ok {
				have[l.Char] = l.Code
				extra = append(extra, l)
			}
		}
	}
	page.Data["ExtraAlphabet"] = extra
}

func (s *Server) handleRadio(w http.ResponseWriter, r *http.Request, session *sess) {
	s.radioPage(w, "Radio", "radio", session)
}

// handleSecretRadio är radion bakom den halvhemliga lampan: telegram kodade med chiffer.
func (s *Server) handleSecretRadio(w http.ResponseWriter, r *http.Request, session *sess) {
	s.radioPage(w, "Hemlig radio", "secret", session)
}

func (s *Server) radioPage(w http.ResponseWriter, title, name string, session *sess) {
	page, err := s.userData(title, name, session)
	if err != nil {
		s.httpError(w, "internt fel", http.StatusInternalServerError)
		return
	}
	recipients, err := db.ListAgents(s.db, session.UserID)
	if err != nil {
		s.httpError(w, "internt fel", http.StatusInternalServerError)
		return
	}
	if len(recipients) == 0 {
		page.Data["NoAgents"] = true
	}
	// Mottagarens grad visas som stjärnor vid avataren.
	type recipientView struct {
		db.Agent
		Rank morse.Rank
	}
	views := make([]recipientView, 0, len(recipients))
	for _, a := range recipients {
		rank, err := s.rankOf(a.ID, a.Avatar)
		if err != nil {
			s.httpError(w, "internt fel", http.StatusInternalServerError)
			return
		}
		views = append(views, recipientView{Agent: a, Rank: rank})
	}
	page.Data["Recipients"] = views
	sent, err := db.ListSent(s.db, session.UserID)
	if err != nil {
		s.httpError(w, "internt fel", http.StatusInternalServerError)
		return
	}
	page.Data["Sent"] = sent
	// Radions kodbok har A–Ö; siffrorna ligger dolda tills man tar fram dem.
	page.Alphabet = s.morse.Radio.Letters.Alphabet.Letters
	page.Data["ExtraAlphabet"] = s.morse.Radio.Full.Alphabet.Letters[len(page.Alphabet):]
	page.Data["DigitsToggle"] = true
	s.render(w, http.StatusOK, name, page)
}

func (s *Server) handleInbox(w http.ResponseWriter, r *http.Request, session *sess) {
	page, err := s.userData("Inkorg", "inbox", session)
	if err != nil {
		s.httpError(w, "internt fel", http.StatusInternalServerError)
		return
	}
	messages, err := db.ListInbox(s.db, session.UserID)
	if err != nil {
		s.httpError(w, "internt fel", http.StatusInternalServerError)
		return
	}
	page.Data["Messages"] = messages
	page.Data["Empty"] = len(messages) == 0
	s.render(w, http.StatusOK, "inbox", page)
}

func (s *Server) handleTelegram(w http.ResponseWriter, r *http.Request, session *sess) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil {
		http.NotFound(w, r)
		return
	}
	msg, err := db.GetMessageForRecipient(s.db, id, session.UserID)
	if err != nil {
		http.NotFound(w, r)
		return
	}
	if err := db.MarkRead(s.db, id, session.UserID); err != nil {
		s.logger.Printf("markera läst: %v", err)
	}
	page, err := s.userData("Telegram", "telegram", session)
	if err != nil {
		s.httpError(w, "internt fel", http.StatusInternalServerError)
		return
	}
	page.Data["Msg"] = msg
	s.render(w, http.StatusOK, "telegram", page)
}

// handleCrack är kodknäckarsidan. Den öppnas först när morsen är avkodad.
func (s *Server) handleCrack(w http.ResponseWriter, r *http.Request, session *sess) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil {
		http.NotFound(w, r)
		return
	}
	msg, err := db.GetMessageForRecipient(s.db, id, session.UserID)
	if err != nil || msg.Cipher == "" {
		http.NotFound(w, r)
		return
	}
	if !msg.Decoded {
		http.Redirect(w, r, "/inkorg/"+strconv.FormatInt(id, 10), http.StatusSeeOther)
		return
	}
	page, err := s.userData("Kodknäckaren", "crack", session)
	if err != nil {
		s.httpError(w, "internt fel", http.StatusInternalServerError)
		return
	}
	page.Data["Msg"] = msg
	s.render(w, http.StatusOK, "crack", page)
}
