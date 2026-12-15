# school

School Management System: one web application that serves many schools,
with each school's data isolated by PostgreSQL row-level security.

Built with Go, PostgreSQL, and Docker. See [CLAUDE.md](CLAUDE.md) for the
coding conventions and architecture.

## Requirements

- Docker with Docker Compose
- `make` (`sudo apt install make`)
- Go is **optional**: every Go command runs inside Docker. Installing Go
  locally helps your editor with autocomplete and inline errors.

## Getting started

```sh
cp .env.example .env          # then change the passwords if you like
make up                       # start PostgreSQL, apply migrations, start the app
curl localhost:8080/healthz   # prints "ok" when the app and database are up
make create-school CODE=stmarys NAME="St. Mary's SHS"
# then open http://localhost:8080 and enter the school code "stmarys"
make logs                     # follow logs
make down                     # stop (database data is kept)
```

## Development commands

Run `make help` for the full list.

| Command               | What it does                                             |
|-----------------------|----------------------------------------------------------|
| `make check`          | gofmt check, go vet, all tests: run before committing     |
| `make test`           | Unit tests only (no database needed)                      |
| `make test-db`        | All tests, including tenant-isolation tests on PostgreSQL |
| `make migrate`        | Apply pending migrations                                  |
| `make migrate-status` | Show which migrations are applied                         |
| `make migrate-down`   | Roll back the most recent migration                       |
| `make create-school`  | Onboard a school (`CODE=... NAME="..."`)                  |
| `make fmt`            | Format all Go code                                        |
| `make build`          | Build a static binary into `bin/school`                   |

The binary has subcommands: `school serve` (default), `school migrate
up|down|status`, and `school create-school` (run with `-h` for its flags).

## Project layout

```
cmd/school/                    entry point; one file per subcommand
internal/config/               settings from environment variables
internal/logging/              structured (JSON) logger
internal/domain/               business types, rules, and use cases
internal/storage/              PostgreSQL data access
internal/storage/migrations/   numbered SQL schema changes (goose)
internal/web/                  HTTP handlers and pages
deploy/postgres/initdb.sh      creates database roles on first start
```

## Pages

| URL                     | What it shows                                        |
|-------------------------|------------------------------------------------------|
| `/`                     | Enter a school code (temporary, until login exists)  |
| `/s/{code}/students`    | The school's students and the registration form      |
| `/healthz`              | `ok` when the app and database are up                |

Every school page lives under `/s/{code}/`. Pages are rendered on the
server with Go's `html/template`; htmx (vendored in
`internal/web/static/`) submits forms without reloading the page.

## How tenant isolation works

1. Every tenant-owned table has a `school_id` column and a row-level
   security policy: a row is visible only when its `school_id` equals the
   transaction's current school.
2. The web app connects as `school_app`, which cannot bypass those
   policies. Each request's queries run through `inSchool`
   (`internal/storage/postgres.go`), which sets the current school first.
3. If the current school is not set, queries return **no rows**: a bug
   hides data rather than exposing it.
4. Creating schools and running migrations uses a separate admin role
   (`ADMIN_DATABASE_URL`) that the web app never receives.

`internal/storage/isolation_test.go` proves each of these.

## Debugging

- Logs are JSON, one line per event. Every request is logged with method,
  path, status, and `duration_ms`. Set `LOG_LEVEL=debug` in `.env` for more.
- `GET /healthz` returns 503 if the database is unreachable; the reason is
  in the logs under `"msg":"health check failed"`.
- PostgreSQL is reachable on `localhost:5432`. To see data as the app does:
  `psql -h localhost -U school_app school`, then inside a transaction run
  `SELECT set_config('app.current_school_id', '<school uuid>', true);`.
  Connecting as the admin user (`POSTGRES_USER`) shows every school.
- The database roles are created only when the data volume is new. After
  changing `APP_DB_PASSWORD`, run `docker compose down -v` (this deletes all
  local data) and `make up`.
