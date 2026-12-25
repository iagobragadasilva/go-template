#
# The interface of the project: people and CI run the same targets.
# `make` or `make help` lists them.
#
MAKEFLAGS  += --no-print-directory
SHELL      := /bin/bash
.DEFAULT_GOAL := help

APP_NAME   := app-template
APP_ARGS   ?= serve
VERSION    ?= $(shell git describe --tags --always --dirty 2>/dev/null || echo dev)
# CGO off: the binary is one static file that runs on any Linux.
GO_ENV     := CGO_ENABLED=0
GO_FLAGS   := -trimpath -ldflags "-s -w -X main.version=$(VERSION)"

.PHONY: help setup dev dev-backend dev-frontend build build-frontend build-backend run \
        test test-backend test-frontend fmt lint check clean rename

help: ## Show this help
	@grep -E '^[a-zA-Z_-]+:.*?## .*$$' $(MAKEFILE_LIST) \
		| awk 'BEGIN {FS = ":.*?## "}; {printf "\033[36m%-18s\033[0m %s\n", $$1, $$2}'

#
# Setup
#
setup: ## Install the dependencies (Go modules and front-end packages)
	go mod download
	cd web && bun install --frozen-lockfile

#
# Development
#
dev: ## Run the API and the front end with live reload (open the Vite address)
	@trap 'kill 0' INT TERM EXIT; \
	$(MAKE) dev-backend & \
	$(MAKE) dev-frontend & \
	wait

dev-backend: ## Run only the Go server (restart it after changing Go code)
	go run . $(APP_ARGS)

dev-frontend: ## Run only the Vite dev server; /api is forwarded to the Go server
	cd web && bun run dev

#
# Build
#
build: build-frontend build-backend ## Build the front end, then the binary with it inside

build-frontend: ## Compile the SvelteKit app into internal/web/dist
	cd web && bun run build
	@touch internal/web/dist/.gitkeep

build-backend: ## Compile the Go binary into dist/
	$(GO_ENV) go build $(GO_FLAGS) -o dist/$(APP_NAME) .

run: ## Run the built binary (make run APP_ARGS="serve --port 9000")
	./dist/$(APP_NAME) $(APP_ARGS)

#
# Quality
#
test: test-backend test-frontend ## Run every test

test-backend: ## Go tests, with the race detector
	go test -race ./...

test-frontend: ## Type-check the front end
	cd web && bun run check

fmt: ## Format Go and front-end code
	gofmt -w .
	cd web && bun run format

lint: ## Fail on unformatted code or on anything go vet / eslint reject
	@unformatted="$$(gofmt -l .)"; if [ -n "$$unformatted" ]; then echo "not gofmt-ed:"; echo "$$unformatted"; exit 1; fi
	go vet ./...
	cd web && bun run lint

check: lint test ## Everything CI checks before a build

# Paths are written out (no variables) so an empty variable can never turn
# this into a removal of something else.
clean: ## Remove build output
	rm -rf dist web/.svelte-kit
	find internal/web/dist -mindepth 1 ! -name .gitkeep -delete

#
# New project
#
rename: ## Turn this template into your project: make rename MODULE=github.com/you/app
	@test -n "$(MODULE)" || { echo 'usage: make rename MODULE=github.com/you/app'; exit 1; }
	./scripts/rename.sh "$(MODULE)"
