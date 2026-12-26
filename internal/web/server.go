package web

import (
	"database/sql"
	"fmt"
	"html/template"
	"io"
	"io/fs"
	"log"
	"mime"
	"net/http"
	"os"
	"strings"
	"time"

	"hemligatelegrafen/internal/auth"
	"hemligatelegrafen/internal/config"
	"hemligatelegrafen/internal/morse"
	"hemligatelegrafen/lang"
	"hemligatelegrafen/themes"
	webassets "hemligatelegrafen/web"
)

// Server innehåller allt som hantrarna behöver.
type Server struct {
	db        *sql.DB
	cfg       config.Config
	morse     *morse.PublicConfig
	lang      *lang.Language
	theme     *themes.Theme
	assets    map[string][]byte // filer som språket eller temat byter ut (assets.go)
	tpl       map[string]*template.Template
	logger    *log.Logger
	adminHash string // bcrypt av HT_ADMIN_PASSWORD (tom = /admin avstängd)
}

var pageNames = []string{"login", "home", "training", "radio", "inbox", "telegram", "secret", "crack", "admin", "adminlogin", "offline", "mod"}

// New skapar servern och parsar alla templates en gång (embedded FS är
// oföränderlig, så cachning är säker).
func New(database *sql.DB, cfg config.Config, mc *morse.PublicConfig) (*Server, error) {
	// Manifest-filer (.webmanifest) ska serveras med rätt innehållstyp
	// från /static (Go känner inte till filändelsen från grunden).
	mime.AddExtensionType(".webmanifest", "application/manifest+json")

	language, err := lang.Load(cfg.Lang)
	if err != nil {
		return nil, fmt.Errorf("HT_LANG: %w", err)
	}
	theme, err := themes.Load(cfg.Theme)
	if err != nil {
		return nil, fmt.Errorf("HT_THEME: %w", err)
	}
	s := &Server{
		db:     database,
		cfg:    cfg,
		lang:   language,
		theme:  theme,
		morse:  mc.Translate(func(text string) string { return language.T(text) }),
		tpl:    map[string]*template.Template{},
		logger: log.New(os.Stdout, "", 0),
	}
	if err := s.buildAssets(); err != nil {
		return nil, err
	}
	// /admin låses av HT_ADMIN_PASSWORD. För kort lösenord = avstängt.
	if p := cfg.AdminPassword; p != "" {
		if !adminPasswordOK(p) {
			s.logger.Printf("HT_ADMIN_PASSWORD är satt men för kort (minst %d tecken) – /admin är avstängd.", adminPWMinLength)
		} else {
			hash, err := auth.HashPassword(p)
			if err != nil {
				return nil, fmt.Errorf("admin-lösenord: %w", err)
			}
			s.adminHash = hash
		}
	}
	sub, err := fs.Sub(webassets.FS, "templates")
	if err != nil {
		return nil, err
	}
	for _, p := range pageNames {
		t := template.New(p).Funcs(s.funcMap())
		t, err := t.ParseFS(sub, "layout.html", "partials/*.html", p+".html")
		if err != nil {
			return nil, fmt.Errorf("parsa templates för %s: %w", p, err)
		}
		s.tpl[p] = t
	}
	return s, nil
}

// handleServiceWorker serverar tjänstearbetaren från roten (i stället
// för /static) så att dess scope täcker hela appen, och med no-cache
// så uppdateringar plockas vid nästa sidladdning.
func (s *Server) handleServiceWorker(w http.ResponseWriter, r *http.Request) {
	f, err := webassets.FS.Open("static/sw.js")
	if err != nil {
		http.NotFound(w, r)
		return
	}
	defer f.Close()
	w.Header().Set("Content-Type", "text/javascript; charset=utf-8")
	w.Header().Set("Cache-Control", "no-cache")
	_, _ = io.Copy(w, f)
}

