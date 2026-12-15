# Developer commands. Go runs inside Docker, so a local Go install is not
# required (though it helps your editor). Run `make help` for the list.

GO_IMAGE := golang:1.27-alpine

# Load .env (if present) so targets can use the database passwords.
-include .env

# Docker network created by compose; lets test containers reach the "db" host.
COMPOSE_NETWORK := school_default

# Runs a command inside the Go image with the project mounted at /src.
# -u          : run as your user, so generated files (go.sum) are not owned by root
# .cache/     : Go's module and build caches, kept between runs for speed
DOCKER_GO := docker run --rm \
	-u $(shell id -u):$(shell id -g) \
	-v $(CURDIR):/src -w /src \
	-v $(CURDIR)/.cache:/cache \
	-e HOME=/tmp -e GOCACHE=/cache/build -e GOMODCACHE=/cache/mod

.PHONY: help up down logs build test test-db vet fmt fmt-check check tidy \
	migrate migrate-down migrate-status create-school

help: ## Show this list
	@grep -E '^[a-z-]+:.*## ' $(MAKEFILE_LIST) | awk -F':.*## ' '{printf "  %-15s %s\n", $$1, $$2}'

# ---- Running the stack -------------------------------------------------------

up: .env ## Build and start everything (migrations run first, automatically)
	docker compose up --build -d

down: ## Stop everything (database data is kept)
	docker compose down

logs: ## Follow logs from all services
	docker compose logs -f

# ---- Database administration -------------------------------------------------

migrate: .env ## Apply pending migrations
	docker compose run --rm --build migrate migrate up

migrate-down: .env ## Roll back the most recent migration
	docker compose run --rm --build migrate migrate down

migrate-status: .env ## Show which migrations are applied
	docker compose run --rm --build migrate migrate status

# Example: make create-school CODE=stmarys NAME="St. Mary's SHS"
# For the optional fields, run: docker compose run --rm migrate create-school -h
create-school: .env ## Onboard a school: make create-school CODE=x NAME="y"
	docker compose run --rm --build migrate create-school -code "$(CODE)" -name "$(NAME)"

# ---- Code quality ------------------------------------------------------------

build: .cache ## Build a static binary into bin/school
	$(DOCKER_GO) $(GO_IMAGE) sh -c 'CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o bin/school ./cmd/school'

test: .cache ## Run unit tests only (database tests are skipped)
	$(DOCKER_GO) $(GO_IMAGE) go test ./...

# Runs every test, including the tenant-isolation tests against a real
# PostgreSQL (the school_test database). Starts the database if needed.
test-db: .cache .env ## Run all tests, including database isolation tests
	docker compose up -d --wait db
	$(DOCKER_GO) --network $(COMPOSE_NETWORK) \
		-e TEST_ADMIN_DATABASE_URL="postgres://$(POSTGRES_USER):$(POSTGRES_PASSWORD)@db:5432/school_test?sslmode=disable" \
		-e TEST_APP_DATABASE_URL="postgres://school_app:$(APP_DB_PASSWORD)@db:5432/school_test?sslmode=disable" \
		$(GO_IMAGE) go test -count=1 ./...

vet: .cache ## Report suspicious code
	$(DOCKER_GO) $(GO_IMAGE) go vet ./...

fmt: .cache ## Format all Go files
	$(DOCKER_GO) $(GO_IMAGE) gofmt -w cmd internal

fmt-check: .cache ## Fail if any Go file is not formatted
	@out=$$($(DOCKER_GO) $(GO_IMAGE) gofmt -l cmd internal); \
	if [ -n "$$out" ]; then echo "Not formatted (run make fmt):"; echo "$$out"; exit 1; fi

check: fmt-check vet test-db ## Everything that must pass before committing

tidy: .cache ## Sync go.mod/go.sum with the imports in the code
	$(DOCKER_GO) $(GO_IMAGE) go mod tidy

.cache:
	mkdir -p .cache

.env:
	@echo ".env not found: copy .env.example to .env and edit it" && exit 1
