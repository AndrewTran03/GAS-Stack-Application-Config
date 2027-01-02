# Preferable for Linux and MacOS
# Windows Configuration: https://www.tilburgsciencehub.com/topics/automation/automation-tools/makefiles/make/#installation

CLIENT_DIR := client
SERVER_DIR := server

include Makefile.tools

GITVERSION := .bin/gitversion
GOOSE := $(SERVER_DIR)/.bin/goose
SWAGGER := $(SERVER_DIR)/.bin/swag
GOIMPORTS := $(SERVER_DIR)/.bin/goimports
GOLANGCI_LINT := $(SERVER_DIR)/.bin/golangci-lint
YAMLFMT := $(SERVER_DIR)/.bin/yamlfmt
YAMLLINT := $(SERVER_DIR)/.bin/yamllint
JQ := $(SERVER_DIR)/.bin/jq

NPM_INSTALL := $(if $(CI),npm ci,npm install)

SERVER_GOFILES := $(shell find $(SERVER_DIR) -type f -name '*.go')
SERVER_JSONFILES := $(shell find $(SERVER_DIR) -type f -name '*.json' ! -path '$(SERVER_DIR)/docs/swagger/*' ! -path '$(SERVER_DIR)/.vscode/*' ! -path '$(SERVER_DIR)/.bin/*')
SERVER_GOOSE_MIGRATIONS_DIR := $(SERVER_DIR)/db/migrations
SERVER_GO_MAIN_ENTRY_POINT := server.go
SERVER_SWAGGER_DOCS_FILES := docs/swagger
SERVER_GO_UNIT_TEST_DIRS := $(shell cd $(SERVER_DIR) && find . -type f \( -name '*_bl_test.go' -o -name '*_dl_test.go' \) -exec dirname {} \; | sort -u)
SERVER_GO_PROTOCOL_TEST_DIRS := $(shell cd $(SERVER_DIR) && find . -type f \( -name '*_protocol_test.go' \) -exec dirname {} \; | sort -u)
SERVER_GO_OTHER_TEST_DIRS := $(shell cd $(SERVER_DIR) && find . -type f \( -name '*_test.go' ! -name '*_bl_test.go' ! -name '*_dl_test.go' ! -name '*_protocol_test.go' \) -exec dirname {} \; | sort -u)

define resolve-goose-env
	if [ -f $(SERVER_DIR)/.env ]; then set -a && . ./$(SERVER_DIR)/.env && set +a; fi && \
	RAW_DRIVER="$${DB_DRIVER:-mysql}"; \
	NORM_DRIVER=$$(printf '%s' "$$RAW_DRIVER" | tr '[:upper:]' '[:lower:]'); \
	case "$$NORM_DRIVER" in \
		mysql|mariadb) GOOSE_DIALECT="mysql" ;; \
		postgres|postgresql|pgx|pg) GOOSE_DIALECT="postgres" ;; \
		sqlite|sqlite3) GOOSE_DIALECT="sqlite3" ;; \
		*) echo "Error: unsupported DB_DRIVER=$$RAW_DRIVER (supported: mysql, postgres, sqlite)" >&2; exit 1 ;; \
	esac; \
	MIG_DIR="$${GOOSE_MIGRATION_DIR:-$(SERVER_GOOSE_MIGRATIONS_DIR)}"
endef

