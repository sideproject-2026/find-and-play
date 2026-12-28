// Command api runs the Find and Play API and its database tasks.
//
//	api serve            start the HTTP server (default)
//	api migrate          apply pending migrations
//	api seed <file.csv>  load sample venues (refused in production)
package main

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/clerk/clerk-sdk-go/v2"
	"github.com/clerk/clerk-sdk-go/v2/user"

	"github.com/sideproject-2026/find-and-play/apps/api/internal/auth"
	"github.com/sideproject-2026/find-and-play/apps/api/internal/bookings"
	"github.com/sideproject-2026/find-and-play/apps/api/internal/config"
	"github.com/sideproject-2026/find-and-play/apps/api/internal/db"
	"github.com/sideproject-2026/find-and-play/apps/api/internal/players"
	"github.com/sideproject-2026/find-and-play/apps/api/internal/seed"
	"github.com/sideproject-2026/find-and-play/apps/api/internal/venues"
	"github.com/sideproject-2026/find-and-play/apps/api/internal/web"
)

func main() {
	slog.SetDefault(slog.New(slog.NewJSONHandler(os.Stdout, nil)))
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	if err := run(ctx, os.Args[1:]); err != nil {
		slog.Error("exit", "err", err)
		os.Exit(1)
	}
}

func run(ctx context.Context, args []string) error {
	command := "serve"
	if len(args) > 0 {
		command = args[0]
	}
	cfg, err := config.Load()
	if err != nil {
		return err
	}
	if command == "seed" && cfg.Env == "production" {
		return errors.New("seed is for local and staging only")
	}
	pool, err := db.Open(ctx, cfg.DatabaseURL)
	if err != nil {
		return err
	}
	defer pool.Close()

	switch command {
	case "serve":
		return serve(ctx, cfg, pool)
	case "migrate":
		applied, err := db.Migrate(ctx, pool)
		slog.Info("migrate", "applied", applied)
		return err
	case "seed":
		if len(args) != 2 {
			return errors.New("usage: api seed <file.csv>")
		}
		f, err := os.Open(args[1])
		if err != nil {
			return err
		}
		defer f.Close()
		n, err := seed.Load(ctx, pool, f)
		if err != nil {
			return err
		}
		slog.Info("seed", "venues", n)
		return nil
	default:
		return fmt.Errorf("unknown command %q, use serve, migrate or seed", command)
	}
}

// clerkConfig returns nil when there is no key, which only a local API allows.
func clerkConfig(cfg config.Config) *clerk.ClientConfig {
	if cfg.ClerkSecretKey == "" {
		return nil
	}
	return &clerk.ClientConfig{BackendConfig: clerk.BackendConfig{Key: &cfg.ClerkSecretKey}}
}

func routes(pool *sql.DB, clerkCfg *clerk.ClientConfig, webOrigin string) http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /v1/health", func(w http.ResponseWriter, r *http.Request) {
		ctx, cancel := context.WithTimeout(r.Context(), 2*time.Second)
		defer cancel()
		if err := pool.PingContext(ctx); err != nil {
			web.Error(w, http.StatusServiceUnavailable, "database_unavailable", "The database is not reachable.")
			return
		}
		web.JSON(w, http.StatusOK, map[string]string{"status": "ok"})
	})
	venueStore := venues.NewStore(pool)
	venues.NewHandler(venueStore).Register(mux)
	if clerkCfg != nil {
		requireAuth := auth.Require(clerkCfg, webOrigin)
		accounts := players.NewHandler(players.NewStore(pool), user.NewClient(clerkCfg))
		accounts.Register(mux, requireAuth)
		bookings.NewHandler(bookings.NewStore(pool, venueStore), accounts.Sync).Register(mux, requireAuth)
	} else {
		off := func(w http.ResponseWriter, _ *http.Request) {
			web.Error(w, http.StatusServiceUnavailable, "sign_in_unavailable", "Accounts are not set up on this server.")
		}
		for _, path := range []string{"/v1/me", "/v1/me/", "/v1/bookings", "/v1/bookings/"} {
			mux.HandleFunc(path, off)
		}
	}
	return web.Middleware(mux)
}

func serve(ctx context.Context, cfg config.Config, pool *sql.DB) error {
	if cfg.ClerkSecretKey == "" {
		slog.Warn("CLERK_SECRET_KEY is not set, so accounts are switched off")
	}
	srv := &http.Server{
		Addr:              ":" + cfg.Port,
		Handler:           routes(pool, clerkConfig(cfg), cfg.WebOrigin),
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       15 * time.Second,
		WriteTimeout:      30 * time.Second,
		IdleTimeout:       60 * time.Second,
	}
	failed := make(chan error, 1)
	go func() { failed <- srv.ListenAndServe() }()
	slog.Info("listening", "port", cfg.Port, "env", cfg.Env)

	select {
	case err := <-failed:
		return err
	case <-ctx.Done():
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		return srv.Shutdown(shutdownCtx)
	}
}
