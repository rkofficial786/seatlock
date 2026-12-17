package main

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"sync/atomic"
	"syscall"
	"time"

	"github.com/rkofficial786/seatlock/internal/config"
	"github.com/rkofficial786/seatlock/internal/db"
	"github.com/rkofficial786/seatlock/internal/handlers"
	"github.com/rkofficial786/seatlock/internal/logger"
	"github.com/rkofficial786/seatlock/internal/middleware"
	"github.com/rkofficial786/seatlock/internal/routes"
	"github.com/rkofficial786/seatlock/internal/store"
)

var ready atomic.Bool

func main() {

	cfg, err := config.Load()
	if err != nil {
		slog.Error("Load env", "err", err)
		os.Exit(1)
	}
	log := logger.New(cfg.Env, cfg.LogLevel)
	slog.SetDefault(log)

	slog.Info("Config loaded", "port", cfg.Port)
	dbctx := context.Background()

	db_pool, err := db.NewPool(dbctx, cfg.DATABASE_URL)
	if err != nil {
		slog.Error("Database connection failed", "err", err)
		os.Exit(1)
	}

	venueStore := store.NewVenueStore(db_pool)
	VenueHandler := handlers.NewVenueHandler(venueStore)

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	errCh := make(chan error, 1)
	mux := http.NewServeMux()

	mux.HandleFunc("GET /{$}", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprintln(w, "hello from seatlock")
	})

	routes.RegisterVenues(mux, VenueHandler)

	mux.HandleFunc("GET /slow", func(w http.ResponseWriter, r *http.Request) {

		select {
		case <-time.After(10 * time.Second):
			fmt.Fprintln(w, "done")

		case <-r.Context().Done():
			err := r.Context().Err()
			slog.Warn("request timed out", "err", err)
			http.Error(w, "request timed out", http.StatusServiceUnavailable)
		}

	})

	mux.HandleFunc("GET /healthz", func(w http.ResponseWriter, r *http.Request) {

		fmt.Fprintln(w, "healthy")

	})

	mux.HandleFunc("GET /readyz", func(w http.ResponseWriter, r *http.Request) {
		isReady := ready.Load()

		newCtx, cancel := context.WithTimeout(r.Context(), 1*time.Second)
		defer cancel()

		if !isReady {
			http.Error(w, "Server not ready", http.StatusServiceUnavailable)
			return
		}

		err := db_pool.Ping(newCtx)
		if err != nil {
			slog.Error("readyz: db ping failed", "err", err)
			http.Error(w, "DB not ready", http.StatusServiceUnavailable)
			return
		}

		fmt.Fprintln(w, "Ready")

	})

	handler := middleware.RequestID(middleware.Logging(middleware.Timeout(5 * time.Second)(middleware.Recover(mux))))
	addr := fmt.Sprintf(":%d", cfg.Port)
	server := &http.Server{
		Addr:              addr,
		Handler:           handler,
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       10 * time.Second,
		WriteTimeout:      10 * time.Second,
		IdleTimeout:       60 * time.Second,
	}

	slog.Info("Server Starting", "addr", addr)
	ready.Store(true)

	go func() {
		err := server.ListenAndServe()
		errCh <- err

	}()

	select {
	case err := <-errCh:
		if err != nil && !errors.Is(err, http.ErrServerClosed) {
			slog.Error("server failed to start", "err", err)
			os.Exit(1)
		}
	case <-ctx.Done():
		slog.Info("Shutdown signal received")
		ready.Store(false)
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		err = server.Shutdown(shutdownCtx)

		if err != nil {
			slog.Error("graceful shutdown failed", "err", err)
		}
		slog.Info("Server Stopped")
		db_pool.Close()
	}

}
