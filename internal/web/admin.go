package web

// admin.go – vuxen-centralen på /admin: här skapas agenter och deras
// slumpade lösenord byts mot sådana åttaåringar kommer ihåg.
//
// Dörren låses av HT_ADMIN_PASSWORD (minst adminPWMinLength tecken).
// Är variabeln tom – eller för kort – är hela /admin avstängd (404),
// så att en svag konfiguration aldrig råkar skydda något.
//
// Adminsessionen ligger i minnet (12 h): en omstart kräver ny inloggning,
// vilket passar ett verktyg en vuxen använder sällan. Formulären skyddas
// av samma dubbel-submit-CSRF-cookie som agentinloggningen.

import (
	"crypto/rand"
	"html/template"
	"math/big"
	"net/http"
	"sync"
	"time"
	"unicode/utf8"

	"hemligatelegrafen/internal/auth"
	"hemligatelegrafen/internal/db"
)

const (
	adminSessionCookie = "ht_admin"
	adminSessionTTL    = 12 * time.Hour
	adminPWMinLength   = 12
)

// adminFlashMsg är engångsmeddelandet efter ett formulär (PRG-mönstret:
// POST -> redirect -> visas en gång, lösenord hamnar aldrig i URL:en).
type adminFlashMsg struct {
	Kind       string // "ok" | "error"
	Text       string
	Agent      string
	Password   string // visad EN gång (slumpat eller nysatt)
	ShowPW     bool
	Expiration time.Time
}

// adminStore håller sessioner (token-hash -> förfallotid) och flashmeddelanden.
type adminStore struct {
	mu     sync.Mutex
	tokens map[string]time.Time
	flash  map[string]adminFlashMsg
}

var admin = &adminStore{tokens: map[string]time.Time{}, flash: map[string]adminFlashMsg{}}

func (a *adminStore) newSession() (string, error) {
	raw, hash, err := auth.NewSessionToken()
	if err != nil {
		return "", err
	}
	key := string(hash)
	a.mu.Lock()
	a.tokens[key] = time.Now().Add(adminSessionTTL)
	now := time.Now()
	for h, exp := range a.tokens { // städa medan vi ändå håller låset
		if now.After(exp) {
			delete(a.tokens, h)
		}
	}
	for k, f := range a.flash {
		if now.After(f.Expiration) {
			delete(a.flash, k)
		}
	}
	a.mu.Unlock()
	return raw, nil
}

func (a *adminStore) valid(r *http.Request) bool {
	c, err := r.Cookie(adminSessionCookie)
	if err != nil || c.Value == "" {
		return false
	}
	key := string(auth.HashToken(c.Value))
	a.mu.Lock()
	defer a.mu.Unlock()
	exp, ok := a.tokens[key]
	return ok && !time.Now().After(exp)
}

func (a *adminStore) logout(r *http.Request) {
	if c, err := r.Cookie(adminSessionCookie); err == nil && c.Value != "" {
		a.mu.Lock()
		delete(a.tokens, string(auth.HashToken(c.Value)))
		a.mu.Unlock()
	}
}

func (a *adminStore) putFlash(msg adminFlashMsg) string {
	token := auth.NewCSRF()
	a.mu.Lock()
	msg.Expiration = time.Now().Add(5 * time.Minute)
	a.flash[token] = msg
	a.mu.Unlock()
	return token
}

func (a *adminStore) takeFlash(token string) (adminFlashMsg, bool) {
	if token == "" {
		return adminFlashMsg{}, false
	}
	a.mu.Lock()
	defer a.mu.Unlock()
	msg, ok := a.flash[token]
	if !ok {
		return adminFlashMsg{}, false
	}
	delete(a.flash, token) // visas bara en gång
	return msg, true
}

// pwAlphabet saknar l och 0/1 så att barn inte läser fel.
const pwAlphabet = "abcdefghjkmnpqrstuvwxyz23456789"

// randomPassword ger ett slumpat, barnvänligt lösenord (8 tecken) –
// samma stil som agentctl.
func randomPassword() string {
	out := make([]rune, 8)
	for i := range out {
		n, err := rand.Int(rand.Reader, big.NewInt(int64(len(pwAlphabet))))
		if err != nil {
			return ""
		}
		out[i] = rune(pwAlphabet[n.Int64()])
	}
	return string(out)
}

// adminPasswordOK rapporterar om HT_ADMIN_PASSWORD räcker som längd.
func adminPasswordOK(p string) bool {
	return utf8.RuneCountInString(p) >= adminPWMinLength
}

// adminGuard skyddar /admin-sidor. Ingen adminnyckel konfigurerad -> 404.
func (s *Server) adminEnabled() bool { return s.adminHash != "" }

