# School Management System — Project Conventions

These conventions apply to all code in this repository, whether written by a
human or with an AI assistant. The goal is code that any programmer can read,
understand, and debug on their own.

## 0. Stack and target

- **Go** for the application, **PostgreSQL** for data, **Docker Compose** for
  development and deployment.
- **Multi-tenant**: one deployment serves many schools. Schools are never
  given separate installations.
- **Pages are rendered on the server** with Go's `html/template`, plus htmx
  for interactivity. There is no separate JavaScript front end.
- Keep the app **small and light on memory**: small binary, low memory use,
  fast startup. Users may be on cheap phones and slow connections, so pages
  must stay light too.
- Prefer the Go standard library. Add a third-party dependency only when it
  saves significant, hard-to-get-right work, and note why in the commit
  message. Current dependencies: `pgx` (PostgreSQL driver), `goose`
  (migrations), `google/uuid` (UUID type).

## 0.1 Tenant isolation (row-level security)

Every school's data must be invisible to every other school, enforced by the
database itself, not only by application code.

- Every tenant-owned table has a `school_id` column and a PostgreSQL
  row-level security (RLS) policy restricting rows to the current school.
- The app connects as a database role that does **not** own the tables and
  is not a superuser, because owners and superusers bypass RLS. Tables also
  use `FORCE ROW LEVEL SECURITY` as a second safeguard.
- Each request that touches tenant data runs in a transaction that first sets
  the current school. The storage helper `inSchool` (internal/storage/
  postgres.go) does this; never set it by hand in a query.
- Admin work (migrations, onboarding schools) uses a separate connection
  (`storage.Admin`, `ADMIN_DATABASE_URL`). The web app must never be given
  the admin connection.
- When adding a unique constraint, also map its name to a domain error in
  `internal/storage/errors.go`.
- Every tenant-owned table gets a test proving one school cannot read or
  modify another school's rows.

## 1. Separation of concerns (core principle)

Separation of concerns is a hallmark of this project. Each package, type, and
function has **one responsibility**.

- Keep these layers distinct:
  - **Configuration**: settings, environment variables, constants.
  - **Data access (storage)**: database queries and persistence. No business
    rules here.
  - **Domain / business logic**: the school's rules (enrolment, grading,
    attendance, etc.). Pure logic, with no direct I/O.
  - **Validation**: checks on input data, kept separate from storage and
    presentation.
  - **Interface / presentation**: HTTP handlers, CLI, or UI. Takes requests,
    hands them to the domain layer, formats the response. No business logic.
- Dependencies point **toward the domain**: `web` and `storage` both import
  `domain`; `domain` imports neither. `cmd/school` is the only place that
  knows about all layers and connects them.
- The domain layer depends on **interfaces** (defined in the domain package)
  for storage, not on concrete database code. This keeps logic testable
  without a database.
- If a function both computes something and reads or writes data, split it.

### Layout

```
cmd/school/         main package: wiring only (load config, build deps, start server)
internal/config/    configuration loading from environment variables
internal/logging/   structured logger setup
internal/domain/    business types, rules, and storage interfaces
internal/storage/   PostgreSQL implementations of the storage interfaces
internal/web/       HTTP handlers, routing, middleware, page rendering
```

The HTTP package is named `web`, not `http`, to avoid clashing with the
standard library's `net/http`.

An interface is declared in the package that **uses** it, not the one that
implements it (e.g. `web.HealthChecker` is satisfied by `storage.DB`). This
is the Go convention and keeps packages from depending on each other.

Code under `internal/` cannot be imported by other modules, which keeps the
boundaries enforced by the compiler.

## 2. Documentation for human programmers

- Every package has a package doc comment (`// Package x ...`) describing its
  purpose and which layer it belongs to.
- Every exported type, function, and method has a doc comment, starting with
  its name (Go convention), covering:
  - what it does,
  - its parameters and return values,
  - the errors it can return,
  - side effects (database writes, network calls, file I/O).
- Comments explain **why**, not what. If the code needs a comment to explain
  *what* it does, rewrite the code to be clearer first.
- Non-obvious decisions (workarounds, trade-offs, business rules taken from
  school policy) are documented at the point where they are implemented.

## 3. Debuggability

- Use descriptive names; avoid abbreviations except Go-idiomatic short names
  in small scopes (`i`, `err`, `ctx`).
- Never ignore an error. Wrap errors with context using
  `fmt.Errorf("loading student %d: %w", id, err)` so the error chain reads as
  a trail back to the cause.
- Define sentinel errors (`var ErrStudentNotFound = errors.New(...)`) for
  conditions callers need to check, and test them with `errors.Is`.
- Use structured logging with the standard `log/slog` package, never
  `fmt.Println`. Log at the right level (`Debug`, `Info`, `Warn`, `Error`)
  and include relevant fields (`slog.Int("student_id", id)`).
- Pass `context.Context` as the first parameter to functions that do I/O, so
  requests can be cancelled and traced.
- Avoid hidden "magic": no package-level mutable state, no `init()` side
  effects beyond trivial setup, no reflection where a plain function would do.
- Keep functions small enough to step through in a debugger (Delve).

## 4. Quality checks

Before committing, the code must pass:

```
make check        # gofmt check, go vet, all tests incl. database isolation tests
```

Run `make help` for every developer command.

### Database changes

- Schema changes are goose migrations in `internal/storage/migrations/`,
  numbered in order. Never edit a migration that has been applied anywhere;
  add a new one.
- Every new tenant-owned table needs: a `school_id` column, `ENABLE` and
  `FORCE ROW LEVEL SECURITY`, a `school_isolation` policy using
  `current_school_id()`, minimal grants to `school_app`, and isolation tests
  in `internal/storage/isolation_test.go`.

## 5. Version control

- Do **not** add AI co-author trailers (e.g. `Co-Authored-By: Claude ...`) to
  commit messages, or "Generated with ..." lines to pull request descriptions.
- Write commit messages that explain what changed and why.

## Glossary

- **Admin connection** (`storage.Admin`, `ADMIN_DATABASE_URL`): the platform
  operator's database access, used only by command-line tools (migrations,
  onboarding schools). Bypasses row-level security. Not a user account.
- **School admin**: a staff member of one school whose role grants
  management rights. A normal app user, always subject to row-level security.
- **School code**: a school's short unique handle (e.g. `stmarys`), used in
  URLs (`/s/{code}/...`). Lowercase letters, digits, and hyphens.
- **Tenant**: one school. "Tenant-owned table" means a table whose rows each
  belong to one school via `school_id`.
