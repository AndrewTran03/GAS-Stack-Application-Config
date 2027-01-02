# Development Guide (`GAS-Stack-Application-Config`)

Welcome to **GAS-Stack-Application-Config**! This guide summarizes repository structure, local environment setup, day-to-day commands, coding standards, and our Git/PR workflow for developers.

> **Note for AI Agents & Maintainers:** Detailed machine-focused instructions live in [AGENTS.md](AGENTS.md), [client/AGENTS.md](client/AGENTS.md), and [server/AGENTS.md](server/AGENTS.md) (with `CLAUDE.md` and `GEMINI.md` symlinked to each). Keep those files—and this guide—up to date whenever a PR introduces major tooling or architectural changes.

---

## Architecture Overview

The repository is split into two decoupled subprojects:

- **Frontend (`client/`)**: Angular 21 SPA using TypeScript, Angular Material, Tailwind CSS v4, AG Grid, RxJS, Pino structured logging, ESLint 9, Prettier, and Vitest.
- **Backend (`server/`)**: Go REST API using Gin, `sqlx` (MySQL, PostgreSQL, SQLite), embedded Goose v3 SQL migrations, Swaggo/OpenAPI docs, `golangci-lint` v2, `yamlfmt`, `yamllint`, and GNU Make.

### Key Directories

| Path                         | What lives here                                                                                                      |
| ---------------------------- | -------------------------------------------------------------------------------------------------------------------- |
| `client/src/app/components/` | Routed Angular pages, modals, and UI components                                                                      |
| `client/src/app/shared/`     | Shared HTTP services (`api.service.ts`), models, Pino logger, dialog utilities, and `Optional<T>`                    |
| `server/api/`                | Shared API response helpers (`utils.go`), HTTP route handlers, DB setup, and protocol tests                          |
| `server/internal/`           | Business logic (`*_bl.go`), SQL data access (`*_dl.go`), mock DL (`*_dl_mock.go`), unit/DL tests (`*_bl_test.go`, `*_dl_test.go`), and context helpers |
| `server/db/migrations/`      | 5-digit Goose SQL migrations (`00001_*.sql`, etc.) and embedded multi-dialect `goose.Provider` helpers               |
| `server/docs/swagger/`       | Auto-generated Swagger/OpenAPI files (do not edit manually)                                                          |

---

## Prerequisites & Local Setup

### 1. Required Tools

- **Node.js & npm** (matching Angular 21 / `npm@10.9.4`)
- **Go** (`go1.27+` toolchain recommended to match `golangci-lint` `v2.16.0`)
- **Python 3 + pip** (used by root `Makefile.tools` to install `.bin/yamllint`)
- **MySQL** (for running the backend against a persistent local database; unit and protocol tests run cleanly with mock DLs without MySQL)

### 2. Backend Setup (`server/`)

1. Copy the environment template and fill in your local MySQL credentials:
   ```bash
   cd server
   cp .env.example .env
   ```
2. Install pinned local dev/lint/codegen tools into `server/.bin/` (and `.bin/gitversion` at root):
   ```bash
   make server-tools
   ```
3. Ensure your database exists (default `DB_DRIVER=mysql`, `DB_NAME=products_db`; set `DB_DRIVER=postgres` or `DB_DRIVER=sqlite` in `server/.env` to switch dialects). Migrations run automatically on server startup when `DB_AUTO_MIGRATE=true` (default), or you can run them via Goose CLI from the repository root:
   ```bash
   make goose-up
   make goose-status
   make goose-validate
   ```
4. Build (including Swagger generation) and start the server on `http://localhost:5001`:
   ```bash
   make server
   ```
   Swagger UI is served at `http://localhost:5001/docs/swagger/index.html`.

### 3. Frontend Setup (`client/`)

1. Install dependencies and start the Angular dev server (`http://localhost:4200`):
   ```bash
   cd client
   npm install
   npm start
   ```

---

## Common Commands

### Repository Root (`Makefile`)