define run-goose
	@$(resolve-goose-env); \
	if [ -n "$${DB_DSN:-}" ]; then \
		GOOSE_DSN="$$DB_DSN"; \
	else \
		case "$$GOOSE_DIALECT" in \
			mysql) \
				: "$${DB_USERNAME:?DB_USERNAME must be set in $(SERVER_DIR)/.env or environment}" "$${DB_PASSWORD:?DB_PASSWORD must be set in $(SERVER_DIR)/.env or environment}"; \
				GOOSE_DSN="$${DB_USERNAME}:$${DB_PASSWORD}@tcp($${DB_HOST:-127.0.0.1}:$${DB_PORT:-3306})/$${DB_NAME:-products_db}?parseTime=true" \
				;; \
			postgres) \
				: "$${DB_USERNAME:?DB_USERNAME must be set in $(SERVER_DIR)/.env or environment}" "$${DB_PASSWORD:?DB_PASSWORD must be set in $(SERVER_DIR)/.env or environment}"; \
				GOOSE_DSN="postgres://$${DB_USERNAME}:$${DB_PASSWORD}@$${DB_HOST:-127.0.0.1}:$${DB_PORT:-5432}/$${DB_NAME:-products_db}?sslmode=$${DB_SSLMODE:-disable}" \
				;; \
			sqlite3) \
				GOOSE_DSN="$${DB_PATH:-$${DB_NAME:-$(SERVER_DIR)/products.db}}" \
				;; \
			*) \
				echo "Error: DB_DSN must be set for DB_DRIVER=$$RAW_DRIVER" >&2; exit 1 \
				;; \
		esac; \
	fi; \
	$(GOOSE) -dir "$$MIG_DIR" "$$GOOSE_DIALECT" "$$GOOSE_DSN" $(1)
endef

.PHONY: client-npm-setup
client-npm-setup:
	cd $(CLIENT_DIR) && $(NPM_INSTALL)

.PHONY: client-tools
client-tools: .bin/gitversion

.PHONY: client-init
client-init: client-tools client-npm-setup

.PHONY: server-go-setup
server-go-setup:
	cd $(SERVER_DIR) && go mod download

.PHONY: server-tools
server-tools: .bin/gitversion $(SERVER_DIR)/.bin/goose $(SERVER_DIR)/.bin/swag $(SERVER_DIR)/.bin/goimports $(SERVER_DIR)/.bin/golangci-lint $(SERVER_DIR)/.bin/yamlfmt $(SERVER_DIR)/.bin/yamllint $(SERVER_DIR)/.bin/jq

.PHONY: server-init
server-init: server-tools server-go-setup
	@mkdir -p $(SERVER_DIR)/.build/ $(SERVER_DIR)/docs/

.PHONY: init
init: client-init server-init

.PHONY: client
client: client-init
	cd $(CLIENT_DIR) && npm start

.PHONY: server
server: server-init server-build
	cd $(SERVER_DIR) && go run ./$(SERVER_GO_MAIN_ENTRY_POINT)

.PHONY: client-build
client-build:
	cd $(CLIENT_DIR) && npm run build

.PHONY: server-swaggo
server-swaggo: server-tools
	cd $(SERVER_DIR) && ../$(SWAGGER) init -g $(SERVER_GO_MAIN_ENTRY_POINT) -o $(SERVER_SWAGGER_DOCS_FILES)

.PHONY: server-swaggo-check
server-swaggo-check: server-swaggo
	@git diff --exit-code $(SERVER_DIR)/$(SERVER_SWAGGER_DOCS_FILES) || \
		(echo "Error: Server Swagger docs are out of date. Run 'make server-swaggo' and commit the changes." && exit 1)

.PHONY: server-build
server-build: server-swaggo
	cd $(SERVER_DIR) && go build -o .build/gas-stack-server ./$(SERVER_GO_MAIN_ENTRY_POINT)

.PHONY: build
build: client-build server-build

.PHONY: client-fmt
client-fmt:
	cd $(CLIENT_DIR) && npm run format

.PHONY: server-fmt-go
server-fmt-go: server-tools
	gofmt -s -w $(SERVER_GOFILES)
	$(GOIMPORTS) --local "github.com/AndrewTran03/GAS-Stack-Application-Config/server" -d -w $(SERVER_GOFILES)

.PHONY: server-fmt-yaml
server-fmt-yaml: server-tools
	cd $(SERVER_DIR) && ../$(YAMLFMT)

.PHONY: server-fmt-json
server-fmt-json: server-tools
	@for f in $(SERVER_JSONFILES); do $(JQ) '.' "$$f" > "$$f.tmp" && mv "$$f.tmp" "$$f"; done

.PHONY: server-fmt
server-fmt: server-fmt-go server-fmt-yaml server-fmt-json

