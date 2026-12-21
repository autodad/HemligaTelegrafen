package web

import (
	"encoding/json"
	"fmt"
	"html"
	"html/template"
	"net/http"
	"strings"
	"time"

	"hemligatelegrafen/internal/db"
	"hemligatelegrafen/internal/morse"
)

// UserInfo är den inloggade agenten i templates.
type UserInfo struct {
	ID       int64
	Username string
	Rank     string
	Avatar   string
}

// Page är allt en sid-template behöver.
type Page struct {
	Title      string
	User       *UserInfo
	Unread     int
	CSRF       string
	Alphabet   []morse.Letter
	Difficulty string
	Data       map[string]any
}

func (s *Server) render(w http.ResponseWriter, status int, page string, data Page) {
	t, ok := s.tpl[page]
	if !ok {
		http.Error(w, "internrade: template saknas", http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.WriteHeader(status)
	if err := t.ExecuteTemplate(w, "layout", data); err != nil {
		s.logger.Printf("template %s: %v", page, err)
	}
}

// userData bygger den gemensamma sid-dataan för en inloggad agent.
func (s *Server) userData(title, page string, session *sess) (Page, error) {
	unread, err := db.UnreadCount(s.db, session.UserID)
	if err != nil {
		return Page{}, err
	}
	user, err := db.GetUserByID(s.db, session.UserID)
	if err != nil {
		return Page{}, err
	}
	// completed räknas i agentens nuvarande svårighetsgrad (per spår).
	completed, err := s.completedLevelCount(session.UserID, session.Difficulty)
	if err != nil {
		return Page{}, err
	}
	rank := morse.RankFor(completed)
	return Page{
		Title:      title,
		User:       &UserInfo{ID: session.UserID, Username: session.Username, Rank: rank.Name, Avatar: user.Avatar},
		Unread:     unread,
		CSRF:       session.CSRF,
		Alphabet:   s.morse.Alphabet.Letters,
		Difficulty: user.Difficulty,
		Data:       map[string]any{"Page": page},
	}, nil
}

// completedLevelCount räknar nivåer som är klara i båda lägena (stjärna ≥ 1)
// i den angivna svårighetsgraden – graden och kartan räknas per spår.
func (s *Server) completedLevelCount(userID int64, difficulty string) (int, error) {
	rows, err := db.GetProgress(s.db, userID, difficulty)
	if err != nil {
		return 0, err
	}
	completed := 0
	for _, lvl := range s.morse.Levels {
		sendOK, listenOK := false, false
		for _, r := range rows {
			if r.LevelID == lvl.ID && r.BestStars >= 1 {
				if r.Mode == "send" {
					sendOK = true
				} else {
					listenOK = true
				}
			}
		}
		if sendOK && listenOK {
			completed++
		}
	}
	return completed, nil
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	enc := json.NewEncoder(w)
	enc.SetEscapeHTML(false)
	_ = enc.Encode(v)
}

func writeJSONError(w http.ResponseWriter, status int, msg string) {
	writeJSON(w, status, map[string]any{"error": msg})
}

// readJSON läser en liten JSON-body.
func readJSON(w http.ResponseWriter, r *http.Request, dst any) error {
	r.Body = http.MaxBytesReader(w, r.Body, 8192)
	dec := json.NewDecoder(r.Body)
	if err := dec.Decode(dst); err != nil {
		return fmt.Errorf("ogiltig begäran: %w", err)
	}
	return nil
}

// svTime formaterar "2006-01-02 15:04:05" (UTC) som "20 dec 15:04".
func svTime(stored string) string {
	t, err := time.ParseInLocation("2006-01-02 15:04:05", stored, time.UTC)
	if err != nil {
		return stored
	}
	months := map[time.Month]string{
		time.January: "jan", time.February: "feb", time.March: "mar", time.April: "apr",
		time.May: "maj", time.June: "jun", time.July: "jul", time.August: "aug",
		time.September: "sep", time.October: "okt", time.November: "nov", time.December: "dec",
	}
	return fmt.Sprintf("%d %s %02d:%02d", t.Day(), months[t.Month()], t.Hour(), t.Minute())
}

// starsBars renderar stjärnor som ★ och ☆.
func starsBars(n int) string {
	s := ""
	for i := 1; i <= 3; i++ {
		if i <= n {
			s += "★"
		} else {
			s += "☆"
		}
	}
	return s
}

// initial ger första bokstaven (stor) i ett agentnamn – fallback när
// ingen avatar är vald.
func initial(s string) string {
	r := []rune(strings.TrimSpace(s))
	if len(r) == 0 {
		return "?"
	}
	return strings.ToUpper(string(r[0]))
}

// avatarHTML renderar en agents avatarbild, eller en rund förstabokstavs-
// fallback när ingen avatar är vald. Används vid namn på Hem, Radio,
// Inkorg och Telegram. Valfri tredje parameter åsidosätter storleksklassen
// (t.ex. "msg-avatar avatar-hero" för den stora avataren på Hem);
// utan den används den normala 40px-brickan.
func avatarHTML(avatar, name string, cls ...string) template.HTML {
	esc := html.EscapeString
	class := "msg-avatar"
	if len(cls) > 0 && cls[0] != "" {
		class = cls[0]
	}
	if avatar != "" && db.ValidAvatar(avatar) {
		return template.HTML(fmt.Sprintf(`<img src="/static/img/avatar/%s.png" alt="" class="%s">`, esc(avatar), esc(class)))
	}
	return template.HTML(fmt.Sprintf(`<span class="%s avatar-fallback" aria-hidden="true">%s</span>`, esc(class), esc(initial(name))))
}

var funcMap = template.FuncMap{"svTime": svTime, "stars": starsBars, "initial": initial, "avatarHTML": avatarHTML}