| Command                                       | Purpose                                                                                           |
| --------------------------------------------- | ------------------------------------------------------------------------------------------------- |
| `make init`                                   | Install root `.bin/gitversion`, `server/.bin/*` tools, `client` npm deps, and `server` Go modules |
| `make fmt-check` / `make lint` / `make test`  | Run format checks, linters, or tests across both client and server                                |
| `make server-swaggo-check`                    | Verify `server/docs/swagger/` matches generated `swag init` output                                |
| `make build`                                  | Build both client bundle (`client-build`) and server binary (`server-build`)                      |
| `make client-promote` / `make server-promote` | Bump `client-v*` or `server-v*` SemVer tag via `.bin/gitversion`                                  |

### Frontend (`client/`)

| Command                                   | Purpose                                 |
| ----------------------------------------- | --------------------------------------- |
| `npm start`                               | Start Angular dev server                |
| `npm run build`                           | Production Angular bundle build         |
| `npm run lint`                            | Run ESLint across TS and HTML templates |
| `npm run format` / `npm run format:check` | Format or verify files with Prettier    |
| `npm run test:ci`                         | Run Vitest unit tests once              |

### Backend (run from repository root via `Makefile`)

| Command                                           | Purpose                                                                            |
| ------------------------------------------------- | ---------------------------------------------------------------------------------- |
| `make server-tools`                               | Download/install server binaries into `server/.bin/` (plus root `.bin/gitversion`) |
| `make server-swaggo` / `make server-swaggo-check` | Regenerate `server/docs/swagger/` or verify it matches generated output            |
| `make server-build`                               | Regenerate Swagger docs and build `server/.build/gas-stack-server`                 |
| `make server-fmt` / `make server-lint`            | Format Go/YAML/JSON and lint Go + YAML cleanly                                     |
| `make server-test`                                | Run unit, protocol, and other Go tests                                             |
| `make goose-up` / `make goose-down` / `make goose-status` | Apply, roll back, or inspect Goose migrations for `DB_DRIVER` (see details below)  |

### Goose Database Migrations

#### SQL Migration File Format (`server/db/migrations/*.sql`)

Create new migrations with `make goose-create NAME=<description>` and verify them with `make goose-validate`.

- **File naming**: Use a 5-digit zero-padded sequential prefix followed by a `snake_case` description and `.sql` extension (`00001_create_products_table.sql`, `00004_add_users.sql`). Keep `server/db/migrations/` strictly for `.sql` migration files (non-migration Go helpers live in `server/db/`).

```sql
-- +goose Up
-- +goose StatementBegin
CREATE TABLE IF NOT EXISTS example (
  id VARCHAR(64) PRIMARY KEY
);
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP TABLE IF EXISTS example;
-- +goose StatementEnd
```

- **Exact casing & column 1**: `-- +goose Up` and `-- +goose Down` must start at column 1 with no leading spaces, and `+goose` must be lowercase.
- **Required order**: `-- +goose Up` must come first; `-- +goose Down` is optional and must appear after the `Up` section.
- **Statement blocks**: Wrap multi-line statements, functions, or triggers in `-- +goose StatementBegin` and `-- +goose StatementEnd` so Goose does not split them prematurely on internal semicolons.

#### Makefile CLI Commands (`Makefile`)

Every `make goose-*` target first ensures `server/.bin/goose` is installed (`server-tools`), loads `server/.env` if present, resolves `DB_DRIVER` (default `mysql`, or `postgres` / `sqlite`), and builds the connection string (or uses `DB_DSN` directly if set). By default, they operate on `server/db/migrations/` (overridable via `GOOSE_MIGRATION_DIR`).

| Command                      | What it does                                                                                                                                      |
| ---------------------------- | ------------------------------------------------------------------------------------------------------------------------------------------------- |
| `make goose-up`              | Applies **all pending** `-- +goose Up` migrations in version order and records them in `goose_db_version`.                                       |
| `make goose-up-by-one`       | Applies **only the next single** pending migration (useful for stepping through migrations one at a time).                                         |
| `make goose-down`            | Rolls back **the single most recently applied** migration using its `-- +goose Down` section.                                                     |
| `make goose-redo`            | Rolls back the latest migration (`down`) and immediately re-applies it (`up`). Great for testing that a new migration's `Down` and `Up` work.     |
| `make goose-reset`           | Rolls back **all** applied migrations (`down` to version `0`), wiping the schema back to an empty state.                                          |
| `make goose-status`          | Prints a table of all migration files in `server/db/migrations/`, showing whether each is `Pending` or `Applied` (with its timestamp).            |
| `make goose-version`         | Prints the current highest applied migration version number in the database.                                                                      |
| `make goose-validate`        | Checks all `.sql` files in `server/db/migrations/` for valid Goose syntax, ordering, and `-- +goose` annotations **without** connecting to a DB.  |
| `make goose-create NAME=...` | Generates a new sequential 5-digit `.sql` file (via `goose -s`, e.g. `00004_add_users.sql`) in `server/db/migrations/` with `Up`/`Down` blocks.  |

