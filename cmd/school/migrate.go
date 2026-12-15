package main

import (
	"context"
	"fmt"
	"log/slog"
	"os"
	"time"

	"github.com/Latiftanga/school/internal/config"
	"github.com/Latiftanga/school/internal/logging"
	"github.com/Latiftanga/school/internal/storage"
)

// migrateTimeout bounds a whole migration run, so a stuck lock or
// unreachable database fails instead of hanging a deployment forever.
const migrateTimeout = 5 * time.Minute

// runMigrate handles `school migrate up|down|status`, using the admin
// database connection from ADMIN_DATABASE_URL.
func runMigrate(args []string) error {
	if len(args) != 1 {
		return fmt.Errorf("usage: school migrate up|down|status")
	}

	cfg, err := config.LoadAdmin(os.Getenv)
	if err != nil {
		return err
	}
	logger := logging.New(os.Stdout, cfg.LogLevel)

	ctx, cancel := context.WithTimeout(context.Background(), migrateTimeout)
	defer cancel()

	migrator, err := storage.NewMigrator(cfg.AdminDatabaseURL)
	if err != nil {
		return err
	}
	defer migrator.Close()

	switch args[0] {
	case "up":
		applied, err := migrator.Up(ctx)
		if err != nil {
			return err
		}
		if len(applied) == 0 {
			logger.Info("database schema already up to date")
		}
		for _, file := range applied {
			logger.Info("applied migration", slog.String("file", file))
		}

	case "down":
		file, err := migrator.Down(ctx)
		if err != nil {
			return err
		}
		logger.Info("rolled back migration", slog.String("file", file))

	case "status":
		states, err := migrator.Status(ctx)
		if err != nil {
			return err
		}
		for _, s := range states {
			logger.Info("migration", slog.String("file", s.File), slog.Bool("applied", s.Applied))
		}

	default:
		return fmt.Errorf("unknown migrate action %q: want up, down, or status", args[0])
	}
	return nil
}
