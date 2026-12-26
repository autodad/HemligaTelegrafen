package web

import (
	"net/http"
	"strings"

	"hemligatelegrafen/internal/db"
	"hemligatelegrafen/internal/morse"
)

func (s *Server) handleGetConfig(w http.ResponseWriter, r *http.Request, session *sess) {
	cfg, err := s.configWithWords()
	if err != nil {
		s.logger.Printf("ordlistor: %v", err)
		s.writeJSONError(w, http.StatusInternalServerError, "internt fel")
		return
	}
	writeJSON(w, http.StatusOK, cfg)
}

// configWithWords hämtar orden ur databasen; den delade konfigurationen
// ändras aldrig.
func (s *Server) configWithWords() (*morse.PublicConfig, error) {
	cfg := *s.morse
	cfg.Levels = append([]morse.Level(nil), s.morse.Levels...)
	for i := range cfg.Levels {
		words, err := db.TrainingWords(s.db, s.lang.Code, cfg.Levels[i].ID)
		if err != nil {
			return nil, err
		}
		cfg.Levels[i].Words = words
	}
	return &cfg, nil
}

// progressResponse är lägesrapporten som UI använder efter varje uppdrag.
type progressResponse struct {
	Rank            morse.Rank      `json:"rank"`
	RankUp          bool            `json:"rankUp"` // ny grad med det här uppdraget
	Levels          []progressLevel `json:"levels"`
	Badges          []string        `json:"badges"`
	NewBadges       []morse.Badge   `json:"newBadges"`
	Unread          int             `json:"unread"`
	CompletedLevels int             `json:"completedLevels"`
}

type progressLevel struct {
	ID          int  `json:"id"`
	SendStars   int  `json:"sendStars"`
	ListenStars int  `json:"listenStars"`
	Unlocked    bool `json:"unlocked"`
}

func (s *Server) buildProgress(userID int64, difficulty string, newBadges []morse.Badge) (*progressResponse, error) {
	rows, err := db.GetProgress(s.db, userID, difficulty)
	if err != nil {
		return nil, err
	}
	stars := map[int][2]int{} // level -> [send, listen]
	for _, r := range rows {
		pair := stars[r.LevelID]
		if r.Mode == "send" {
			pair[0] = r.BestStars
		} else {
			pair[1] = r.BestStars
		}
		stars[r.LevelID] = pair
	}
	levels := make([]progressLevel, 0, len(s.morse.Levels))
	unlocked := true
	completed := 0
	for _, lvl := range s.morse.Levels {
		pair := stars[lvl.ID]
		if pair[0] >= 1 && pair[1] >= 1 {
			completed++
		}
		levels = append(levels, progressLevel{ID: lvl.ID, SendStars: pair[0], ListenStars: pair[1], Unlocked: unlocked})
		unlocked = pair[0] >= 1 && pair[1] >= 1
	}
	badges, err := db.GetBadges(s.db, userID)
	if err != nil {
		return nil, err
	}
	unread, err := db.UnreadCount(s.db, userID)
	if err != nil {
		return nil, err
	}
	user, err := db.GetUserByID(s.db, userID)
	if err != nil {
		return nil, err
	}
	rank, err := s.rankOf(userID, user.Avatar)
	if err != nil {
		return nil, err
	}
	if newBadges == nil {
		newBadges = []morse.Badge{}
	}
	return &progressResponse{
		Rank:            rank,
		Levels:          levels,
		Badges:          badges,
		NewBadges:       newBadges,
		Unread:          unread,
		CompletedLevels: completed,
	}, nil
}

// setDifficulty validerar och sparar agentens svårighetsgrad.
var validDifficulties = map[string]bool{"nyborjare": true, "aspirant": true, "agent": true}

func (s *Server) handleSetDifficulty(w http.ResponseWriter, r *http.Request, session *sess) {
	var req struct {
		Difficulty string `json:"difficulty"`
	}
	if err := readJSON(w, r, &req); err != nil {
		s.writeJSONError(w, http.StatusBadRequest, err.Error())
		return
	}
	difficulty := strings.TrimSpace(strings.ToLower(req.Difficulty))
	if !validDifficulties[difficulty] {
		s.writeJSONError(w, http.StatusBadRequest, "Okänd svårighetsgrad.")
		return
	}
	if err := db.UpdateUserDifficulty(s.db, session.UserID, difficulty); err != nil {
		s.writeJSONError(w, http.StatusInternalServerError, "internt fel")
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"difficulty": difficulty})
}

// handleSetAvatar sparar agentens valda avatar (valideras mot listan).
func (s *Server) handleSetAvatar(w http.ResponseWriter, r *http.Request, session *sess) {
	var req struct {
		Avatar string `json:"avatar"`
	}
	if err := readJSON(w, r, &req); err != nil {
		s.writeJSONError(w, http.StatusBadRequest, err.Error())
		return
	}
	avatar := strings.TrimSpace(strings.ToLower(req.Avatar))
	if !db.ValidAvatar(avatar) {
		s.writeJSONError(w, http.StatusBadRequest, "Okänd avatar.")
		return
	}
	if err := db.UpdateUserAvatar(s.db, session.UserID, avatar); err != nil {
		s.writeJSONError(w, http.StatusInternalServerError, "internt fel")
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"avatar": avatar})
}

func (s *Server) handleGetProgress(w http.ResponseWriter, r *http.Request, session *sess) {
	resp, err := s.buildProgress(session.UserID, session.Difficulty, nil)
	if err != nil {
		s.writeJSONError(w, http.StatusInternalServerError, "internt fel")
		return
	}
	writeJSON(w, http.StatusOK, resp)
}
