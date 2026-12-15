# Developer commands. Go runs inside Docker, so a local Go install is not
# required (though it helps your editor). Run `make help` for the list.

GO_IMAGE := golang:1.27-alpine

# Runs a command inside the Go image with the project mounted at /src.
# -u          : run as your user, so generated files (go.sum) are not owned by root
# .cache/     : Go's module and build caches, kept between runs for speed
DOCKER_GO := docker run --rm \
	-u $(shell id -u):$(shell id -g) \
	-v $(CURDIR):/src -w /src \
	-v $(CURDIR)/.cache:/cache \
	-e HOME=/tmp -e GOCACHE=/cache/build -e GOMODCACHE=/cache/mod \
	$(GO_IMAGE)

.PHONY: help up down logs build test vet fmt fmt-check check tidy

help: ## Show this list
	@grep -E '^[a-z-]+:.*## ' $(MAKEFILE_LIST) | awk -F':.*## ' '{printf "  %-10s %s\n", $$1, $$2}'

up: .env ## Build and start the app and database in the background
	docker compose up --build -d

down: ## Stop the app and database (data is kept)
	docker compose down

logs: ## Follow logs from all services
	docker compose logs -f

build: .cache ## Build a static binary into bin/school
	$(DOCKER_GO) sh -c 'CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o bin/school ./cmd/school'

test: .cache ## Run all tests
	$(DOCKER_GO) go test ./...

vet: .cache ## Report suspicious code
	$(DOCKER_GO) go vet ./...

fmt: .cache ## Format all Go files
	$(DOCKER_GO) gofmt -w cmd internal

fmt-check: .cache ## Fail if any Go file is not formatted
	@out=$$($(DOCKER_GO) gofmt -l cmd internal); \
	if [ -n "$$out" ]; then echo "Not formatted (run make fmt):"; echo "$$out"; exit 1; fi

check: fmt-check vet test ## Everything that must pass before committing

tidy: .cache ## Sync go.mod/go.sum with the imports in the code
	$(DOCKER_GO) go mod tidy

.cache:
	mkdir -p .cache

.env:
	@echo ".env not found: copy .env.example to .env and edit it" && exit 1
