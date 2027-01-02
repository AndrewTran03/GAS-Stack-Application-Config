# AGENTS.md

> **Keep this file current.** If any future PR makes a large architectural, tooling, or convention change in `client/`, update this `AGENTS.md` within that PR—and also update the top-level `AGENTS.md` (and `DEVELOPMENT.md`) if shared references would otherwise become outdated.

AI Agent Context for GAS-Stack-Application-Config (Client) - Browser SPA built with Angular 21, TypeScript (~5.9), Angular Material, Tailwind CSS v4, AG Grid, RxJS, Pino logging, ESLint 9, Prettier, and Vitest.

## Context

The frontend is a standalone-component Angular application under `client/src/app/`:

- `components/`: Routed feature views, modal dialogs, and UI cell/layout subcomponents.
- `shared/`: Cross-cutting client infrastructure organized by role (`services/` for HTTP transport, feature APIs, and display modals; `models/` for TypeScript data/payload types; `logging/` for Pino structured logging; `utils/` for shared helpers and dialog styling; `types.ts` for shared utility types such as `Optional<T>`).
- Top-level `app.*` files configure routing (`app.routes.ts`), application providers (`app.config.ts`), and root shell layout.

## Key Paths

| Path                    | Purpose                                                                                          |
| ----------------------- | ------------------------------------------------------------------------------------------------ |
| `AGENTS.md`             | Client AI agent rules (`CLAUDE.md` and `GEMINI.md` symlink here)                                 |
| `package.json`          | Dependencies, devDependencies, and `npm` scripts (`start`, `build`, `lint`, `format`, `test:ci`) |
| `angular.json`          | Angular CLI build/serve/test configuration and component schematic defaults                      |
| `tsconfig.json`         | Strict TypeScript compiler and Angular template type-checking settings                           |
| `eslint.config.mjs`     | ESLint 9 flat config using `@andrewt03/eslint-typescript-rules` and Angular plugins              |
| `.prettierrc.json`      | Prettier formatting rules (`doubleQuote`, `trailingComma: "none"`, `printWidth: 80`)             |
| `src/main.ts`           | Angular browser bootstrap entry point                                                            |
| `src/app/app.config.ts` | Root providers (router, HTTP client, logger initializer, animations)                             |
| `src/app/app.routes.ts` | Top-level application route configuration                                                        |
| `src/app/components/`   | Feature components, dialogs, and reusable UI components                                          |
| `src/app/shared/`       | Shared `services/`, `models/`, `logging/`, `utils/`, and `types.ts`                              |

## Coding Conventions

### Version Tagging

Releases follow per-app SemVer git tags (`client-vX.Y.Z`) computed via root GitVersion (`.bin/gitversion` via `make client-promote`), with `package.json` `"version"` kept in sync on release bumps.

### Formatting & Linting

- Format with `npm run format` and verify with `npm run format:check` (Prettier).
- Lint with `npm run lint` (`eslint . --report-unused-disable-directives`); fix issues cleanly rather than adding `eslint-disable` comments without justification.
- Component selectors must be `kebab-case` using the `app` prefix; directives use `app` in `camelCase`.

### File Naming Conventions

- Use `kebab-case` file names with Angular type suffixes (`.component.ts`, `.component.html`, `.component.css`, `.component.spec.ts`, `.service.ts`, `.model.ts`).

### Dependency Placement (`package.json`)

- Put runtime libraries shipped to the browser (`@angular/*`, `rxjs`, `ag-grid-angular`, `pino`, `tslib`) in `dependencies`.
- Put CLI tooling, compilers, type definitions, linters, formatters, and test runners (`@angular/cli`, `typescript`, `eslint*`, `prettier`, `tailwindcss`, `vitest`, `jsdom`) in `devDependencies`.

### TypeScript Best Practices

- Use strict `== null` / `!= null` checks rather than truthy/falsy checks (including in Angular HTML templates: avoid truthy `@if (expr; as val)` shorthands and use `@let val = expr;` + `@if (val != null)` instead).
- Prefer `??` over `||` for nullish fallbacks.
- Avoid `any`; type inputs, responses, and callbacks explicitly.
- Prefer `null` (and `Optional<T>` from `src/app/shared/types.ts`) over `undefined`.
- Always declare an explicit access modifier (`private`, `protected`, or `public`) on all TypeScript class members going forward (never leave class fields/methods implicitly public).

