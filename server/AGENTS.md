# AGENTS.md

> **Keep this file current.** If any future PR makes a large architectural, tooling, or convention change in `server/`, update this `AGENTS.md` within that PR—and also update the top-level `AGENTS.md` (and `DEVELOPMENT.md`) if shared references would otherwise become outdated.

AI Agent Context for GAS-Stack-Application-Config (Server) - REST API backend built with Go (`go.mod` `1.26.0`), Gin, `sqlx` (MySQL, PostgreSQL, SQLite), embedded Goose v3 SQL migrations, Swaggo OpenAPI generation, `golangci-lint` v2, `yamlfmt`, `yamllint`, and GNU Make.

## Context

The backend under `server/` is organized into cleanly separated layers:

- `server.go`: Main entry point, top-level Swagger API metadata, and Gin HTTP server startup.
- `api/`: Shared API response wrappers (`utils.go`) and versioned HTTP handlers, route registration, DB initialization, and protocol tests (`api/v1/routes/`).
- `internal/`: Domain business logic (`*_bl.go`), SQL data layer (`*_dl.go` using `sqlx.DB.Rebind` for multi-dialect portability), in-memory mock data layer (`*_dl_mock.go`), domain types (`*_types.go`), unit tests (`*_bl_test.go`), and shared services (`internal/services/context/`, `internal/services/log/`).
- `db/`: Embedded Goose v3 SQL migrations (`db/migrations/`) and multi-dialect `goose.Provider` helpers (`db/migrations.go`).
- `docs/swagger/`: Auto-generated OpenAPI/Swagger Go, JSON, and YAML artifacts produced by `swag`.

## Key Paths

| Path             | Purpose                                                                                                         |
| ---------------- | --------------------------------------------------------------------------------------------------------------- |
| `AGENTS.md`      | Server AI agent rules (`CLAUDE.md` and `GEMINI.md` symlink here)                                                |
| `go.mod`         | Go module definition and runtime/test dependencies                                                              |
| `server.go`      | Server entry point and global Swagger annotations                                                               |
| `.golangci.yml`  | Strict `golangci-lint` v2 configuration (12 linters + `goimports`, `golines`, `swaggo` formatters)              |
| `.yamlfmt`       | YAML formatter configuration                                                                                    |
| `.yamllint`      | Strict YAML linter configuration                                                                                |
| `.env.example`   | Database environment variable template (`DB_DRIVER`, `DB_AUTO_MIGRATE`, `DB_USERNAME`, `DB_PASSWORD`, `DB_HOST`, `DB_PORT`, `DB_NAME`, `DB_SSLMODE`, `DB_PATH`, `DB_DSN`) |
| `api/`           | Shared API response helpers (`utils.go`), HTTP routes, DB setup, and protocol test helpers                                                                                 |
| `internal/`      | Business logic (`BL`), SQL data access (`DL` + mock `DL`), domain types, unit tests, and context services                                                                  |
| `db/migrations.go` | Embedded multi-dialect `goose.Provider` helpers (`ResolveDialect`, `Up`, `Down`, `Status`, etc.)                                                                            |
| `db/migrations/`   | Numbered Goose SQL migrations (see [DEVELOPMENT.md](../DEVELOPMENT.md#goose-database-migrations) for full CLI & programmatic reference)                                      |
| `docs/swagger/`  | Generated Swagger/OpenAPI output (`docs.go`, `swagger.json`, `swagger.yaml`)                                    |

## Coding Conventions

- **Version Tagging**: Use SemVer git tags (`server-vX.Y.Z`) computed via root `.bin/gitversion` (`make server-promote` at repo root).
- **Formatting & Linting**:
  - Format Go, YAML, and JSON files from the repo root with `make server-fmt` (`server-fmt-go`, `server-fmt-yaml`, `server-fmt-json`); lint with `make server-lint` (`server-lint-go` via `golangci-lint` + `server-lint-yaml` via `yamllint --strict .`).
  - Keep Swagger doc comments compliant with the `swaggo` formatter (`// <FuncName> godoc`, blank `//`, then `\t@Tag` lines; e.g. `// main godoc` on `main()`).
- **File Naming Conventions**:
  - Feature packages live under `internal/<domain>/` with `snake_case` files: `<domain>_types.go`, `<domain>_bl.go`, `<domain>_dl.go`, `<domain>_dl_mock.go`, `<domain>_bl_test.go`.
  - HTTP route packages live under `api/v1/routes/<domain>/` with `<domain>.go` and `<domain>_protocol_test.go`.
  - Database migrations under `db/migrations/` use 5-digit prefixes: `00001_<description>.sql`.
- **Dependency Placement**:
  - Go application and test libraries belong in `go.mod` (`go get` / `go mod tidy`).
  - Developer/CI CLI tools (`swag`, `goose`, `golangci-lint`, `goimports`, `yamlfmt`, `yamllint`, `jq`) are configured in the root `Makefile.tools` and installed into `server/.bin/` (gitignored), with `gitversion` in root `.bin/`.
- **Go & PR Expectations**:
  - Follow `.golangci.yml` rules: use `log/slog` (or `internal/services/log` with `ctx` in BL/DL layers) instead of `log` in non-`main.go` files, avoid shadowed `err` variables (`govet` shadow), use `fmt.Errorf(...)` over `errors.New(fmt.Sprintf(...))`, use uppercase acronyms (`ID`, not `Id`), and avoid trailing periods on error strings.
  - Route handlers should extract validated params/body via `context.APIContext` and respond with `apiutils.APIReturnSuccessMsg(...)` or `apiutils.APIReturnErrorMsg(...)`.
  - CORS `AllowMethods` in `api/v1/routes/routes.go` configures `GET`, `POST`, `PUT`, `PATCH`, and `DELETE` (excluding `OPTIONS`, as `gin-contrib/cors` handles preflight requests automatically).
  - Verify `make server-fmt-check`, `make server-lint`, `make server-test`, `make server-swaggo-check`, and `make server-build` (which regenerates Swagger docs and builds `.build/gas-stack-server`) pass from the repo root before opening a PR.
  - Work on a feature branch (never push directly to `main`), ensure all branch checks pass, and obtain PR approval before merging.

## AI-Specific Guidance

- Never hand-edit files in `docs/swagger/`; regenerate them via `make server-swaggo` (or `make server-build`) from the repo root after changing handler Swagger annotations or API types.
- Always invoke pinned `.bin/` tools through root `Makefile` targets (or run `make server-tools` at repo root if `.bin/` is missing) rather than relying on global tool versions that may drift from `.golangci.yml`.
- When adding a new database-backed feature, implement both the SQL `DL` (using `db.Rebind` for placeholder portability) and the in-memory mock `DL` so `make server-test` runs deterministically without requiring a live DB server, and add a corresponding 5-digit Goose migration (`up` and `down`) under `db/migrations/` (see [DEVELOPMENT.md](../DEVELOPMENT.md#goose-database-migrations) for `make goose-*` CLI and `db/migrations.go` Go helpers).
- Keep `AGENTS.md` accurate whenever adding new packages, migrations, or linter configuration changes.

## Commit & PR Conventions

- **Branch Naming**: `gas-####`
- **PR Title**: `"[GAS-####] <feature title>"`
- **PR Description**: Briefly summarize all backend tasks completed in the PR (migrations, endpoints, tests, tooling).
- **GitHub CI**: Trigger independent `server-*` jobs (e.g., `server-lint`, `server-lint-yaml`, `server-build`, `server-test`) on every non-`main` branch push.