#### Programmatic Go Functions (`server/db/migrations.go`)

These wrap `github.com/pressly/goose/v3` using `goose.NewProvider` and `//go:embed migrations/*.sql`:

| Function                                      | Purpose                                                                                                                                    |
| --------------------------------------------- | ------------------------------------------------------------------------------------------------------------------------------------------ |
| `ResolveDialect(driver string)`               | Normalizes a string (`"mysql"`, `"mariadb"`, `"postgres"`, `"postgresql"`, `"pgx"`, `"pg"`, `"sqlite"`, `"sqlite3"`) into a `goose.Dialect`. |
| `MigrationsFS()`                              | Returns the embedded `fs.FS` rooted at `migrations/`.                                                                                      |
| `NewProvider(driver, sqlDB, opts...)`         | Creates a concurrency-safe `*goose.Provider` backed by the embedded SQL migrations.                                                        |
| `NewProviderWithFS(driver, sqlDB, fsys, ...)` | Same as `NewProvider`, but accepts a custom `fs.FS` (used in tests or custom migration sets).                                              |
| `Up(ctx, driver, sqlDB, opts...)`             | Runs all pending `Up` migrations (called automatically on server startup in `server/api/v1/routes/db_setup.go` when `DB_AUTO_MIGRATE=true`). |
| `UpByOne(ctx, driver, sqlDB, opts...)`        | Applies the next single pending migration.                                                                                                 |
| `UpTo(ctx, driver, sqlDB, version, opts...)`  | Migrates forward up to and including `version` (e.g., `UpTo(ctx, "mysql", db, 2)` stops before `00003_seed_data.sql`).                     |
| `Down(ctx, driver, sqlDB, opts...)`           | Rolls back the single most recent migration.                                                                                               |
| `DownTo(ctx, driver, sqlDB, version, opts...)` | Rolls back migrations down to `version` (`0` reverts everything).                                                                          |
| `Status(ctx, driver, sqlDB, opts...)`         | Returns `[]*goose.MigrationStatus` for all embedded migrations.                                                                            |

---

## Coding Standards & Conventions

### Versioning

- Releases use **per-app SemVer git tags (`client-vX.Y.Z` and `server-vX.Y.Z`)** derived via **GitVersion** (`.bin/gitversion` via `make client-promote` / `make server-promote`), with `client/package.json` `"version"` updated to match client releases.

### File Naming & Dependency Rules

- **Frontend (`client/`)**:
  - Use `kebab-case` file names with Angular suffixes (`.component.ts/.html/.css/.spec.ts`, `.service.ts`, `.model.ts`) and `app-*` element selectors.
  - Put browser/runtime libraries in `dependencies`; put build, lint, format, type, and test tools in `devDependencies`.
- **Backend (`server/`)**:
  - Use `snake_case` files grouped by feature under `internal/<domain>/` (`*_bl.go`, `*_dl.go`, `*_dl_mock.go`, `*_types.go`, `*_test.go`) and `api/v1/routes/<domain>/` (`*_protocol_test.go`).
  - Name migrations with 5-digit prefixes (`0000N_<name>.sql`).
  - Keep Go libraries in `go.mod` and CLI/codegen tools in root `Makefile.tools`.

### TypeScript / Angular Practices

