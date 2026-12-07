// Command api runs the LunaPulse REST server.
package main

import (
	"context"
	"errors"
	"log/slog"
	"net"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"

	"lunapulse/server/internal/modules/advisor"
	"lunapulse/server/internal/modules/auth"
	"lunapulse/server/internal/modules/reminder"
	"lunapulse/server/internal/modules/tracking"
	"lunapulse/server/internal/platform/config"
	"lunapulse/server/internal/platform/database"
	"lunapulse/server/internal/platform/httpx"
)

func main() {
	if err := run(); err != nil {
		slog.Error("server stopped", "error", err)
		os.Exit(1)
	}
}

func run() error {
	cfg, err := config.Load()
	if err != nil {
		return err
	}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	db, err := database.Connect(ctx, cfg.DatabaseURL)
	if err != nil {
		return err
	}
	defer db.Close()
	if err := database.Migrate(ctx, db); err != nil {
		return err
	}

	service := tracking.NewService(db, advisor.New(cfg.GeminiAPIKey, cfg.GeminiAPIURL, cfg.GeminiModel), cfg.Location)

	r := chi.NewRouter()
	r.Use(middleware.RequestID, middleware.Recoverer, middleware.Timeout(30*time.Second))
	accounts := auth.NewService(auth.NewRepository(db))
	reminders := reminder.NewService(reminder.NewRepository(db), reminder.Config{
		PublicKey:  cfg.VAPIDPublicKey,
		PrivateKey: cfg.VAPIDPrivateKey,
		Subject:    cfg.VAPIDSubject,
		Location:   cfg.Location,
	})
	go reminders.Run(ctx)

	r.Route("/api", func(api chi.Router) {
		// For keep-awake pings and host health checks: no database, so Neon can sleep.
		api.Get("/live", func(w http.ResponseWriter, req *http.Request) {
			httpx.JSON(w, http.StatusOK, map[string]string{"status": "ok"})
		})
		api.Get("/health", func(w http.ResponseWriter, req *http.Request) {
			if err := db.Ping(req.Context()); err != nil {
				httpx.Internal(w, req, err)
				return
			}
			httpx.JSON(w, http.StatusOK, map[string]string{"status": "ok"})
		})
		api.Group(func(web chi.Router) {
			web.Use(httpx.RequireToken(cfg.APIAccessToken)) // optional web-to-API secret
			accounts.Routes(web)
			web.Group(func(private chi.Router) {
				private.Use(accounts.RequireSession)
				tracking.Routes(private, service, auth.UserID)
				reminder.Routes(private, reminders, auth.UserID)
			})
		})
	})

	host := cfg.Host
	if host == "" && cfg.APIAccessToken == "" {
		host = "127.0.0.1" // local development
	}
	server := &http.Server{
		Addr:              net.JoinHostPort(host, cfg.Port),
		Handler:           r,
		ReadHeaderTimeout: 10 * time.Second,
	}

	go func() {
		<-ctx.Done()
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		_ = server.Shutdown(shutdownCtx)
	}()

	slog.Info("LunaPulse API listening", "addr", server.Addr)
	if err := server.ListenAndServe(); !errors.Is(err, http.ErrServerClosed) {
		return err
	}
	return nil
}
