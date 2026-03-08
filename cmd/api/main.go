package main

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/Krchnk/EM_go/internal/config"
	"github.com/Krchnk/EM_go/internal/db"
	"github.com/Krchnk/EM_go/internal/repository"
	"github.com/Krchnk/EM_go/internal/router"
)

// @title       Subscriptions API
// @version     1.0
// @description REST service for aggregating online subscription data.
// @host        localhost:8080
// @BasePath    /api/v1
func main() {
	// ── Config ──────────────────────────────────────────────────────────────
	cfg, err := config.Load()
	if err != nil {
		fmt.Fprintf(os.Stderr, "config: %v\n", err)
		os.Exit(1)
	}

	// ── Logger ──────────────────────────────────────────────────────────────
	log := slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{
		Level: cfg.LogLevel,
	}))
	slog.SetDefault(log)
	log.Info("starting subscriptions service", slog.String("port", cfg.AppPort))

	// ── Database ─────────────────────────────────────────────────────────────
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	pool, err := db.NewPool(ctx, cfg.DB.DSN())
	if err != nil {
		log.Error("db connect", slog.String("err", err.Error()))
		os.Exit(1)
	}
	defer pool.Close()

	// ── Migrations ───────────────────────────────────────────────────────────
	if err := db.RunMigrations(cfg.DB.MigrationsURL(), "migrations"); err != nil {
		log.Error("migrations", slog.String("err", err.Error()))
		os.Exit(1)
	}

	// ── HTTP server ──────────────────────────────────────────────────────────
	repo := repository.New(pool)
	r := router.New(repo, log)

	srv := &http.Server{
		Addr:         ":" + cfg.AppPort,
		Handler:      r,
		ReadTimeout:  15 * time.Second,
		WriteTimeout: 15 * time.Second,
		IdleTimeout:  60 * time.Second,
	}

	// Graceful shutdown
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)

	go func() {
		log.Info("http server listening", slog.String("addr", srv.Addr))
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			log.Error("http serve", slog.String("err", err.Error()))
			os.Exit(1)
		}
	}()

	<-quit
	log.Info("shutdown signal received")

	shutdownCtx, shutdownCancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer shutdownCancel()

	if err := srv.Shutdown(shutdownCtx); err != nil {
		log.Error("graceful shutdown failed", slog.String("err", err.Error()))
	} else {
		log.Info("server stopped gracefully")
	}
}
