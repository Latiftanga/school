# school

School Management System: one web application that serves many schools,
with each school's data isolated by PostgreSQL row-level security.

Built with Go, PostgreSQL, and Docker. See [CLAUDE.md](CLAUDE.md) for the
coding conventions and architecture.

## Requirements

- Docker with Docker Compose
- `make`
- Go is **optional**: every Go command runs inside Docker. Installing Go
  locally helps your editor with autocomplete and inline errors.

## Getting started

```sh
cp .env.example .env      # then edit the values if you like
make up                   # build and start the app and database
curl localhost:8080/healthz   # prints "ok" when the app and database are up
make logs                 # follow logs
make down                 # stop (database data is kept)
```

## Development commands

| Command      | What it does                                      |
|--------------|---------------------------------------------------|
| `make check` | gofmt check, go vet, and tests: run before committing |
| `make test`  | Run all tests                                     |
| `make fmt`   | Format all Go code                                |
| `make build` | Build a static binary into `bin/school`           |
| `make tidy`  | Sync `go.mod`/`go.sum` with the code's imports    |

## Project layout

```
cmd/school/         entry point: wires the app together
internal/config/    settings from environment variables
internal/logging/   structured (JSON) logger
internal/domain/    business types and rules
internal/storage/   PostgreSQL data access
internal/web/       HTTP handlers and pages
```

## Debugging

- Logs are JSON, one line per event. Every request is logged with method,
  path, status, and `duration_ms`. Set `LOG_LEVEL=debug` in `.env` for more.
- `GET /healthz` returns 503 if the database is unreachable; the reason is
  in the logs under `"msg":"health check failed"`.
- PostgreSQL is reachable from your machine on `localhost:5432` using the
  credentials in `.env`.
