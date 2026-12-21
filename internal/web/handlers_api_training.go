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
		writeJSONError(w, http.StatusBadRequest, err.Error())
		return
	}
	var level *morse.Level
	for i := range s.morse.Levels {
		if s.morse.Levels[i].ID == req.LevelID {
			level = &s.morse.Levels[i]
		}
	}
	if level == nil || (req.Mode != "send" && req.Mode != "listen") {
		writeJSONError(w, http.StatusBadRequest, "okänt uppdrag")
		return
	}
	total := s.morse.Mission.Prompts
	if req.Total != total || req.FirstTry < 0 || req.FirstTry > total {
		writeJSONError(w, http.StatusBadRequest, "ogiltigt resultat")
		return
	}
	// Stjärnor: 5/5 första försöket = 3, 4/5 = 2, minst 3/5 = 1, annars 0.
	stars := 0
	switch {
	case req.FirstTry == total:
		stars = 3
	case req.FirstTry >= total-1:
		stars = 2
	case req.FirstTry >= 3:
		stars = 1
	}
	var newBadges []morse.Badge
	grant := func(key string) {
		fresh, err := db.GrantBadge(s.db, session.UserID, key)
		if err == nil && fresh {
			for _, b := range morse.Badges {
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
	if stars >= 1 {
		accuracy := req.FirstTry * 100 / total
		if err := db.UpsertProgress(s.db, session.UserID, int64(level.ID), difficulty, req.Mode, stars, accuracy); err != nil {
			writeJSONError(w, http.StatusInternalServerError, "internt fel")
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
			}
		}
		// Miljömärken: bonusnivå 4 är värd att tas om många gånger –
		// märken vid 10/20/30/40/50 klarade uppdrag (båda lägena tillsammans).
		if level.ID == 4 {
			if done, err := db.LevelCompletions(s.db, session.UserID, level.ID, difficulty); err == nil {
				for _, m := range []struct {
					n   int
					key string
				}{{10, "lvl4_m10"}, {20, "lvl4_m20"}, {30, "lvl4_m30"}, {40, "lvl4_m40"}, {50, "lvl4_m50"}} {
					if done >= m.n {
						grant(m.key)
					}
				}
			}
		}
	}
	resp, err := s.buildProgress(session.UserID, difficulty, newBadges)
	if err != nil {
		writeJSONError(w, http.StatusInternalServerError, "internt fel")
		return
	}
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
