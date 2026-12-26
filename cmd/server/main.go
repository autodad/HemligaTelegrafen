// Hemliga Telegrafen – serverstart.
package main

import (
	"context"
	"errors"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"hemligatelegrafen/internal/config"
	"hemligatelegrafen/internal/db"
	"hemligatelegrafen/internal/morse"
	"hemligatelegrafen/internal/web"
	"hemligatelegrafen/lang"
)

func main() {
	cfg := config.Load()

	database, err := db.Open(cfg.DBPath)
	if err != nil {
		log.Fatalf("telegrafen: databas: %v", err)
	}
	defer database.Close()

	language, err := lang.Load(cfg.Lang)
	if err != nil {
		log.Fatalf("telegrafen: HT_LANG: %v", err)
	}
	if err := db.SeedLanguage(database, language.Code, language.Words, language.Filter); err != nil {
		log.Fatalf("telegrafen: ordlistor: %v", err)
	}
	srvCfg := morse.PublicFor(language.Letters, cfg.ExtraLetters)
	server, err := web.New(database, cfg, srvCfg)
	if err != nil {
		log.Fatalf("telegrafen: webb: %v", err)
	}

	httpServer := &http.Server{
		Addr:              cfg.Addr,
		Handler:           server.Routes(),
		ReadHeaderTimeout: 10 * time.Second,
		ReadTimeout:       30 * time.Second,
		WriteTimeout:      30 * time.Second,
		IdleTimeout:       60 * time.Second,
	}

	stop := make(chan os.Signal, 1)
	signal.Notify(stop, os.Interrupt, syscall.SIGTERM)
	go func() {
		<-stop
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		_ = httpServer.Shutdown(ctx)
	}()

	if cfg.SecureCookies {
		log.Printf("Hemliga Telegrafen lyssnar på %s (Secure-cookies på)", cfg.Addr)
	} else {
		log.Printf("Hemliga Telegrafen lyssnar på http://localhost%s", cfg.Addr)
	}
	if err := httpServer.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
		log.Fatalf("telegrafen: server: %v", err)
	}
	log.Printf("Radiorummet stängt. Ha det bra, agent!")
}
