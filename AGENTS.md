# AGENTS.md

> **Keep this file current.** If any future PR makes a large architectural, tooling, or workflow change in `client/`, `server/`, or at the repository root, update the closest `AGENTS.md` file within that PR—and update this top-level `AGENTS.md` (and `DEVELOPMENT.md`) if shared references would otherwise become outdated.

AI Agent Context for GAS-Stack-Application-Config (Top-Level) - Full-stack template combining an Angular SPA frontend (`client/`) and a Go REST API + MySQL backend (`server/`).

## Context

The repository is split into two independent subprojects managed from their respective directories:

- `client/`: Angular TypeScript single-page application (`npm` workspace with ESLint, Prettier, Vitest, Angular Material, Tailwind CSS v4, and AG Grid).
- `server/`: Go HTTP server built with Gin, `sqlx` + MySQL, Goose database migrations, Swaggo/OpenAPI generation, and root GNU Make automation (`Makefile` + `Makefile.tools`).
- Subproject-specific guidance lives in `client/AGENTS.md` and `server/AGENTS.md`. Always consult the closest `AGENTS.md` before modifying code in that directory.

## Key Paths

| Path                       | Purpose                                                                                         |
| -------------------------- | ----------------------------------------------------------------------------------------------- |
| `AGENTS.md`                | Top-level AI agent instructions (`CLAUDE.md` and `GEMINI.md` symlink here)                      |
| `DEVELOPMENT.md`           | Human-friendly developer setup, workflow, and contribution guide                                |
| `Makefile`                 | Root orchestration (`fmt-check`, `lint`, `test`, `server-swaggo-check`, `*-build`, `*-promote`) |
| `Makefile.tools`           | Root tool installation (`.bin/gitversion` for per-app SemVer promotion)                         |
| `.github/workflows/ci.yml` | GitHub Actions CI & release pipeline (`checks`, `build`, `promote`)                             |
| `renovate.json`            | Renovate automated dependency update configuration                                              |
| `README.md`                | Repository summary                                                                              |
| `client/`                  | Angular frontend application (`client/AGENTS.md` for FE rules)                                  |
| `server/`                  | Go + MySQL backend API (`server/AGENTS.md` for BE rules)                                        |
| `.vscode/`                 | Shared VS Code workspace settings and debug launch configurations                               |

## Coding Conventions

- **Version Tagging**: Per-app SemVer git tags (`client-vX.Y.Z` and `server-vX.Y.Z`) computed via root GitVersion (`.bin/gitversion` via `make client-promote` / `make server-promote`), keeping `client/package.json` aligned on releases.
- **Formatting & Linting**: Run `make fmt-check`, `make lint`, `make test`, and `make server-swaggo-check` (or `make fmt`) from the repo root before pushing.
- **File Naming Conventions**:
  - Frontend (`client/`): `kebab-case` file names with Angular type suffixes (`.component.ts`, `.service.ts`, `.model.ts`, `.spec.ts`) and `app-*` selectors.
  - Backend (`server/`): `snake_case` Go file names grouped by domain package (`*_bl.go`, `*_dl.go`, `*_dl_mock.go`, `*_types.go`, `*_test.go`) and 5-digit sequential SQL migrations (`0000N_*.sql`; see [DEVELOPMENT.md](DEVELOPMENT.md#goose-database-migrations) and [server/AGENTS.md](server/AGENTS.md) for `make goose-*` CLI commands and `server/db/migrations.go` programmatic helpers).
- **Frontend Dependency Injection (`client/`)**: Prefer constructor-based service class injection (`constructor(private readonly ...)`); use `inject()` instead of `@Inject()` for `InjectionToken`s, Material dialog primitives (`MatDialog`, `MatDialogRef`, `MAT_DIALOG_DATA`), and functional initializers.
- **Dependency Placement**:
  - In `client/package.json`, place browser/runtime libraries in `dependencies` and build, lint, format, type, and test tools in `devDependencies`.
  - In `server/`, keep Go libraries in `go.mod` and CLI/dev binaries in the root `Makefile.tools` (installed into `server/.bin/`, with `gitversion` in root `.bin/`).
- **Language & PR Expectations**:
  - Follow `fmt`/`lint` rules cleanly with zero errors.
  - Follow JS/TS best practices: prefer explicit `== null` / `!= null` over truthy/falsy checks (including in Angular templates via `@let` + `@if (val != null)` instead of truthy `@if (...; as ...)`), use `??` instead of `||` where nullish fallback is intended, avoid `any`, prefer `null` (`Optional<T>`) over `undefined`, always declare explicit access modifiers (`private`, `protected`, or `public`) on all TS class members (`private` for internal-only state/helpers, `protected` for `.component.html`/`.component.css`-bound state, `public` / `input()` / `output()` for external API), and manually track/unsubscribe `Subscription`s in `ngOnDestroy()`.
  - Follow Go/`sqlx` backend conventions in [server/AGENTS.md](server/AGENTS.md) (including wrapping DL queries in `BeginTxx` / `defer tx.Rollback()` / `tx.Commit()` and covering both mock DLs and SQLite DL transaction tests).
  - Verify code builds into a production bundle (`npm run build`) and binary (`make server-build`), and verify functionality via automated tests or screenshots before opening a PR.
  - Work on a feature branch (never push directly to `main`), ensure all branch checks pass, and obtain PR approval before merging into `main`.

## AI-Specific Guidance

- Read the nearest `AGENTS.md` (`client/AGENTS.md` or `server/AGENTS.md`) before planning edits in that subproject.
- Keep `AGENTS.md` files (`root`, `client/`, `server/`) and `DEVELOPMENT.md` synchronized whenever tooling, scripts, or project structure change.
- Never commit `.env` secrets, `.bin/` binaries, `node_modules/`, or `.build/` outputs (verify `.gitignore` coverage when adding generated outputs).
- When creating CI workflows or repository-wide automation, keep `client` and `server` jobs decoupled so each side can validate independently.

## Commit & PR Conventions

- **Branch Naming**: `gas-####`
- **PR Title**: `"[GAS-####] <feature title>"`
- **PR Description**: Briefly describe all tasks completed in the PR, along with verification results (commands run and screenshots if UI changed).
- **GitHub CI**: `.github/workflows/ci.yml` runs Stage 1 (`client-fmt-check`, `client-lint-check`, `client-test-check`, `server-fmt-check`, `server-lint-check`, `server-swaggo-check`, `server-test-check`) → Stage 2 (`client-build`, `server-build`) → Stage 3 (`goose-diff`, plus post-merge `goose-apply` on `main`) → Stage 4 (post-merge `detect-changes` and change-filtered `client-promote` / `server-promote` releases on `main`).
