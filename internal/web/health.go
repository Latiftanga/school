package web

import (
	"context"
	"log/slog"
	"net/http"
	"time"
)

// healthCheckTimeout bounds how long the health check waits for the
// database, so a hung database makes the check fail instead of hang.
const healthCheckTimeout = 2 * time.Second

// healthHandler responds to GET /healthz.
//
// It returns 200 "ok" when the database answers, and 503 "database
// unavailable" otherwise. Docker and load balancers call this endpoint to
// decide whether the app is ready to receive traffic.
//
// The underlying error is logged, not sent to the client, because it can
// contain internal details such as host names.
func healthHandler(logger *slog.Logger, db HealthChecker) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ctx, cancel := context.WithTimeout(r.Context(), healthCheckTimeout)
		defer cancel()

		if err := db.Ping(ctx); err != nil {
			logger.ErrorContext(ctx, "health check failed", slog.String("error", err.Error()))
			http.Error(w, "database unavailable", http.StatusServiceUnavailable)
			return
		}

		w.Header().Set("Content-Type", "text/plain; charset=utf-8")
		_, _ = w.Write([]byte("ok"))
	}
}
