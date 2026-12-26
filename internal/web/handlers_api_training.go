package web

import (
	"net/http"
	"strconv"

	"hemligatelegrafen/internal/db"
	"hemligatelegrafen/internal/morse"
)

type trainingRequest struct {
	LevelID  int    `json:"levelId"`
	Mode     string `json:"mode"`
	FirstTry int    `json:"firstTry"`
	Total    int    `json:"total"`
}

func (s *Server) handleTrainingComplete(w http.ResponseWriter, r *http.Request, session *sess) {
	var req trainingRequest
	if err := readJSON(w, r, &req); err != nil {
		s.writeJSONError(w, http.StatusBadRequest, err.Error())
		return
	}
	var level *morse.Level
	for i := range s.morse.Levels {
		if s.morse.Levels[i].ID == req.LevelID {
			level = &s.morse.Levels[i]
		}
	}
	if level == nil || (req.Mode != "send" && req.Mode != "listen") {
		s.writeJSONError(w, http.StatusBadRequest, "okänt uppdrag")
		return
	}
	total := level.Prompts
	if req.Total != total || req.FirstTry < 0 || req.FirstTry > total {
		s.writeJSONError(w, http.StatusBadRequest, "ogiltigt resultat")
		return
	}
	stars := morse.StarsFor(req.FirstTry, total)
	var newBadges []morse.Badge
	grant := func(key string) {
		fresh, err := db.GrantBadge(s.db, session.UserID, key)
		if err == nil && fresh {
			for _, b := range s.morse.Badges {
				if b.Key == key {
					newBadges = append(newBadges, b)
				}
			}
		}
	}
	// Framstegen räknas per svårighetsgrad – agentens nuvarande spår.
	difficulty := session.Difficulty
	if difficulty == "" {
		difficulty = "nyborjare"
	}
	// Avataren påverkar bara gradens namn, inte om den är ny.
	before, err := s.rankOf(session.UserID, "")
	if err != nil {
		s.writeJSONError(w, http.StatusInternalServerError, "internt fel")
		return
	}
	if stars >= 1 {
		accuracy := req.FirstTry * 100 / total
		if err := db.UpsertProgress(s.db, session.UserID, int64(level.ID), difficulty, req.Mode, stars, accuracy); err != nil {
			s.writeJSONError(w, http.StatusInternalServerError, "internt fel")
			return
		}
		if req.Mode == "listen" {
			grant("listener")
		}
		if stars == 3 {
			grant("star_shooter")
		}
		if s.levelCompleted(session.UserID, level.ID, difficulty) {
			grant("level" + strconv.Itoa(level.ID))
			if s.allLevelsCompleted(session.UserID, difficulty) {
				grant("master_agent")
				grant("medal_" + difficulty)
			}
		}
		// Märken för att klara samma nivå många gånger.
		if done, err := db.LevelCompletions(s.db, session.UserID, level.ID, difficulty); err == nil {
			for _, m := range morse.Milestones {
				if m.Level == level.ID && done >= m.Count {
					grant(m.Badge)
				}
			}
		}
	}
	resp, err := s.buildProgress(session.UserID, difficulty, newBadges)
	if err != nil {
		s.writeJSONError(w, http.StatusInternalServerError, "internt fel")
		return
	}
	resp.RankUp = resp.Rank.Key != before.Key
	writeJSON(w, http.StatusOK, map[string]any{"stars": stars, "progress": resp})
}

func (s *Server) levelCompleted(userID int64, levelID int, difficulty string) bool {
	send, listen, err := db.LevelStars(s.db, userID, levelID, difficulty)
	return err == nil && send >= 1 && listen >= 1
}

func (s *Server) allLevelsCompleted(userID int64, difficulty string) bool {
	for _, lvl := range s.morse.Levels {
		if !s.levelCompleted(userID, lvl.ID, difficulty) {
			return false
		}
	}
	return true
}
