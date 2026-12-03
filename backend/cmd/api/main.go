// Command api runs the AIQAS prototype HTTP API.
//
// Environment:
//
//	DATABASE_URL  PostgreSQL connection string (required)
//	ADDR          listen address, default :8080
//	DEMO_MODE     "true" seeds synthetic demo accounts and enables password-less demo login
package main

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"runtime"
	"syscall"
	"time"

	"github.com/StarwinM/aiqas-platform/backend/internal/api"
	"github.com/StarwinM/aiqas-platform/backend/internal/core"
	"github.com/StarwinM/aiqas-platform/backend/internal/db"
)

// Set at build time: -ldflags "-X main.version=... -X main.commit=... -X main.buildTime=..."
var (
	version   = "0.1.0-dev"
	commit    = "unknown"
	buildTime = "unknown"
)

func main() {
	log := slog.New(slog.NewJSONHandler(os.Stdout, nil))
	if err := run(log); err != nil {
		log.Error("fatal", "err", err)
		os.Exit(1)
	}
}

func run(log *slog.Logger) error {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	dbURL := os.Getenv("DATABASE_URL")
	if dbURL == "" {
		return errors.New("DATABASE_URL is required")
	}
	addr := os.Getenv("ADDR")
	if addr == "" {
		addr = ":8080"
	}
	demo := os.Getenv("DEMO_MODE") == "true"

	pool, err := db.Open(ctx, dbURL, 20)
	if err != nil {
		return err
	}
	defer pool.Close()

	if err := db.Migrate(ctx, pool); err != nil {
		return err
	}
	if demo {
		if err := db.SeedDemo(ctx, pool); err != nil {
			return err
		}
		log.Warn("DEMO_MODE is on: password-less login with synthetic accounts")
	}

	build := api.BuildInfo{Version: version, Commit: commit, BuildTime: buildTime, GoVersion: runtime.Version()}
	srv := &http.Server{
		Addr:              addr,
		Handler:           api.New(core.New(pool), build, demo, log),
		ReadHeaderTimeout: 5 * time.Second,
	}

	errCh := make(chan error, 1)
	go func() {
		log.Info("listening", "addr", addr, "version", version, "commit", commit)
		errCh <- srv.ListenAndServe()
	}()

	select {
	case err := <-errCh:
		return err
	case <-ctx.Done():
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		return srv.Shutdown(shutdownCtx)
	}
}
