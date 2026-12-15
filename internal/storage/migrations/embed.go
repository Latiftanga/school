// Package migrations holds the database schema changes as numbered SQL files.
//
// Layer: data access. The files are embedded into the compiled binary, so a
// deployed app always carries exactly the schema it was built for.
//
// To change the schema, add a new file with the next number, e.g.
// 00003_create_guardians.sql, containing "-- +goose Up" and "-- +goose Down"
// sections. Never edit a migration that has already been applied anywhere:
// databases that ran the old version would not pick up the change.
package migrations

import "embed"

// FS contains every *.sql migration file in this directory.
//
//go:embed *.sql
var FS embed.FS
