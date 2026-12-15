// Package logging builds the application's structured logger.
//
// Layer: infrastructure (shared). Creating the logger in one place guarantees
// every package writes logs in the same format. The logger is created once in
// main and passed to the packages that need it; nothing uses a global logger.
package logging

import (
	"io"
	"log/slog"
)

// New returns a logger that writes one JSON object per line to w, dropping
// messages below level.
//
// JSON is used because log tools (docker logs, Loki, grep with jq) can filter
// on its fields, e.g. every request for one school or every error.
func New(w io.Writer, level slog.Level) *slog.Logger {
	handler := slog.NewJSONHandler(w, &slog.HandlerOptions{Level: level})
	return slog.New(handler)
}
