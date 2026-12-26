package web

import (
	"net/http"
	"sync"
	"time"

	"hemligatelegrafen/internal/auth"
	"hemligatelegrafen/internal/db"
)

// loginFailures räknar misslyckade inloggningsförsök per agentnamn för att
// bromsa gissningar. Medvetet utan IP-adresser (GDPR).
type failureTracker struct {
	mu    sync.Mutex
	tries map[string][]time.Time
}

var failures = &failureTracker{tries: map[string][]time.Time{}}

func (f *failureTracker) tooMany(name string) bool {
	f.mu.Lock()
	defer f.mu.Unlock()
	now := time.Now()
	fresh := f.tries[name][:0]
	for _, t := range f.tries[name] {
		if now.Sub(t) < 15*time.Minute {
			fresh = append(fresh, t)
		}
	}
	f.tries[name] = fresh
	return len(fresh) >= 5
}

func (f *failureTracker) register(name string) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.tries[name] = append(f.tries[name], time.Now())
}

func (f *failureTracker) reset(name string) {
	f.mu.Lock()
	defer f.mu.Unlock()
	delete(f.tries, name)
}

func (s *Server) handleRoot(w http.ResponseWriter, r *http.Request) {
	if s.sessionFromRequest(r) != nil {
		http.Redirect(w, r, "/hem", http.StatusSeeOther)
		return
	}
	http.Redirect(w, r, "/login", http.StatusSeeOther)
}

func (s *Server) handleLoginPage(w http.ResponseWriter, r *http.Request) {
	if s.sessionFromRequest(r) != nil {
		http.Redirect(w, r, "/hem", http.StatusSeeOther)
		return
	}
	csrf := s.ensureCSRFCookie(w, r)
	s.render(w, http.StatusOK, "login", Page{
		Title: "Logga in",
		CSRF:  csrf,
		Data:  map[string]any{"Page": "login"},
	})
}

func (s *Server) handleLoginSubmit(w http.ResponseWriter, r *http.Request) {
	if s.sessionFromRequest(r) != nil {
		http.Redirect(w, r, "/hem", http.StatusSeeOther)
		return
	}
	if err := r.ParseForm(); err != nil {
		s.httpError(w, "ogiltigt formulär", http.StatusBadRequest)
		return
	}
	username := trimName(r.PostFormValue("username"))
	password := r.PostFormValue("password")

	renderFail := func(msg string) {
		s.render(w, http.StatusOK, "login", Page{
			Title: "Logga in",
			CSRF:  s.ensureCSRFCookie(w, r),
			Data:  map[string]any{"Page": "login", "Error": s.t(msg), "Username": username},
		})
	}

	if !csrfCookieMatches(r, r.PostFormValue("csrf")) {
		renderFail("Säkerhetstoken saknas – ladda om sidan och försök igen.")
		return
	}
	if auth.ValidateUsername(username) != nil || password == "" {
		time.Sleep(300 * time.Millisecond)
		renderFail("Fel agentnamn eller lösenord.")
		return
	}
	if failures.tooMany(username) {
		// Bromsa kraftiga gissningar – utan att avslöja exakt vad som gäller.
		time.Sleep(1500 * time.Millisecond)
	}

	_, hash, err := db.GetUserByUsername(s.db, username)
	if err != nil {
		auth.VerifyDummy() // jämna ut svarstiden
		failures.register(username)
		time.Sleep(300 * time.Millisecond)
		renderFail("Fel agentnamn eller lösenord.")
		return
	}
	if !auth.VerifyPassword(hash, password) {
		failures.register(username)
		time.Sleep(300 * time.Millisecond)
		renderFail("Fel agentnamn eller lösenord.")
		return
	}

	failures.reset(username)
	_ = db.DeleteExpiredSessions(s.db)

	raw, tokenHash, err := auth.NewSessionToken()
	if err != nil {
		s.httpError(w, "internt fel", http.StatusInternalServerError)
		return
	}
	user, _, err := db.GetUserByUsername(s.db, username)
	if err != nil {
		s.httpError(w, "internt fel", http.StatusInternalServerError)
		return
	}
	csrf := auth.NewCSRF()
	if err := db.CreateSession(s.db, tokenHash, user.ID, csrf, sessionTTL); err != nil {
		s.httpError(w, "internt fel", http.StatusInternalServerError)
		return
	}

	http.SetCookie(w, &http.Cookie{
		Name:     sessionCookie,
		Value:    raw,
		Path:     "/",
		HttpOnly: true,
		SameSite: http.SameSiteLaxMode,
		Secure:   s.cfg.SecureCookies,
		MaxAge:   int(sessionTTL / time.Second),
	})
	// Rotera inloggningscookien så den inte kan återanvändas.
	http.SetCookie(w, &http.Cookie{
		Name:     csrfCookie,
		Value:    auth.NewCSRF(),
		Path:     "/",
		HttpOnly: true,
		SameSite: http.SameSiteLaxMode,
		Secure:   s.cfg.SecureCookies,
		MaxAge:   int(2 * time.Hour / time.Second),
	})
	http.Redirect(w, r, "/hem", http.StatusSeeOther)
}

func (s *Server) handleLogout(w http.ResponseWriter, r *http.Request) {
	session := s.sessionFromRequest(r)
	if session != nil {
		if err := r.ParseForm(); err != nil || r.PostFormValue("csrf") != session.CSRF {
			s.httpError(w, "ogiltig säkerhetstoken", http.StatusForbidden)
			return
		}
		if c, err := r.Cookie(sessionCookie); err == nil {
			_ = db.DeleteSession(s.db, auth.HashToken(c.Value))
		}
	}
	http.SetCookie(w, &http.Cookie{Name: sessionCookie, Value: "", Path: "/", MaxAge: -1, HttpOnly: true, SameSite: http.SameSiteLaxMode, Secure: s.cfg.SecureCookies})
	http.SetCookie(w, &http.Cookie{Name: csrfCookie, Value: "", Path: "/", MaxAge: -1, HttpOnly: true, SameSite: http.SameSiteLaxMode, Secure: s.cfg.SecureCookies})
	http.Redirect(w, r, "/login", http.StatusSeeOther)
}