func (s *Server) adminGuard(next func(http.ResponseWriter, *http.Request)) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if !s.adminEnabled() {
			http.NotFound(w, r)
			return
		}
		if !admin.valid(r) {
			http.Redirect(w, r, "/admin/login", http.StatusSeeOther)
			return
		}
		w.Header().Set("Cache-Control", "no-store")
		next(w, r)
	}
}

// handleAdminLoginPage visar admin-inloggningen (404 när /admin är avstängd).
func (s *Server) handleAdminLoginPage(w http.ResponseWriter, r *http.Request) {
	if !s.adminEnabled() {
		http.NotFound(w, r)
		return
	}
	if admin.valid(r) {
		http.Redirect(w, r, "/admin", http.StatusSeeOther)
		return
	}
	s.render(w, http.StatusOK, "adminlogin", Page{
		Title: "Agentcentralen",
		CSRF:  s.ensureCSRFCookie(w, r),
		Data:  map[string]any{"Page": "adminlogin", "Error": r.URL.Query().Get("fel")},
	})
}

// handleAdminLoginPost verifierar det långa admin-lösenordet (bcrypt).
func (s *Server) handleAdminLoginPost(w http.ResponseWriter, r *http.Request) {
	if !s.adminEnabled() {
		http.NotFound(w, r)
		return
	}
	if err := r.ParseForm(); err != nil {
		s.httpError(w, "ogiltigt formulär", http.StatusBadRequest)
		return
	}
	fail := func(msg string) {
		http.Redirect(w, r, "/admin/login?fel="+template.URLQueryEscaper(s.t(msg)), http.StatusSeeOther)
	}
	if !csrfCookieMatches(r, r.PostFormValue("csrf")) {
		fail("Säkerhetstoken saknas – ladda om sidan och försök igen.")
		return
	}
	password := r.PostFormValue("password")
	if password == "" {
		fail("Skriv admin-lösenordet.")
		return
	}
	// Bromsa gissningar: samma tracker som agent-inloggningen, egen nyckel.
	if failures.tooMany(":admin:") {
		time.Sleep(1500 * time.Millisecond)
	}
	if !auth.VerifyPassword(s.adminHash, password) {
		failures.register(":admin:")
		time.Sleep(300 * time.Millisecond)
		fail("Fel admin-lösenord.")
		return
	}
	failures.reset(":admin:")

	raw, err := admin.newSession()
	if err != nil {
		s.httpError(w, "internt fel", http.StatusInternalServerError)
		return
	}
	http.SetCookie(w, &http.Cookie{
		Name: adminSessionCookie, Value: raw, Path: "/",
		HttpOnly: true, SameSite: http.SameSiteLaxMode,
		Secure: s.cfg.SecureCookies, MaxAge: int(adminSessionTTL / time.Second),
	})
	// Rotera CSRF-cookien vid inloggning.
	http.SetCookie(w, &http.Cookie{
		Name: csrfCookie, Value: auth.NewCSRF(), Path: "/",
		HttpOnly: true, SameSite: http.SameSiteLaxMode,
		Secure: s.cfg.SecureCookies, MaxAge: int(2 * time.Hour / time.Second),
	})
	http.Redirect(w, r, "/admin", http.StatusSeeOther)
}

// handleAdminLogout rensar adminsessionen.
func (s *Server) handleAdminLogout(w http.ResponseWriter, r *http.Request) {
	if !s.adminEnabled() {
		http.NotFound(w, r)
		return
	}
	if err := r.ParseForm(); err != nil || !csrfCookieMatches(r, r.PostFormValue("csrf")) {
		s.httpError(w, "ogiltig säkerhetstoken", http.StatusForbidden)
		return
	}
	admin.logout(r)
	http.SetCookie(w, &http.Cookie{Name: adminSessionCookie, Value: "", Path: "/", MaxAge: -1,
		HttpOnly: true, SameSite: http.SameSiteLaxMode, Secure: s.cfg.SecureCookies})
	http.Redirect(w, r, "/admin/login", http.StatusSeeOther)
}

// handleAdmin visar centralen: flashmeddelande, formulär och agentlista.
func (s *Server) handleAdmin(w http.ResponseWriter, r *http.Request) {
	agents, err := db.ListAgents(s.db, 0) // 0 = uteslut ingen
	if err != nil {
		s.httpError(w, "internt fel", http.StatusInternalServerError)
		return
	}
	words, err := db.FilterWords(s.db)
	if err != nil {
		s.httpError(w, "internt fel", http.StatusInternalServerError)
		return
	}
	data := map[string]any{"Page": "admin", "Agents": agents, "FilterWords": words, "FilterAction": "/admin/filter"}
	if msg, ok := admin.takeFlash(r.URL.Query().Get("msg")); ok {
		data["Flash"] = msg
	}
	s.render(w, http.StatusOK, "admin", Page{
		Title: "Agentcentralen",
		CSRF:  s.ensureCSRFCookie(w, r),
		Data:  data,
	})
}

