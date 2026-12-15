// Package config loads and validates application settings.
//
// Layer: configuration. All settings come from environment variables so the
// same binary runs unchanged in development, Docker, and production. No other
// package reads environment variables directly; they receive a Config value
// instead. This keeps every setting discoverable in one file.
package config

import (
	"errors"
	"fmt"
	"log/slog"
	"strings"
	"time"
)

// Config holds every setting the application needs to start.
type Config struct {
	// HTTPAddr is the address the web server listens on, e.g. ":8080".
	HTTPAddr string

	// DatabaseURL is the PostgreSQL connection string for the school_app
	// role, e.g. "postgres://school_app:pass@db:5432/school?sslmode=disable".
	// It must not be the admin role, or row-level security is bypassed.
	DatabaseURL string

	// DatabaseMaxConns caps open database connections. Each connection costs
	// memory on both the app and the database server, so keep it modest.
	DatabaseMaxConns int32

	// LogLevel controls which log messages are written (debug, info, warn, error).
	LogLevel slog.Level

	// ShutdownTimeout is how long in-flight requests get to finish after the
	// app receives a stop signal, before it exits anyway.
	ShutdownTimeout time.Duration
}

// Defaults used when an optional environment variable is not set.
const (
	defaultHTTPAddr         = ":8080"
	defaultDatabaseMaxConns = 10
	defaultLogLevel         = "info"
	defaultShutdownTimeout  = 10 * time.Second
)

// Load builds a Config from environment variables.
//
// getenv is the function used to read each variable. Production code passes
// os.Getenv; tests pass a fake so they never depend on the real environment.
//
// Variables read:
//
//	HTTP_ADDR            optional, default ":8080"
//	DATABASE_URL         required
//	DATABASE_MAX_CONNS   optional, default 10
//	LOG_LEVEL            optional, one of debug|info|warn|error, default info
//	SHUTDOWN_TIMEOUT     optional, Go duration such as "10s", default 10s
//
// It returns an error listing every invalid or missing variable at once, so
// a misconfigured deployment can be fixed in one pass instead of one error at
// a time.
func Load(getenv func(string) string) (Config, error) {
	cfg := Config{
		HTTPAddr:         valueOr(getenv("HTTP_ADDR"), defaultHTTPAddr),
		DatabaseURL:      getenv("DATABASE_URL"),
		DatabaseMaxConns: defaultDatabaseMaxConns,
		ShutdownTimeout:  defaultShutdownTimeout,
	}

	// Collect all problems rather than stopping at the first one.
	var problems []error

	if cfg.DatabaseURL == "" {
		problems = append(problems, errors.New("DATABASE_URL is required"))
	}

	if raw := getenv("DATABASE_MAX_CONNS"); raw != "" {
		var n int32
		if _, err := fmt.Sscanf(raw, "%d", &n); err != nil || n < 1 {
			problems = append(problems, fmt.Errorf("DATABASE_MAX_CONNS must be a positive integer, got %q", raw))
		} else {
			cfg.DatabaseMaxConns = n
		}
	}

	level, err := parseLogLevel(valueOr(getenv("LOG_LEVEL"), defaultLogLevel))
	if err != nil {
		problems = append(problems, err)
	}
	cfg.LogLevel = level

	if raw := getenv("SHUTDOWN_TIMEOUT"); raw != "" {
		d, err := time.ParseDuration(raw)
		if err != nil || d <= 0 {
			problems = append(problems, fmt.Errorf("SHUTDOWN_TIMEOUT must be a positive duration like \"10s\", got %q", raw))
		} else {
			cfg.ShutdownTimeout = d
		}
	}

	if len(problems) > 0 {
		return Config{}, fmt.Errorf("invalid configuration: %w", errors.Join(problems...))
	}
	return cfg, nil
}

// AdminConfig holds the settings for administrator commands (migrations,
// onboarding schools). These use a separate, more powerful database role than
// the web server, so they have their own configuration.
type AdminConfig struct {
	// AdminDatabaseURL connects as the admin role, which owns the tables and
	// bypasses row-level security. Never give this URL to the web server.
	AdminDatabaseURL string

	// LogLevel controls which log messages are written.
	LogLevel slog.Level
}

// LoadAdmin builds an AdminConfig from environment variables.
//
// Variables read:
//
//	ADMIN_DATABASE_URL   required
//	LOG_LEVEL            optional, one of debug|info|warn|error, default info
func LoadAdmin(getenv func(string) string) (AdminConfig, error) {
	cfg := AdminConfig{AdminDatabaseURL: getenv("ADMIN_DATABASE_URL")}

	var problems []error
	if cfg.AdminDatabaseURL == "" {
		problems = append(problems, errors.New("ADMIN_DATABASE_URL is required"))
	}

	level, err := parseLogLevel(valueOr(getenv("LOG_LEVEL"), defaultLogLevel))
	if err != nil {
		problems = append(problems, err)
	}
	cfg.LogLevel = level

	if len(problems) > 0 {
		return AdminConfig{}, fmt.Errorf("invalid configuration: %w", errors.Join(problems...))
	}
	return cfg, nil
}

// parseLogLevel converts a level name (case-insensitive) into an slog.Level.
func parseLogLevel(name string) (slog.Level, error) {
	switch strings.ToLower(name) {
	case "debug":
		return slog.LevelDebug, nil
	case "info":
		return slog.LevelInfo, nil
	case "warn":
		return slog.LevelWarn, nil
	case "error":
		return slog.LevelError, nil
	default:
		return slog.LevelInfo, fmt.Errorf("LOG_LEVEL must be one of debug|info|warn|error, got %q", name)
	}
}

// valueOr returns value, or fallback when value is empty.
func valueOr(value, fallback string) string {
	if value == "" {
		return fallback
	}
	return value
}
