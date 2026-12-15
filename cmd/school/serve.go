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

	"github.com/Latiftanga/school/internal/config"
	"github.com/Latiftanga/school/internal/domain"
	"github.com/Latiftanga/school/internal/logging"
	"github.com/Latiftanga/school/internal/storage"
	"github.com/Latiftanga/school/internal/web"
)

// databaseConnectTimeout bounds how long startup waits for PostgreSQL.
const databaseConnectTimeout = 10 * time.Second

// runServe starts the web server and blocks until it receives a stop signal
// (Ctrl+C or `docker stop`), then shuts down gracefully.
func runServe() error {
	cfg, err := config.Load(os.Getenv)
	if err != nil {
		return err
	}

	logger := logging.New(os.Stdout, cfg.LogLevel)

	// ctx is cancelled when the process receives Ctrl+C (SIGINT) or a stop
	// request from Docker (SIGTERM). That is the signal to shut down.
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	connectCtx, cancel := context.WithTimeout(ctx, databaseConnectTimeout)
	defer cancel()
	db, err := storage.Open(connectCtx, cfg.DatabaseURL, cfg.DatabaseMaxConns)
	if err != nil {
		return fmt.Errorf("opening database: %w", err)
	}
	defer db.Close()
	logger.Info("connected to database")

	// Build the layers: storage (db) -> domain services -> web handlers.
	handler, err := web.NewHandler(web.Dependencies{
		Logger:   logger,
		Database: db,
		Schools:  domain.NewSchoolService(db),
		Students: domain.NewStudentService(db, time.Now),
	})
	if err != nil {
		return err
	}

	server := &http.Server{
		Addr:    cfg.HTTPAddr,
		Handler: handler,
		// Timeouts protect the server from slow or stuck clients holding
		// connections (and memory) open indefinitely.
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       15 * time.Second,
		WriteTimeout:      30 * time.Second,
		IdleTimeout:       60 * time.Second,
		ErrorLog:          slog.NewLogLogger(logger.Handler(), slog.LevelError),
	}

	// Run the server in the background so this function can wait for either
	// a server failure or a shutdown signal, whichever happens first.
	serverErr := make(chan error, 1)
	go func() {
		logger.Info("http server listening", slog.String("addr", cfg.HTTPAddr))
		serverErr <- server.ListenAndServe()
	}()

	select {
	case err := <-serverErr:
		return fmt.Errorf("http server stopped: %w", err)
	case <-ctx.Done():
		logger.Info("shutdown signal received, finishing in-flight requests",
			slog.String("timeout", cfg.ShutdownTimeout.String()))
	}

	// Use a fresh context: ctx is already cancelled, and Shutdown needs time
	// to let active requests complete.
	shutdownCtx, cancelShutdown := context.WithTimeout(context.Background(), cfg.ShutdownTimeout)
	defer cancelShutdown()
	if err := server.Shutdown(shutdownCtx); err != nil && !errors.Is(err, http.ErrServerClosed) {
		return fmt.Errorf("shutting down http server: %w", err)
	}

	logger.Info("shutdown complete")
	return nil
}
