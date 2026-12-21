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
	Letters     string
	NewLetters  string
	SendStars   int
	ListenStars int
	Locked      bool
}

func (s *Server) levelViews(userID int64) ([]levelView, error) {
	rows, err := db.GetProgress(s.db, userID)
	if err != nil {
		return nil, err
	}
	levels := s.morse.Levels
	out := make([]levelView, 0, len(levels))
	prevDone := true
	for _, lvl := range levels {
		view := levelView{ID: lvl.ID, Name: lvl.Name, Desc: lvl.Desc,
			Letters: strings.Join(lvl.Letters, " "), NewLetters: strings.Join(lvl.NewLetters, " ")}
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

func (s *Server) handleHome(w http.ResponseWriter, r *http.Request, session *sess) {
	page, err := s.userData("Hem", "home", session)
	if err != nil {
		http.Error(w, "internt fel", http.StatusInternalServerError)
		return
	}
	levels, err := s.levelViews(session.UserID)
	if err != nil {
		http.Error(w, "internt fel", http.StatusInternalServerError)
		return
	}
	badges, err := db.GetBadges(s.db, session.UserID)
	if err != nil {
		http.Error(w, "internt fel", http.StatusInternalServerError)
		return
	}
	earned := map[string]bool{}
	for _, b := range badges {
		earned[b] = true
	}
	type badgeView struct {
		morse.Badge
		Earned bool
	}
	badgesView := make([]badgeView, 0, len(s.morse.Badges))
	for _, b := range s.morse.Badges {
		badgesView = append(badgesView, badgeView{Badge: b, Earned: earned[b.Key]})
	}
	completed, err := s.completedLevelCount(session.UserID)
	if err != nil {
		http.Error(w, "internt fel", http.StatusInternalServerError)
		return
	}
	type diffOption struct{ Key, Name, Desc string }
	page.Data["Difficulties"] = []diffOption{
		{"nyborjare", "Nybörjare", "Fusk-lappen är alltid framme, med ordet du ska nyckla eller lyssna på."},
		{"aspirant", "Aspirant", "Fusk-lappen öppnar och stänger du själv."},
		{"agent", "Agent", "Ingen fusk-lapp – för riktiga proffs."},
	}
	page.Data["Avatars"] = db.ValidAvatars
	page.Data["Levels"] = levels
	page.Data["Badges"] = badgesView
	page.Data["Rank"] = morse.RankFor(completed)
	s.render(w, http.StatusOK, "home", page)
}

func (s *Server) handleTraining(w http.ResponseWriter, r *http.Request, session *sess) {
	page, err := s.userData("Träna", "training", session)
	if err != nil {
		http.Error(w, "internt fel", http.StatusInternalServerError)
		return
	}
	levels, err := s.levelViews(session.UserID)
	if err != nil {
		http.Error(w, "internt fel", http.StatusInternalServerError)
		return
	}
	page.Data["Levels"] = levels
	s.render(w, http.StatusOK, "training", page)
}

func (s *Server) handleRadio(w http.ResponseWriter, r *http.Request, session *sess) {
	page, err := s.userData("Hemlig radio", "radio", session)
	if err != nil {
		http.Error(w, "internt fel", http.StatusInternalServerError)
		return
	}
	recipients, err := db.ListAgents(s.db, session.UserID)
	if err != nil {
		http.Error(w, "internt fel", http.StatusInternalServerError)
		return
	}
	if len(recipients) == 0 {
		page.Data["NoAgents"] = true
	}
	page.Data["Recipients"] = recipients
	sent, err := db.ListSent(s.db, session.UserID)
	if err != nil {
		http.Error(w, "internt fel", http.StatusInternalServerError)
		return
	}
	page.Data["Sent"] = sent
	s.render(w, http.StatusOK, "radio", page)
}

func (s *Server) handleInbox(w http.ResponseWriter, r *http.Request, session *sess) {
	page, err := s.userData("Inkorg", "inbox", session)
	if err != nil {
		http.Error(w, "internt fel", http.StatusInternalServerError)
		return
	}
	messages, err := db.ListInbox(s.db, session.UserID)
	if err != nil {
		http.Error(w, "internt fel", http.StatusInternalServerError)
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
		http.Error(w, "internt fel", http.StatusInternalServerError)
		return
	}
	page.Data["Msg"] = msg
	s.render(w, http.StatusOK, "telegram", page)
}
