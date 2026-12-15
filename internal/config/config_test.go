package config

import (
	"log/slog"
	"strings"
	"testing"
	"time"
)

// fakeEnv returns a getenv function backed by a map, so tests control exactly
// which variables are "set".
func fakeEnv(vars map[string]string) func(string) string {
	return func(key string) string { return vars[key] }
}

func TestLoad(t *testing.T) {
	// Each case describes one environment and what Load should do with it.
	// Adding a new scenario means adding one entry here.
	tests := []struct {
		name    string
		env     map[string]string
		want    Config
		wantErr string // substring expected in the error; empty means no error
	}{
		{
			name: "defaults applied when only required vars set",
			env:  map[string]string{"DATABASE_URL": "postgres://x"},
			want: Config{
				HTTPAddr:         ":8080",
				DatabaseURL:      "postgres://x",
				DatabaseMaxConns: 10,
				LogLevel:         slog.LevelInfo,
				ShutdownTimeout:  10 * time.Second,
			},
		},
		{
			name: "all vars overridden",
			env: map[string]string{
				"HTTP_ADDR":          ":9000",
				"DATABASE_URL":       "postgres://y",
				"DATABASE_MAX_CONNS": "4",
				"LOG_LEVEL":          "DEBUG",
				"SHUTDOWN_TIMEOUT":   "3s",
			},
			want: Config{
				HTTPAddr:         ":9000",
				DatabaseURL:      "postgres://y",
				DatabaseMaxConns: 4,
				LogLevel:         slog.LevelDebug,
				ShutdownTimeout:  3 * time.Second,
			},
		},
		{
			name:    "missing database url",
			env:     map[string]string{},
			wantErr: "DATABASE_URL is required",
		},
		{
			name:    "bad max conns",
			env:     map[string]string{"DATABASE_URL": "postgres://x", "DATABASE_MAX_CONNS": "zero"},
			wantErr: "DATABASE_MAX_CONNS",
		},
		{
			name:    "bad log level",
			env:     map[string]string{"DATABASE_URL": "postgres://x", "LOG_LEVEL": "loud"},
			wantErr: "LOG_LEVEL",
		},
		{
			name:    "bad shutdown timeout",
			env:     map[string]string{"DATABASE_URL": "postgres://x", "SHUTDOWN_TIMEOUT": "soon"},
			wantErr: "SHUTDOWN_TIMEOUT",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, err := Load(fakeEnv(tc.env))

			if tc.wantErr != "" {
				if err == nil || !strings.Contains(err.Error(), tc.wantErr) {
					t.Fatalf("Load() error = %v, want error containing %q", err, tc.wantErr)
				}
				return
			}
			if err != nil {
				t.Fatalf("Load() unexpected error: %v", err)
			}
			if got != tc.want {
				t.Errorf("Load() = %+v, want %+v", got, tc.want)
			}
		})
	}
}

func TestLoadAdmin(t *testing.T) {
	cfg, err := LoadAdmin(fakeEnv(map[string]string{"ADMIN_DATABASE_URL": "postgres://admin", "LOG_LEVEL": "warn"}))
	if err != nil {
		t.Fatalf("LoadAdmin() unexpected error: %v", err)
	}
	want := AdminConfig{AdminDatabaseURL: "postgres://admin", LogLevel: slog.LevelWarn}
	if cfg != want {
		t.Errorf("LoadAdmin() = %+v, want %+v", cfg, want)
	}

	if _, err := LoadAdmin(fakeEnv(nil)); err == nil || !strings.Contains(err.Error(), "ADMIN_DATABASE_URL") {
		t.Errorf("LoadAdmin() with no URL: error = %v, want one mentioning ADMIN_DATABASE_URL", err)
	}
}

func TestLoadReportsAllProblemsAtOnce(t *testing.T) {
	_, err := Load(fakeEnv(map[string]string{"LOG_LEVEL": "loud"}))
	if err == nil {
		t.Fatal("Load() expected an error")
	}
	for _, want := range []string{"DATABASE_URL", "LOG_LEVEL"} {
		if !strings.Contains(err.Error(), want) {
			t.Errorf("error %q should mention %s", err, want)
		}
	}
}