- Use strict `== null` / `!= null` comparisons rather than truthy/falsy checks (including in Angular templates: use `@let val = expr;` + `@if (val != null)` instead of truthy `@if (expr; as val)` shorthands).
- Prefer `??` over `||` for nullish defaults.
- Avoid `any`; keep types explicit and prefer `null` (`Optional<T>`) over `undefined`.
- **Always clean up RxJS subscriptions manually**: when calling `.subscribe(...)` on a service or dialog `Observable` inside a component, store the `Subscription` in a `private readonly subscriptions: Subscription[] = []` array (`const sub = ...; this.subscriptions.push(sub);`) and unsubscribe every item in `ngOnDestroy()`.
- Prefer constructor-based parameter injection (`constructor(private readonly ...)`) for standard service classes; use Angular's `inject()` function instead of `@Inject()` parameter decorators for `InjectionToken`s, Material dialog primitives (`MatDialog`, `MatDialogRef`, `MAT_DIALOG_DATA`), and functional initializers (`provideLoggingInitializer`).
- Route API requests through `HTTPService` and log with `LoggerService` instead of `console.*`.
- **Keep the initial bundle lean**: register heavy lazy-route dependencies (such as AG Grid via `registerAgGridModules()`) inside lazy components rather than `app.config.ts` so builds stay within `client/angular.json` budgets (`500kB`/`1MB`). Prefer ESM packages; only allow-list unavoidable CommonJS dependencies under `allowedCommonJsDependencies` in `client/angular.json` (see [client/AGENTS.md](client/AGENTS.md)).
- **Always declare explicit access modifiers on all TypeScript classes** (`private`, `protected`, or `public`) going forward:
  - `private`: internal class helpers, `.component.ts`-only state (`subscriptions`, injected services).
  - `protected`: state read by `.component.html` or `.component.css` (signals, `colDefs`, `data`).
  - `public` (or `input()` / `output()`): methods or API intentionally exposed outside the class/component.

### Go / Backend Practices

- Use `log/slog` instead of the stdlib `log` package outside `main.go`.
- Avoid shadowed `err` variables, use `fmt.Errorf(...)` rather than `errors.New(fmt.Sprintf(...))`, capitalize acronyms like `ID`, and omit trailing periods in error messages.
- Use `context.APIContext` helpers for request parsing/validation and `apiutils.APIReturnSuccessMsg` / `APIReturnErrorMsg` for responses.
- CORS `AllowMethods` (`server/api/v1/routes/routes.go`) configures `GET`, `POST`, `PUT`, `PATCH`, and `DELETE` (without `"OPTIONS"`, since `gin-contrib/cors` handles preflight requests automatically).
- Regenerate `server/docs/swagger/` with `make server-swaggo` rather than editing generated files by hand.
- **SQL Data Layer (`*_dl.go`) Transactions**: For uniformity and connection-pool safety, wrap every `sqlx` DL method (`Get*`, `Insert*`, `Update*`, `Delete*`) in `tx, err := p.db.BeginTxx(ctx, nil)` with a deferred rollback (`if rbErr := tx.Rollback(); rbErr != nil && !errors.Is(rbErr, sql.ErrTxDone) { ... }`) and `tx.Commit()` at the end. Even read-only `SELECT`s use the deferred rollback because `BeginTxx` pins a connection until `Commit` or `Rollback` runs; any early return (e.g., `sql.ErrNoRows`) or panic would otherwise leak the open transaction, while `Rollback()` after a successful `Commit()` is a safe no-op returning `sql.ErrTxDone`. Use `tx.Rebind` with `tx.SelectContext` / `sqlx.GetContext` / `tx.ExecContext` (and accept `sqlx.QueryerContext` in internal lookup helpers so `Get*ByID` and `Update*` share the same `SELECT` inside `tx`), and cover real SQL transactions with in-memory SQLite tests in `*_dl_test.go`.

---

## Git, Branches & Pull Requests

- **Branch Naming**: `gas-####` (never push directly to `main`).
- **PR Title**: `"[GAS-####] <feature title>"`
- **PR Description**: Briefly summarize all tasks completed in the PR, along with test commands run and screenshots for UI changes.
- **Before Requesting Review**:
  1. Formatting and linting pass cleanly on the touched side(s).
  2. Production builds succeed (`npm run build` / `make server-build`).
  3. Tests pass and UI/API behavior is verified.
  4. All CI checks in `.github/workflows/ci.yml` (`client-fmt-check`, `client-lint-check`, `client-test-check`, `server-fmt-check`, `server-lint-check`, `server-swaggo-check`, `server-test-check`, `goose-diff`, `client-build`, `server-build`) pass and a reviewer approves before merging into `main` (merges to `main` automatically run `goose-apply` and promote changed `client`/`server` tags and GitHub Releases).
