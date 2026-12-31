include Makefile.tools

SERVER_GOFILES := $(shell find . -type f -name '*.go')
SERVER_SWAGGER_BIN := .bin/swag
SERVER_GOOSE_BIN := .bin/goose
SERVER_GOOSE_MIGRATIONS_DIR := db/migrations
SERVER_GO_MAIN_ENTRY_POINT := server.go
SERVER_SWAGGER_DOCS_FILES := docs/swagger
SERVER_GO_UNIT_TEST_DIRS := $(shell find . -type f \( -name '*_bl_test.go' -o -name '*_dl_test.go' \) -exec dirname {} \; | sort -u)
SERVER_GO_PROTOCOL_TEST_DIRS := $(shell find . -type f \( -name '*_protocol_test.go' \) -exec dirname {} \; | sort -u)
SERVER_GO_OTHER_TEST_DIRS := $(shell find . -type f \( -name '*_test.go' ! -name '*_bl_test.go' ! -name '*_dl_test.go' ! -name '*_protocol_test.go' \) -exec dirname {} \; | sort -u)
SERVER_JSONFILES := $(shell find . -type f -name '*.json')

define run-goose
	@set -a && [ -f .env ] && . ./.env && set +a && \
	: "$${DB_USERNAME:?DB_USERNAME must be set in .env}" "$${DB_PASSWORD:?DB_PASSWORD must be set in .env}" && \
	$(SERVER_GOOSE_BIN) -dir $(SERVER_GOOSE_MIGRATIONS_DIR) mysql "$${DB_USERNAME}:$${DB_PASSWORD}@tcp($${DB_HOST:-127.0.0.1}:$${DB_PORT:-3306})/$${DB_NAME:-products_db}?parseTime=true" $(1)
endef

.PHONY: init
init: server-tools
	@mkdir -p .build/ docs/

.PHONY: server-tools
server-tools: .bin/gitversion .bin/goose .bin/swag .bin/goimports .bin/golangci-lint .bin/yamlfmt .bin/yamllint .bin/jq

.PHONY: build-swagger-docs
build-swagger-docs: server-tools
	$(SERVER_SWAGGER_BIN) init -g server.go -o $(SERVER_SWAGGER_DOCS_FILES)

.PHONY: build-go
build-go: build-swagger-docs
	go build -o .build/gas-stack-server ./$(SERVER_GO_MAIN_ENTRY_POINT)

.PHONY: run
run: build-go
	go run ./$(SERVER_GO_MAIN_ENTRY_POINT)

.PHONY: server-fmt
server-fmt: server-tools
	gofmt -s -w $(SERVER_GOFILES)
	.bin/goimports --local "github.com/AndrewTran03/GAS-Stack-Application-Config/server" -d -w $(SERVER_GOFILES)

.PHONY: server-fmt-yaml
server-fmt-yaml: server-tools
	.bin/yamlfmt

.PHONY: server-fmt-json
server-fmt-json: server-tools
	@for f in $(SERVER_JSONFILES); do .bin/jq '.' "$$f" > "$$f.tmp" && mv "$$f.tmp" "$$f"; done

.PHONY: server-lint
server-lint: server-tools
	.bin/golangci-lint run -v

.PHONY: server-lint-yaml
server-lint-yaml: server-tools
	.bin/yamllint --strict .

.PHONY: server-go-unit-tests
server-go-unit-tests:
	go test $(SERVER_GO_UNIT_TEST_DIRS) --count=1 -v

.PHONY: server-go-protocol-tests
server-go-protocol-tests:
	go test $(SERVER_GO_PROTOCOL_TEST_DIRS) --count=1 -v

.PHONY: server-go-other-tests
server-go-other-tests:
	go test $(SERVER_GO_OTHER_TEST_DIRS) --count=1 -v

.PHONY: server-go-tests
server-go-tests: server-go-unit-tests server-go-protocol-tests server-go-other-tests

.PHONY: goose-up
goose-up: server-tools
	$(call run-goose,up)

.PHONY: goose-down
goose-down: server-tools
	$(call run-goose,down)

.PHONY: goose-status
goose-status: server-tools
	$(call run-goose,status)

.PHONY: clean
clean:
	rm -rf .build/ .bin/ docs/
