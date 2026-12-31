# GAS-Stack-Application-Config

> A full-stack **G**o + **A**ngular + **S**QL (`GAS`) application template combining an Angular SPA frontend, a Go REST API + MySQL backend, and ready-to-use formatting, linting, testing, and CI/CD release workflows.

## Goals

- **Primary Goal:** Provide a clean, batteries-included full-stack foundation (`client/` + `server/`) with strict type safety, structured logging, database migrations, and automated quality gates out of the box.
- **Secondary Goal:** Demonstrate end-to-end CRUD workflows, mock-backed unit/protocol testing, OpenAPI/Swagger generation, and independent client/server SemVer CI/CD pipelines.

## Overview

- **Tech Stack:**
  - **`Client` (`client/`):** Angular 21, TypeScript, Angular Material, Tailwind CSS v4, AG Grid, RxJS, Pino, ESLint 9, Prettier, Vitest.
  - **`Server` (`server/`):** Go, Gin, `sqlx` + MySQL (with mock data-layer fallback), Goose migrations, Swaggo/OpenAPI, `golangci-lint` v2, `yamlfmt`, `yamllint`, `jq`.
  - **`Tooling & CI/CD`:** Root GNU `Makefile` + `Makefile.tools`, GitVersion per-app releases (`client-v*` / `server-v*`), Renovate (`renovate.json`), and GitHub Actions (`.github/workflows/ci.yml`).
- **Included Examples:**
  - **Grocery Products (`/components/product`, `/api/v1/products`):** Full CRUD interface with AG Grid, Reactive Forms dialogs, validation, and BL/DL persistence.
  - **Space Launch Grid (`/components/space-grid`, `/api/v1/space-grid`):** Interactive AG Grid table, detail/edit dialogs, and REST API endpoints.
  - **API Docs & Logging:** Auto-generated Swagger UI (`http://localhost:5001/docs/swagger/index.html`) and structured JSON logging (`internal/services/log` + Pino).
- **Developer Guide:** See [DEVELOPMENT.md](./DEVELOPMENT.md) and the scoped [AGENTS.md](./AGENTS.md) files ([client/AGENTS.md](./client/AGENTS.md), [server/AGENTS.md](./server/AGENTS.md)) for setup, `Makefile` targets, coding standards, and PR conventions.

## Getting Started

```bash
# Install npm/Go dependencies and pinned CLI tools
make init

# Optional: configure local MySQL credentials and apply migrations
# (if MySQL is unavailable, the server falls back to in-memory mock data)
cp server/.env.example server/.env
make goose-up

# Start client (http://localhost:4200) and server (http://localhost:5001)
make client
make server
```

For full build, formatting, linting, testing, Swagger generation, and contribution guidelines, please see [DEVELOPMENT.md](./DEVELOPMENT.md).
