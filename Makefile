WAILS   ?= $(shell go env GOPATH)/bin/wails
COMPOSE ?= docker compose -f docker-compose.test.yml
# Explicit list: ./... would pick up Go files shipped inside frontend/node_modules.
PKGS    := . ./internal/...
FB_HOME ?= $(HOME)/fb5
TEST_DBDIR := $(CURDIR)/build/test-db

.PHONY: check test test-int test-int-docker lint fmt frontend-deps frontend-check build build-windows dev generate

## check: everything CI runs: lint, unit tests, frontend typecheck and lint
check: lint test frontend-check

## test: unit tests, no database
test:
	go test -race $(PKGS)
	go test -count=1 -run TestCompleteSpeed ./internal/complete # timing, without -race

## test-int: start local Firebird 5 ($(FB_HOME)), run integration tests, stop it
test-int:
	mkdir -p $(TEST_DBDIR)
	FB_HOME=$(FB_HOME) scripts/fb-local.sh start
	FBSTUDIO_TEST_SERVERS=fb5=localhost:3050 FBSTUDIO_TEST_DBDIR=$(TEST_DBDIR) \
		go test -race -tags integration -count=1 $(PKGS) ; status=$$?; \
		FB_HOME=$(FB_HOME) scripts/fb-local.sh stop; rm -rf $(TEST_DBDIR); exit $$status

## test-int-docker: the full stand (FB 5.0, 4.0, 3.0) from docker-compose.test.yml
test-int-docker:
	$(COMPOSE) up -d --wait
	go test -race -tags integration -count=1 $(PKGS) ; status=$$?; $(COMPOSE) down -v; exit $$status

lint:
	golangci-lint run $(PKGS)
	golangci-lint run --build-tags integration $(PKGS)

fmt:
	golangci-lint fmt $(PKGS)

generate:
	go generate $(PKGS)

frontend-deps:
	cd frontend && npm ci

frontend-check: frontend-deps
	cd frontend && npm run typecheck && npm run lint

## build: application for the current platform
build:
	$(WAILS) build -clean

## build-windows: the target platform of the first version
build-windows:
	$(WAILS) build -clean -platform windows/amd64

dev:
	$(WAILS) dev
