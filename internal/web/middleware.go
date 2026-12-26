package web

import (
	"log"
	"net/http"
	"strings"
	"time"

	"hemligatelegrafen/internal/auth"
	"hemligatelegrafen/internal/db"
)

// sessionFromRequest läser sessioncookien och slår upp den i databasen.
// Returnerar nil om agenten inte är inloggad.
func (s *Server) sessionFromRequest(r *http.Request) *sess {
	c, err := r.Cookie(sessionCookie)
	if err != nil || c.Value == "" {
		return nil
	}
	row, err := db.GetSession(s.db, auth.HashToken(c.Value))
	if err != nil {
		return nil
	}
	diff := row.Difficulty
	if diff == "" {
		diff = "nyborjare"
	}
	return &sess{UserID: row.UserID, Username: row.Username, Difficulty: diff, CSRF: row.CSRF}
}

// pageGuard skyddar en HTML-sida: oinloggad skickas till /login.
func (s *Server) pageGuard(next func(http.ResponseWriter, *http.Request, *sess)) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		session := s.sessionFromRequest(r)
		if session == nil {
			http.Redirect(w, r, "/login", http.StatusSeeOther)
			return
		}
		w.Header().Set("Cache-Control", "no-store")
		next(w, r, session)
	}
}

// apiGuard skyddar ett JSON-API.
func (s *Server) apiGuard(next func(http.ResponseWriter, *http.Request, *sess)) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		session := s.sessionFromRequest(r)
		if session == nil {
			s.writeJSONError(w, http.StatusUnauthorized, "Du är inte inloggad.")
			return
		}
		w.Header().Set("Cache-Control", "no-store")
		next(w, r, session)
	}
}

// apiGuardCSRF kräver dessutom CSRF-huvudet X-CSRF-Token för POST-anrop.
func (s *Server) apiGuardCSRF(next func(http.ResponseWriter, *http.Request, *sess)) http.HandlerFunc {
	return s.apiGuard(func(w http.ResponseWriter, r *http.Request, session *sess) {
		if r.Header.Get("X-CSRF-Token") != session.CSRF {
			s.writeJSONError(w, http.StatusForbidden, "Säkerhetstoken saknas – ladda om sidan.")
			return
		}
		next(w, r, session)
	})
}

// ensureCSRFCookie ser till att inloggningsformuläret har en giltig
// dubbel-submit-token (cookie + dolt fält).
func (s *Server) ensureCSRFCookie(w http.ResponseWriter, r *http.Request) string {
	if c, err := r.Cookie(csrfCookie); err == nil && auth.ValidCSRF(c.Value) {
		return c.Value
	}
	token := auth.NewCSRF()
	http.SetCookie(w, &http.Cookie{
		Name:     csrfCookie,
		Value:    token,
		Path:     "/",
		HttpOnly: true,
		SameSite: http.SameSiteLaxMode,
		Secure:   s.cfg.SecureCookies,
		MaxAge:   int(2 * time.Hour / time.Second),
	})
	return token
}

// csrfCookieMatches kontrollerar dubbel-submit-token vid inloggning.
func csrfCookieMatches(r *http.Request, formValue string) bool {
	c, err := r.Cookie(csrfCookie)
	if err != nil || !auth.ValidCSRF(c.Value) || !auth.ValidCSRF(formValue) {
		return false
	}
	return c.Value == formValue
}

// secureHeaders sätter strikta headers på allt. CSP: inga externa källor,
// inga inline-script – hela frontend ligger under /static.
func secureHeaders(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		h := w.Header()
		h.Set("Content-Security-Policy",
			"default-src 'self'; script-src 'self'; style-src 'self'; img-src 'self' data:; "+
				"connect-src 'self'; font-src 'self'; object-src 'none'; frame-ancestors 'none'; "+
				"base-uri 'self'; form-action 'self'")
		h.Set("X-Content-Type-Options", "nosniff")
		h.Set("Referrer-Policy", "no-referrer")
		h.Set("X-Frame-Options", "DENY")
		h.Set("Permissions-Policy", "camera=(), microphone=(), geolocation=()")
		next.ServeHTTP(w, r)
	})
}

// statusWriter fångar svarskoden för loggning.
type statusWriter struct {
	http.ResponseWriter
	status int
}

func (sw *statusWriter) WriteHeader(code int) {
	sw.status = code
	sw.ResponseWriter.WriteHeader(code)
}

// requestLogger loggar metod, sökväg, status och tid – medvetet UTAN
// IP-adresser, user-agents eller annan persondata (GDPR).
func requestLogger(logger *log.Logger, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		sw := &statusWriter{ResponseWriter: w, status: http.StatusOK}
		start := time.Now()
		next.ServeHTTP(sw, r)
		logger.Printf("http %s %s -> %d (%d ms)", r.Method, r.URL.Path, sw.status, time.Since(start).Milliseconds())
	})
}

// staticCacheHeaders: statiska filer får cachas kort (innehållsförändringar
// i en uppdaterad binär ska komma fram snabbt).
func staticCacheHeaders(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "public, max-age=300")
		next.ServeHTTP(w, r)
	})
}

// trimName håller agentnamn i normalform.
func trimName(v string) string { return strings.ToLower(strings.TrimSpace(v)) }