// handleAdminDelete tar bort en agent helt. Telegram, framsteg och märken
// följer med via ON DELETE CASCADE i databasen – därför bekräftar
// gränssnittet först.
func (s *Server) handleAdminDelete(w http.ResponseWriter, r *http.Request) {
	if !s.adminEnabled() {
		http.NotFound(w, r)
		return
	}
	if err := r.ParseForm(); err != nil || !csrfCookieMatches(r, r.PostFormValue("csrf")) {
		s.httpError(w, "ogiltig säkerhetstoken", http.StatusForbidden)
		return
	}
	name := trimName(r.PostFormValue("username"))
	if err := auth.ValidateUsername(name); err != nil {
		s.adminRedirectFlash(w, r, adminFlashMsg{Kind: "error", Text: s.t(err.Error()), Agent: name})
		return
	}
	if err := db.DeleteUser(s.db, name); err != nil {
		msg := s.t("Kunde inte ta bort agenten: {0}", s.t(err.Error()))
		if err == db.ErrNotFound {
			msg = s.t("Det finns ingen agent med det namnet.")
		}
		s.adminRedirectFlash(w, r, adminFlashMsg{Kind: "error", Text: msg, Agent: name})
		return
	}
	s.adminRedirectFlash(w, r, adminFlashMsg{
		Kind: "ok",
		Text: s.t("Agenten {0} är borttagen – även agentens telegram, stjärnor och märken.", name),
	})
}

// handleAdminRename byter en agents agentnamn. Sessioner, telegram och
// framsteg hänger på user-ID, så bytet slår igenom direkt – även i den
// agentens egna öppna flikar (namnet läses från databasen vid varje anrop).
func (s *Server) handleAdminRename(w http.ResponseWriter, r *http.Request) {
	if err := r.ParseForm(); err != nil || !csrfCookieMatches(r, r.PostFormValue("csrf")) {
		s.httpError(w, "ogiltig säkerhetstoken", http.StatusForbidden)
		return
	}
	name := trimName(r.PostFormValue("username"))
	newName := trimName(r.PostFormValue("newname"))
	if err := auth.ValidateUsername(newName); err != nil {
		s.adminRedirectFlash(w, r, adminFlashMsg{Kind: "error", Text: s.t(err.Error()), Agent: name})
		return
	}
	if newName == name {
		s.adminRedirectFlash(w, r, adminFlashMsg{Kind: "error", Text: s.t("Det nya namnet är samma som det gamla."), Agent: name})
		return
	}
	if err := db.RenameUser(s.db, name, newName); err != nil {
		msg := s.t("Kunde inte byta namn: {0}", s.t(err.Error()))
		switch err {
		case db.ErrNotFound:
			msg = s.t("Det finns ingen agent med det namnet.")
		case db.ErrTaken:
			msg = s.t("Agentnamnet {0} är redan upptaget.", newName)
		}
		s.adminRedirectFlash(w, r, adminFlashMsg{Kind: "error", Text: msg, Agent: name})
		return
	}
	s.adminRedirectFlash(w, r, adminFlashMsg{
		Kind: "ok", Agent: newName,
		Text: s.t("Agenten {0} heter nu {1}. Sessioner, telegram och framsteg följer med.", name, newName),
	})
}

// handleAdminDisplayName sätter namnet andra ser. Inloggningen ändras inte.
func (s *Server) handleAdminDisplayName(w http.ResponseWriter, r *http.Request) {
	if err := r.ParseForm(); err != nil || !csrfCookieMatches(r, r.PostFormValue("csrf")) {
		s.httpError(w, "ogiltig säkerhetstoken", http.StatusForbidden)
		return
	}
	name := trimName(r.PostFormValue("username"))
	display, err := auth.CleanDisplayName(r.PostFormValue("display"))
	if err == nil {
		err = db.SetDisplayName(s.db, name, display)
	}
	if err != nil {
		msg := s.t("Kunde inte spara visningsnamnet: {0}", s.t(err.Error()))
		switch err {
		case db.ErrNotFound:
			msg = s.t("Det finns ingen agent med det namnet.")
		case db.ErrTaken:
			msg = s.t("Namnet {0} används redan av en annan agent.", display)
		}
		s.adminRedirectFlash(w, r, adminFlashMsg{Kind: "error", Text: msg, Agent: name})
		return
	}
	text := s.t("Agenten {0} visas nu med sitt agentnamn.", name)
	if display != "" {
		text = s.t("Agenten {0} visas nu som {1}. Inloggningen är oförändrad.", name, display)
	}
	s.adminRedirectFlash(w, r, adminFlashMsg{Kind: "ok", Agent: name, Text: text})
}

