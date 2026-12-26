package web

import (
	"encoding/json"
	"errors"
	"fmt"
	"html"
	"html/template"
	"net/http"
	"strings"
	"time"

	"hemligatelegrafen/internal/db"
	"hemligatelegrafen/internal/morse"
	"hemligatelegrafen/lang"
)

// UserInfo är den inloggade agenten i templates.
type UserInfo struct {
	ID          int64
	Username    string
	DisplayName string
	IsModerator bool
	Rank        morse.Rank
	Avatar      string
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
	Guest      bool // gästläget: ingen inloggning, allt sparas i webbläsaren
	Static     bool // gästläget som fristående webbsida, utan server
}

// HomeURL och TrainURL är länkarna i menyn. Gästen har egna sidor.
func (p Page) HomeURL() string {
	if p.Guest {
		return guestRoot
	}
	return "/hem"
}

func (p Page) TrainURL() string {
	if p.Guest {
		return guestTrainPath(p.Difficulty)
	}
	return "/trana"
}

func (s *Server) render(w http.ResponseWriter, status int, page string, data Page) {
	t, ok := s.tpl[page]
	if !ok {
		s.httpError(w, "internrade: template saknas", http.StatusInternalServerError)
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
	rank, err := s.rankOf(session.UserID, user.Avatar)
	if err != nil {
		return Page{}, err
	}
	return Page{
		Title:      title,
		User:       &UserInfo{ID: session.UserID, Username: session.Username, DisplayName: user.DisplayName, IsModerator: user.IsModerator, Rank: rank, Avatar: user.Avatar},
		Unread:     unread,
		CSRF:       session.CSRF,
		Alphabet:   s.morse.Alphabet.Letters,
		Difficulty: user.Difficulty,
		Data:       map[string]any{"Page": page},
	}, nil
}

// rankOf ger en agents grad; avatarens grupp avgör yrket i de högsta
// graderna (agent, detektiv, spökjägare eller spion).
func (s *Server) rankOf(userID int64, avatar string) (morse.Rank, error) {
	cleared, err := db.ClearedMissions(s.db, userID, len(s.morse.Levels))
	if err != nil {
		return morse.Rank{}, err
	}
	return s.morse.RankFor(cleared, s.difficultyName("agent", avatar)), nil
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	enc := json.NewEncoder(w)
	enc.SetEscapeHTML(false)
	_ = enc.Encode(v)
}

func (s *Server) writeJSONError(w http.ResponseWriter, status int, msg string) {
	writeJSON(w, status, map[string]any{"error": s.t(msg)})
}

func (s *Server) httpError(w http.ResponseWriter, msg string, status int) {
	http.Error(w, s.t(msg), status)
}

// readJSON läser en liten JSON-body.
func readJSON(w http.ResponseWriter, r *http.Request, dst any) error {
	r.Body = http.MaxBytesReader(w, r.Body, 8192)
	dec := json.NewDecoder(r.Body)
	if err := dec.Decode(dst); err != nil {
		return errors.New("Ogiltig begäran.")
	}
	return nil
}

// shortTime formaterar "2006-01-02 15:04:05" (UTC) som "20 dec 15:04".
func (s *Server) shortTime(stored string) string {
	t, err := time.ParseInLocation("2006-01-02 15:04:05", stored, time.UTC)
	if err != nil {
		return stored
	}
	return fmt.Sprintf("%d %s %02d:%02d", t.Day(), s.lang.Months[t.Month()-1], t.Hour(), t.Minute())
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

func (s *Server) funcMap() template.FuncMap {
	return template.FuncMap{
		"t": s.t, "th": s.th,
		"lang":       func() string { return s.lang.Code },
		"themeColor": func() string { return s.theme.Color },
		// ownImage: har språket eller temat en egen version av bilden?
		"ownImage":   func(name string) bool { _, ok := s.assets["img/"+name]; return ok || s.lang.Code == lang.Source },
		"svTime":     s.shortTime,
		"stars":      starsBars,
		"initial":    initial,
		"avatarHTML": avatarHTML,
		"cipherName": s.morse.CipherName,
	}
}
