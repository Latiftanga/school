package web

import (
	"log/slog"
	"net/http"
	"time"
)

// logRequests is middleware: it wraps next and writes one log line per
// request with its method, path, response status, and duration.
//
// When debugging, this log is usually the first place to look: it shows what
// was requested, whether it failed, and how long it took.
func logRequests(logger *slog.Logger, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		recorder := &statusRecorder{ResponseWriter: w, status: http.StatusOK}

		next.ServeHTTP(recorder, r)

		logger.InfoContext(r.Context(), "request",
			slog.String("method", r.Method),
			slog.String("path", r.URL.Path),
			slog.Int("status", recorder.status),
			// Milliseconds, because slog's JSON output writes a Duration as raw
			// nanoseconds (e.g. 409841), which is hard to read at a glance.
			slog.Float64("duration_ms", float64(time.Since(start).Microseconds())/1000),
		)
	})
}

// statusRecorder wraps http.ResponseWriter to remember the status code the
// handler sent, because the standard ResponseWriter does not expose it.
// If the handler never calls WriteHeader, the status is 200, which is the
// value it starts with.
type statusRecorder struct {
	http.ResponseWriter
	status int
}

// WriteHeader records the status code, then passes it on unchanged.
func (r *statusRecorder) WriteHeader(status int) {
	r.status = status
	r.ResponseWriter.WriteHeader(status)
}