// adminRedirectFlash lagrar ett engångsmeddelande och skickar till /admin.
func (s *Server) adminRedirectFlash(w http.ResponseWriter, r *http.Request, msg adminFlashMsg) {
	http.Redirect(w, r, "/admin?msg="+admin.putFlash(msg), http.StatusSeeOther)
}

// handleAdminCreate skapar en agent. Tomt lösenord -> slumpas och visas en
// gång; annars används det vuxenvalda (t.ex. "dino123").
func (s *Server) handleAdminCreate(w http.ResponseWriter, r *http.Request) {
	if !s.adminEnabled() {
		http.NotFound(w, r)
		return
	}
	if err := r.ParseForm(); err != nil || !csrfCookieMatches(r, r.PostFormValue("csrf")) {
		s.httpError(w, "ogiltig säkerhetstoken", http.StatusForbidden)
		return
	}
	name := trimName(r.PostFormValue("username"))
	password := r.PostFormValue("password")
	generated := false
	if err := auth.ValidateUsername(name); err != nil {
		s.adminRedirectFlash(w, r, adminFlashMsg{Kind: "error", Text: s.t(err.Error()), Agent: name})
		return
	}
	display, err := auth.CleanDisplayName(r.PostFormValue("display"))
	if err != nil {
		s.adminRedirectFlash(w, r, adminFlashMsg{Kind: "error", Text: s.t(err.Error()), Agent: name})
		return
	}
	if password == "" {
		password, generated = randomPassword(), true
	}
	if err := auth.ValidatePassword(password); err != nil {
		s.adminRedirectFlash(w, r, adminFlashMsg{Kind: "error", Text: s.t(err.Error()), Agent: name})
		return
	}
	hash, err := auth.HashPassword(password)
	if err != nil {
		s.httpError(w, "internt fel", http.StatusInternalServerError)
		return
	}
	if _, err := db.CreateUser(s.db, name, hash); err != nil {
		msg := s.t("Kunde inte skapa kontot: {0}", s.t(err.Error()))
		if err == db.ErrTaken {
			msg = s.t("Agentnamnet {0} är redan upptaget.", name)
		}
		s.adminRedirectFlash(w, r, adminFlashMsg{Kind: "error", Text: msg, Agent: name})
		return
	}
	text := s.t("Agenten {0} är skapad och kan logga in.", name)
	if display != "" {
		if err := db.SetDisplayName(s.db, name, display); err != nil {
			text += " " + s.t("Visningsnamnet kunde inte sparas: {0}.", s.t(err.Error()))
		}
	}
	s.adminRedirectFlash(w, r, adminFlashMsg{
		Kind: "ok", Agent: name, Password: password, ShowPW: generated, Text: text,
	})
}

// handleAdminPassword byter en agents lösenord (till något barnvänligt).
// Tomt fält -> slumpas och visas en gång.
func (s *Server) handleAdminPassword(w http.ResponseWriter, r *http.Request) {
	if !s.adminEnabled() {
		http.NotFound(w, r)
		return
	}
	if err := r.ParseForm(); err != nil || !csrfCookieMatches(r, r.PostFormValue("csrf")) {
		s.httpError(w, "ogiltig säkerhetstoken", http.StatusForbidden)
		return
	}
	name := trimName(r.PostFormValue("username"))
	password := r.PostFormValue("password")
	generated := false
	if password == "" {
		password, generated = randomPassword(), true
	}
	if err := auth.ValidatePassword(password); err != nil {
		s.adminRedirectFlash(w, r, adminFlashMsg{Kind: "error", Text: s.t(err.Error()), Agent: name})
		return
	}
	hash, err := auth.HashPassword(password)
	if err != nil {
		s.httpError(w, "internt fel", http.StatusInternalServerError)
		return
	}
	if err := db.UpdatePassword(s.db, name, hash); err != nil {
		msg := s.t("Kunde inte byta lösenord: {0}", s.t(err.Error()))
		if err == db.ErrNotFound {
			msg = s.t("Det finns ingen agent med det namnet.")
		}
		s.adminRedirectFlash(w, r, adminFlashMsg{Kind: "error", Text: msg, Agent: name})
		return
	}
	s.adminRedirectFlash(w, r, adminFlashMsg{
		Kind: "ok", Agent: name, Password: password, ShowPW: generated,
		Text: s.t("Nytt lösenord satt för {0}.", name),
	})
}
