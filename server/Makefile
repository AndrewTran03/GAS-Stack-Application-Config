include Makefile.tools

GOOSE := .bin/goose
GOOSE_MIGRATIONS_DIR := db/migrations

define run-goose
	@set -a && [ -f .env ] && . ./.env && set +a && \
	: "$${DB_USERNAME:?DB_USERNAME must be set in .env}" "$${DB_PASSWORD:?DB_PASSWORD must be set in .env}" && \
	$(GOOSE) -dir $(GOOSE_MIGRATIONS_DIR) mysql "$${DB_USERNAME}:$${DB_PASSWORD}@tcp($${DB_HOST:-127.0.0.1}:$${DB_PORT:-3306})/$${DB_NAME:-products_db}?parseTime=true" $(1)
endef

.PHONY: init
init: tools
	mkdir -p .build docs

.PHONY: tools
tools: .bin/goose

.PHONY: build-swagger-docs
build-swagger-docs:
	swag init -g main.go -o docs/swagger

.PHONY: build-go
build-go: build-swagger-docs
	go build -o .build/metrics-platform-server ./

.PHONY: run
run: build-go
	go run ./main.go

.PHONY: test
test:
	go test -v ./internal/... -count=1

.PHONY: goose-up
goose-up: .bin/goose
	$(call run-goose,up)

.PHONY: goose-down
goose-down: .bin/goose
	$(call run-goose,down)

.PHONY: goose-status
goose-status: .bin/goose
	$(call run-goose,status)

.PHONY: clean
clean:
	rm -rf .build docs/ .bin/