### Angular & RxJS Best Practices

- **Dependency Injection**: Prefer constructor-based parameter injection (`constructor(private readonly service: MyService) {}`) for standard service classes and Angular providers (e.g., `HTTPService`, `ProductService`, `SpaceGridService`, `ProductComponent`, `SpaceGridComponent`). Use Angular's `inject()` function instead of `@Inject()` parameter decorators when injecting `InjectionToken`s or Material dialog primitives (such as `MatDialog`, `MatDialogRef`, and `MAT_DIALOG_DATA` in `DisplayService` and dialog/modal components), as well as inside functional initializers (`provideLoggingInitializer`).
- **Observable Subscriptions & Manual Cleanup**: Whenever a service method (or other `Observable` source such as `MatDialogRef.afterClosed()`) requires `.subscribe(...)` in a component:
  1. Declare `private readonly subscriptions: Subscription[] = [];` on the component.
  2. Capture every subscription in `const sub = ...` and push it into `this.subscriptions`.
  3. Implement `OnDestroy` (`ngOnDestroy()`) to manually unsubscribe from every entry:

     ```ts
     const sub = this.myService.getItems().subscribe({
       next: (items) => { ... },
       error: (error: unknown) => { ... }
     });
     this.subscriptions.push(sub);

     ngOnDestroy() {
       for (const subscription of this.subscriptions) {
         subscription.unsubscribe();
       }
     }
     ```

- **Lazy Grid Registration & Bundle Budgets**: Do not import `AllCommunityModule` or call `ModuleRegistry.registerModules(...)` eagerly in `src/app/app.config.ts`. Call `registerAgGridModules()` (`src/app/shared/utils/ag-grid.ts`) inside lazy-loaded grid components instead so AG Grid stays in a lazy chunk and the initial bundle remains under `angular.json` budgets (`500kB` warning / `1MB` error).
- **CommonJS Dependencies**: Prefer ESM browser packages; if an intentional CommonJS dependency (such as `pino`) triggers an optimization bailout warning, acknowledge it in `angular.json` under `architect.build.options.allowedCommonJsDependencies` rather than raising or ignoring warnings globally.
- **Component Member Visibility**: Always specify `private`, `protected`, or `public` explicitly:
  - `private`: `.component.ts`-only internals (`subscriptions`, injected services, private helpers, form-only controls not referenced in templates).
  - `protected`: state read by `.component.html` or `.component.css` (signals, `colDefs`, `data`, template-bound `FormGroup`/controls).
  - `public` (or `input()` / `output()`): methods or API intentionally exposed outside the component.

### PR Expectations

- Passes `npm run format:check`, `npm run lint`, and builds cleanly (`npm run build`).
- Functional behavior verified via unit tests (`npm run test:ci`) and UI screenshots when applicable.
- Developed on a feature branch (never push directly to `main`), with all CI checks passing and PR approval before merging.

## AI-Specific Guidance

- Keep HTTP calls centralized in `HTTPService` (`src/app/shared/services/api.service.ts`) using its `{ response } | { error }` handling and modal/logger patterns rather than calling `HttpClient` directly in feature components.
- Use `LoggerService` (`src/app/shared/logging/logging.service.ts`) rather than `console.*` calls in application and service code.
- Use `matDialogStyleProperties` (`src/app/shared/utils/dialog-properties.types.ts`) and `DisplayService` when opening dialogs or error modals.
- Run `npm run lint` and `npm run format:check` after TypeScript/HTML/CSS edits.

## Commit & PR Conventions

- **Branch Naming**: `gas-####`
- **PR Title**: `"[GAS-####] <feature title>"`
- **PR Description**: Briefly summarize all frontend tasks completed in the PR (plus screenshots for UI changes).
- **GitHub CI**: Trigger independent `client-*` jobs (e.g., `client-lint`, `client-format`, `client-build`, `client-test`) on every non-`main` branch push.
