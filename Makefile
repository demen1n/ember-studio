WAILS   ?= $(shell go env GOPATH)/bin/wails
COMPOSE ?= docker compose -f docker-compose.test.yml
# Explicit list: ./... would pick up Go files shipped inside frontend/node_modules.
PKGS    := . ./internal/...
FB_HOME ?= $(HOME)/fb5
TEST_DBDIR := $(CURDIR)/build/test-db
# Extra Go build tags, e.g. TAGS=webkit2_41 on Linux with WebKitGTK 4.1 (Ubuntu 24.04+).
TAGS    ?=
comma   := ,
tagList = $(subst $() ,$(comma),$(strip $(1)))

# Tests of time limits on a server: alone, without -race and other packages.
SPEED_TESTS = go test -p 1 -tags '$(call tagList,integration $(TAGS))' -count=1 -v \
	-run '^(TestLoad100k|TestLoadThousandTables)$$' ./internal/importer ./internal/meta

.PHONY: check test test-int test-int-docker lint fmt frontend-deps frontend-check e2e build build-windows dev generate notices

## check: everything CI runs: lint, unit tests, frontend typecheck, lint and tests
check: lint test frontend-check

## test: unit tests, no database
test:
	go test -race -tags '$(call tagList,$(TAGS))' $(PKGS)
	go test -count=1 -run TestCompleteSpeed ./internal/complete # timing, without -race

## test-int: start local Firebird 5 ($(FB_HOME)), run integration tests, stop it
test-int:
	mkdir -p $(TEST_DBDIR)
	FB_HOME=$(FB_HOME) scripts/fb-local.sh start
	EMBER_TEST_SERVERS=fb5=localhost:3050 EMBER_TEST_DBDIR=$(TEST_DBDIR) \
		go test -race -tags '$(call tagList,integration $(TAGS))' -count=1 $(PKGS) ; status=$$?; \
		EMBER_TEST_SERVERS=fb5=localhost:3050 EMBER_TEST_DBDIR=$(TEST_DBDIR) $(SPEED_TESTS) || status=1; \
		FB_HOME=$(FB_HOME) scripts/fb-local.sh stop; rm -rf $(TEST_DBDIR); exit $$status

## test-int-docker: the full stand (FB 5.0, 4.0, 3.0 and one without encryption) from docker-compose.test.yml
test-int-docker:
	$(COMPOSE) up -d --wait
	EMBER_TEST_PLAIN_SERVER=localhost:3056 go test -race -tags '$(call tagList,integration $(TAGS))' -count=1 $(PKGS) ; status=$$?; \
		$(SPEED_TESTS) || status=1; $(COMPOSE) down -v; exit $$status

lint:
	golangci-lint run $(if $(TAGS),--build-tags $(call tagList,$(TAGS))) $(PKGS)
	golangci-lint run --build-tags $(call tagList,integration $(TAGS)) $(PKGS)

fmt:
	golangci-lint fmt $(PKGS)

generate:
	go generate $(PKGS)

frontend-deps:
	cd frontend && npm ci

frontend-check: frontend-deps
	cd frontend && npm run typecheck && npm run lint && npm test

## e2e: scenarios of the interface in a browser, with a mock of the Go side
e2e: frontend-deps
	cd frontend && npx playwright install $(PLAYWRIGHT_FLAGS) chromium-headless-shell
	cd frontend && npm run build && npm run e2e

## build: application for the current platform
build:
	$(WAILS) build -clean

## build-windows: the target platform of the first version
build-windows:
	$(WAILS) build -clean -platform windows/amd64

dev:
	$(WAILS) dev

## notices: THIRD_PARTY_NOTICES.txt from Go modules and runtime npm packages
notices: frontend-deps
	scripts/third-party-notices.sh