// Routes bygger hela route-trädet med middleware.
func (s *Server) Routes() http.Handler {
	mux := http.NewServeMux()

	staticSub, err := fs.Sub(webassets.FS, "static")
	if err != nil {
		panic(err) // inbäddat FS, kan inte misslyckas i praktiken
	}
	staticHandler := http.StripPrefix("/static/", s.handleStatic(http.FileServer(http.FS(staticSub))))
	mux.Handle("GET /static/", staticCacheHeaders(staticHandler))

	mux.HandleFunc("GET /{$}", s.handleRoot)
	mux.HandleFunc("GET /login", s.handleLoginPage)
	mux.HandleFunc("POST /login", s.handleLoginSubmit)
	mux.HandleFunc("POST /logout", s.handleLogout)
	// Tjänstearbetaren måste ligga i roten för att få scope över hela
	// appen (offline-läget), och offline-sidan är fallback för navigering.
	mux.HandleFunc("GET /sw.js", s.handleServiceWorker)
	mux.HandleFunc("GET /offline", s.handleOfflinePage)

	// Gästläget: publika sidor utan konto, inget sparas på servern.
	for _, p := range guestPaths() {
		if strings.HasSuffix(p, "/") {
			p += "{$}"
		}
		mux.HandleFunc("GET "+p, s.handleGuest)
	}

	mux.HandleFunc("GET /hem", s.pageGuard(s.handleHome))
	mux.HandleFunc("GET /trana", s.pageGuard(s.handleTraining))
	mux.HandleFunc("GET /radio", s.pageGuard(s.handleRadio))
	mux.HandleFunc("GET /radio/hemlig", s.pageGuard(s.handleSecretRadio))
	mux.HandleFunc("GET /inkorg", s.pageGuard(s.handleInbox))
	mux.HandleFunc("GET /inkorg/{id}", s.pageGuard(s.handleTelegram))

	mux.HandleFunc("GET /inkorg/{id}/knack", s.pageGuard(s.handleCrack))

	mux.HandleFunc("GET /api/config", s.apiGuard(s.handleGetConfig))
	mux.HandleFunc("GET /api/progress", s.apiGuard(s.handleGetProgress))
	mux.HandleFunc("GET /api/inbox/unread", s.apiGuard(s.handleUnread))
	mux.HandleFunc("POST /api/settings/difficulty", s.apiGuardCSRF(s.handleSetDifficulty))
	mux.HandleFunc("POST /api/settings/avatar", s.apiGuardCSRF(s.handleSetAvatar))
	mux.HandleFunc("POST /api/training/complete", s.apiGuardCSRF(s.handleTrainingComplete))
	mux.HandleFunc("POST /api/messages", s.apiGuardCSRF(s.handleSendMessage))
	mux.HandleFunc("POST /api/messages/{id}/guess", s.apiGuardCSRF(s.handleGuess))
	mux.HandleFunc("POST /api/messages/{id}/decode", s.apiGuardCSRF(s.handleDecode))
	mux.HandleFunc("POST /api/messages/{id}/solve", s.apiGuardCSRF(s.handleSolve))
	mux.HandleFunc("POST /api/messages/{id}/hint", s.apiGuardCSRF(s.handleHint))

	// Vuxen-centralen: låst av HT_ADMIN_PASSWORD (annars 404 på allt /admin).
	mux.HandleFunc("GET /admin", s.adminGuard(s.handleAdmin))
	mux.HandleFunc("GET /admin/login", s.handleAdminLoginPage)
	mux.HandleFunc("POST /admin/login", s.handleAdminLoginPost)
	mux.HandleFunc("POST /admin/logout", s.adminGuard(s.handleAdminLogout))
	mux.HandleFunc("POST /admin/agents/create", s.adminGuard(s.handleAdminCreate))
	mux.HandleFunc("POST /admin/agents/password", s.adminGuard(s.handleAdminPassword))
	mux.HandleFunc("POST /admin/agents/delete", s.adminGuard(s.handleAdminDelete))
	mux.HandleFunc("POST /admin/agents/moderator", s.adminGuard(s.handleAdminModerator))
	mux.HandleFunc("POST /admin/agents/rename", s.adminGuard(s.handleAdminRename))
	mux.HandleFunc("POST /admin/agents/display", s.adminGuard(s.handleAdminDisplayName))
	mux.HandleFunc("POST /admin/filter/add", s.adminGuard(s.handleAdminFilterAdd))
	mux.HandleFunc("POST /admin/filter/remove", s.adminGuard(s.handleAdminFilterRemove))

	// Telegraf-tillsyn (/mod): admin eller utsedd moderator – alla andra
	// får 404, så att barnen aldrig ens ser att sidan finns.
	mux.HandleFunc("GET /mod", s.modGuard(s.handleMod))
	mux.HandleFunc("POST /mod/remove", s.modGuard(s.handleModRemove))
	mux.HandleFunc("POST /mod/reassign", s.modGuard(s.handleModReassign))
	mux.HandleFunc("POST /mod/mute", s.modGuard(s.handleModMute))
	mux.HandleFunc("POST /mod/filter/add", s.modGuard(s.handleModFilterAdd))
	mux.HandleFunc("POST /mod/filter/remove", s.modGuard(s.handleModFilterRemove))

	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		http.NotFound(w, r)
	})

	return secureHeaders(requestLogger(s.logger, mux))
}

// sess är den inloggade agenten för ett anrop.
type sess struct {
	UserID     int64
	Username   string
	Difficulty string
	CSRF       string
}

const (
	sessionCookie = "ht_session"
	csrfCookie    = "ht_csrf"
	sessionTTL    = 30 * 24 * time.Hour
)