.PHONY: fmt
fmt: client-fmt server-fmt

.PHONY: client-fmt-check
client-fmt-check: client-fmt
	@git diff --exit-code $(CLIENT_DIR) || \
		(echo "Error: The Angular + TypeScript client-side code is not properly formatted. Run 'make client-fmt' and commit the changes." && exit 1)

.PHONY: server-fmt-check
server-fmt-check: server-fmt
	@git diff --exit-code $(SERVER_DIR) || \
		(echo "Error: The Go server-side code is not properly formatted. Run 'make server-fmt' and commit the changes." && exit 1)

.PHONY: fmt-check
fmt-check: client-fmt-check server-fmt-check

.PHONY: client-lint
client-lint:
	cd $(CLIENT_DIR) && npm run lint

.PHONY: server-lint-go
server-lint-go: server-tools
	cd $(SERVER_DIR) && ../$(GOLANGCI_LINT) run -v

.PHONY: server-lint-yaml
server-lint-yaml: server-tools
	cd $(SERVER_DIR) && ../$(YAMLLINT) --strict .

.PHONY: server-lint
server-lint: server-lint-go server-lint-yaml

.PHONY: lint
lint: client-lint server-lint

.PHONY: client-test
client-test:
	cd $(CLIENT_DIR) && npm run test:ci

.PHONY: server-go-unit-tests
server-go-unit-tests:
	cd $(SERVER_DIR) && go test $(SERVER_GO_UNIT_TEST_DIRS) --count=1 -v

.PHONY: server-go-protocol-tests
server-go-protocol-tests:
	cd $(SERVER_DIR) && go test $(SERVER_GO_PROTOCOL_TEST_DIRS) --count=1 -v

.PHONY: server-go-other-tests
server-go-other-tests:
	@if [ -n "$(SERVER_GO_OTHER_TEST_DIRS)" ]; then cd $(SERVER_DIR) && go test $(SERVER_GO_OTHER_TEST_DIRS) --count=1 -v; fi

.PHONY: server-test
server-test: server-go-unit-tests server-go-protocol-tests server-go-other-tests

.PHONY: test
test: client-test server-test

.PHONY: goose-up
goose-up: server-tools
	$(call run-goose,up)

.PHONY: goose-up-by-one
goose-up-by-one: server-tools
	$(call run-goose,up-by-one)

.PHONY: goose-down
goose-down: server-tools
	$(call run-goose,down)

.PHONY: goose-redo
goose-redo: server-tools
	$(call run-goose,redo)

.PHONY: goose-reset
goose-reset: server-tools
	$(call run-goose,reset)

.PHONY: goose-status
goose-status: server-tools
	$(call run-goose,status)

.PHONY: goose-version
goose-version: server-tools
	$(call run-goose,version)

.PHONY: goose-validate
goose-validate: server-tools
	@$(resolve-goose-env); \
	$(GOOSE) -dir "$$MIG_DIR" validate

.PHONY: goose-create
goose-create: server-tools
	@: "$${NAME:?Usage: make goose-create NAME=<migration_name> [DB_DRIVER=mysql|postgres|sqlite]}"; \
	$(resolve-goose-env); \
	mkdir -p "$$MIG_DIR" && \
	$(GOOSE) -s -dir "$$MIG_DIR" create "$$NAME" sql

.PHONY: client-promote
client-promote: client-tools
	$(GITVERSION) --prefix client-v bump auto

.PHONY: server-promote
server-promote: server-tools
	$(GITVERSION) --prefix server-v bump auto

.PHONY: client-clean
client-clean:
	-rm -rf $(CLIENT_DIR)/dist/
	-rm -rf $(CLIENT_DIR)/node_modules/

.PHONY: server-clean
server-clean:
	-rm -rf $(SERVER_DIR)/.build/
	-rm -rf $(SERVER_DIR)/.bin/
	-rm -rf $(SERVER_DIR)/docs/

.PHONY: top-level-repository-clean
top-level-repository-clean:
	-rm -rf .bin/

.PHONY: clean
clean: top-level-repository-clean client-clean server-clean
