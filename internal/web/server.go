// Package web is the HTTP interface of the application.
//
// Layer: interface / presentation. Handlers here decode requests, call the
// domain layer, and render the response (HTML pages, later with htmx). They
// contain no business rules and never query the database directly.
//
// The package is named "web" rather than "http" so it does not clash with
// the standard library's net/http package.
package web

import (
	"context"
	"log/slog"
	"net/http"
)

// HealthChecker reports whether a dependency the app needs is working.
// storage.DB satisfies it; tests use a fake.
//
// Declaring the interface here, where it is used, means this package does not
// depend on the storage package at all.
type HealthChecker interface {
	Ping(ctx context.Context) error
}

// Dependencies lists everything the HTTP layer needs. main builds these and
// passes them in; adding a new feature usually means adding a field here.
type Dependencies struct {
	Logger   *slog.Logger
	Database HealthChecker
}

// NewHandler builds the application's router with every route and the
// request-logging middleware applied.
//
// Routes use the standard library's pattern syntax: "METHOD /path/{param}".
func NewHandler(deps Dependencies) http.Handler {
	mux := http.NewServeMux()

	mux.HandleFunc("GET /healthz", healthHandler(deps.Logger, deps.Database))

	return logRequests(deps.Logger, mux)
}
