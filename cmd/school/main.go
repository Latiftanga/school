// Command school runs the School Management System web server.
//
// This file only wires the application together: it loads configuration,
// creates the logger and database connection, builds the HTTP handler, and
// runs the server until it receives a stop signal. It contains no business
// logic; follow the calls into internal/ to find that.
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
	"github.com/Latiftanga/school/internal/logging"
	"github.com/Latiftanga/school/internal/storage"
	"github.com/Latiftanga/school/internal/web"
)

// databaseConnectTimeout bounds how long startup waits for PostgreSQL.
const databaseConnectTimeout = 10 * time.Second

func main() {
	// All real work happens in run, which returns an error instead of
	// exiting. That keeps a single exit point here and lets deferred cleanup
	// (closing the database) run before the process ends.
	if err := run(); err != nil {
		fmt.Fprintf(os.Stderr, "school: %v\n", err)
		os.Exit(1)
	}
}

// run starts the application and blocks until it shuts down.
func run() error {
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

	server := &http.Server{
		Addr:    cfg.HTTPAddr,
		Handler: web.NewHandler(web.Dependencies{Logger: logger, Database: db}),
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
