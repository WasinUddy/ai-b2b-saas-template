# AI B2B SaaS Template — Agent Guide

Fullstack single-binary template: **Go (Fiber v2 + GORM + SQLite)** backend with an embedded **Vite + React 19 + TypeScript + Tailwind v4** frontend (`webui/`).

Every architectural, API, OpenAPI, and frontend rule is mechanically enforced. **Run `make check` before finishing.** Do not weaken linters, tests, coverage thresholds, or Spectral rules to make a change pass.

## Quick Commands

| Command | Purpose |
| --- | --- |
| `make dev` | Run Go API + Vite. Primary checkout uses `:8080` and `:5173`. A linked git worktree gets isolated ports and `.cache/dev/app.db` |
| `make generate` | Regenerate `api/swagger.yaml`, `api/openapi.yaml`, and `webui/src/types/api.gen.ts` |
| `make migrate` | Apply embedded SQLite migrations in `migrations/*.sql` |
| `make seed` | Apply migrations, then reapply idempotent `seeds/*.sql` for deterministic local and E2E data |
| `make scaffold ARGS="--name <resource>"` | Scaffold a fullstack vertical slice (`migrations`, `seeds`, `model`, `repository`, `gormrepo` + tests, `service` + tests, `handler`, and `webui/src/hooks`) |
| `make check-fast` | Fast inner-loop gate: `golangci-lint`, `apilint`, `go test -race` + 85% coverage, and `webui` typecheck/lint/format/coverage |
| `make check` | Run all checks: OpenAPI/TS drift, Spectral + self-test, migration immutability and oasdiff, golangci-lint, `apilint`, `go test -race` + 85% coverage for service, handler, and gormrepo, `webui` typecheck/lint/format/coverage/build, hook self-tests, and the dev-env self-test |
| `make vuln` | `govulncheck ./...` (CI; needs the network; not part of `make check`) |
| `make audit` | `pnpm audit` for `webui/` (CI; needs the network; not part of `make check`) |
| `make test-mutate` | gremlins mutation test of `internal/service`; efficacy must be above 80% (CI; not part of `make check`) |
| `make test-e2e` | Build `webui`, boot compiled `cmd/api` on `127.0.0.1:0` with a temporary migrated SQLite DB, and run Playwright. Fails on console errors, page errors, or axe-core violations. Screenshots and traces go to `.cache/e2e/` |

`mise.toml` and `.devcontainer/` pin Go 1.26.11, Node 24, and pnpm 11.25.0. Spectral is the local `webui` package `@stoplight/spectral-cli`, not `npx`.

## Backend Architecture (`cmd/`, `internal/`, `migrations/`)

Layer direction is strictly enforced by `depguard` in `.golangci.yml`:

```text
cmd/api  -->  handler / middleware  -->  service  -->  repository  <--  platform (gormrepo, database, config)
                                            |               |                     |
                                            +---------------+---------------------+-->  model
```

- `internal/model`: pure domain structs and sentinel errors (`ErrX`). **No `json` or GORM tags** (`apilint` `model-no-wire-tags`).
- `internal/repository`: data-access interfaces only, including `repository.Transactor` (`WithinTx(ctx, fn)`) for atomic multi-repository units of work.
- `internal/service`: business logic depending only on `repository` and `model`. No Fiber, GORM, SQL, or `log`. Must keep **>= 85% statement coverage** (unit test with fake repositories).
- `internal/platform/gormrepo`: GORM implementations using private DB record structs and `dbFromContext(ctx, r.db)` (so repositories participate in `gormrepo.NewTransactor(db).WithinTx`); include `var _ repository.X = (*X)(nil)`. `database.Open` bounds SQLite's writer pool (`DB_MAX_OPEN_CONNS=1` by default) and sets `foreign_keys=ON`, `busy_timeout=5000`, and `synchronous=NORMAL`. Integration tests use `OpenTestDB`, which applies `migrations.Files` to an isolated in-memory SQLite database. This package stays at **>= 85% statement coverage**.
- `internal/handler`: thin Fiber adapters, request/response DTOs, swag annotations, cursor helpers (`clampPageSize`, `encodePageToken`, `decodePageToken`), security middleware (`helmet`, `HTTP_BODY_LIMIT`, optional `CORS_ALLOW_ORIGINS`), and route wiring. This package stays at **>= 85% statement coverage**.
  - Bind inputs only via `bindJSON` / `bindQuery` / `bindParams`; write JSON only via `respond` / `noContent` (`forbidigo` bans `c.JSON`, `c.BodyParser`, `c.QueryParser`, `c.ParamsParser`, `fiber.Map`, `fmt.Print*`).
  - Request/Params DTO fields must have explicit `json`/`query`/`params` and `validate` (`required` or `omitempty`) tags matching in `json` and `validate` (`apilint` `dto-explicit-fields`).
  - Every exported handler method must have `@Router`, `@Success`, and `@Failure ... ErrorResponse` annotations.
- `internal/middleware`: Fiber middleware (`RequestID`, `Logger`, `RequireAuth`). Every response carries `X-Request-Id`, every `ErrorResponse` includes `error.requestId`, and `REQUEST_LOG_FILE` tees structured JSON logs (`.cache/dev/requests.jsonl` in `make dev`, `.cache/e2e/requests-*.jsonl` in `make test-e2e`).
- **Errors & logging**: Never log inside `model`, `repository`, `service`, or `platform`. Return wrapped errors (`fmt.Errorf("context: %w", err)`). Never drop `err` inside `if err != nil` (`apilint` `error-cause`). `handler.NewErrorHandler` logs every failure once at the HTTP edge.
- **No comments (`apilint` `no-comments`)**: Prose, doc, banner, and commented-out code comments are mechanically banned across Go (`revive` `exported` and `package-comments` are disabled). Only `//go:...`, `//nolint:<linter> // reason`, Swag `// @...` lines in `cmd/api/main.go` and `internal/handler`, generated file headers, and `// why: <external constraint>` (solely for unchangeable third-party/platform/protocol quirks) are permitted.
- **Complexity caps**: max 60 lines / 40 statements per function (`funlen`), cyclomatic & cognitive complexity <= 15, nesting <= 4, max 5 args, max 3 return values. Any `//nolint:<linter> // reason` must name the linter and explain why.

## API Contract, Streaming (SSE), and Webhooks

Full HTTP rules are in [docs/api-design.md](docs/api-design.md) and enforced by `.spectral.yaml`:

- Public routes live under `/api/vN/...` with lowercase kebab-case plural nouns (`/api/v1/bookings/{bookingId}`). Only `/healthz` and `/readyz` stay at root.
- JSON fields and params are camelCase; errors always use `ErrorResponse` (`{"error":{"code","message","details"}}`).
- List endpoints use cursor pagination (`pageSize <= 100`, `pageToken`, `{ items, nextPageToken }`).
- **SSE / Real-time streaming**:
  - Annotate with `@Produce text/event-stream`, `@Success 200 {string} string "SSE event stream"`, and `@Failure` with `ErrorResponse`.
  - Both `GET` (e.g. `/api/v1/events`) and `POST` (e.g. `/api/v1/chats/{chatId}/stream`) are supported.
  - Validate auth and DTOs *before* calling `streamSSE` (`internal/handler/sse.go`) so failures return JSON `ErrorResponse`.
  - WebSocket upgrade routes may declare `101` when marked with `x-realtime: websocket`.
- **Webhooks**: Mount under `POST /api/v1/webhooks/{provider}` returning `202` (or `200`/`204`), read raw bytes with `c.Body()` for signature checks.

## OpenAPI-First Frontend (`webui/`)

- **All local backend calls MUST go through `@/services/apiClient`** (`apiClient`, `apiQueryClient`, `unwrapApiResponse`, `unwrapNoContent`, `streamApiEvents`, `setAuthToken`), typed from the auto-generated `@/types/api.gen.ts`.
- **Server state uses TanStack Query (`@tanstack/react-query` + `openapi-react-query`)**: `App.tsx` mounts `QueryClientProvider` with `queryClient` from `@/services/queryClient`, and `src/hooks/` exposes typed `apiQueryClient` hooks (e.g. `useHealthQuery` / `useReadinessQuery` in `@/hooks/useHealth`, consumed by `HomePage.tsx`). `webui/vite.config.ts` proxies `/api`, `/healthz`, and `/readyz` in `make dev`. Shared error helpers (`ApiError`, `getApiErrorMessage`, `getFieldErrors`, `getApiErrorRequestId`) live in `@/services/apiError` so UI layers never need `@/services/apiClient`. Accessible Tailwind v4 primitives (`Button`, `Input`, `Alert`, `Dialog`, `ErrorBoundary`) live in `@/components/ui`.
- ESLint (`webui/eslint.config.js`, verified by `webui/eslint.selftest.js`) forbids calling `fetch` or `EventSource` directly outside `webui/src/services/apiClient.ts` and test files, **restricts direct `@/services/apiClient` (plus `openapi-fetch` / `openapi-react-query`) imports to `webui/src/services/` and `webui/src/hooks/`**, **bans comments (`local/no-comments` and `@typescript-eslint/ban-ts-comment`, allowing only `/// <reference ... />`, `prettier-ignore`, and `// why: <external constraint>`)**, and enforces TypeScript best practices (`no-explicit-any`, `no-non-null-assertion`, `switch-exhaustiveness-check`, plus `no-console` and `consistent-type-assertions` with `assertionStyle: 'never'` in production `src/`).
- Never hand-edit `api/swagger.yaml`, `api/openapi.yaml`, or `webui/src/types/api.gen.ts`. Always run `make generate` (also triggered automatically by the post-edit hook after backend Go edits).
- **Frontend layer direction** (enforced by ESLint):
 `types < services < hooks < components < features < pages < app`
- **Frontend complexity caps** (enforced by ESLint, matching Go `.golangci.yml`): `max-lines-per-function <= 60` (`skipBlankLines` + `skipComments`, test files exempt), `complexity <= 15`, `max-depth <= 4`.
- Import features only through their barrel (`@/features/<name>`). No `any`, no circular imports.

## Database Migrations & Docker

- Add numbered SQLite SQL files to `migrations/` (e.g. `migrations/0002_create_projects.sql`). `gorm.AutoMigrate` is never used.
- Do not edit a committed or applied `migrations/*.sql` file. `schema_migrations.checksum` stores SHA-256, and `Migrate` fails if those bytes change. `make schema-check` (part of `make check` and CI) rejects a git diff that modifies or deletes a committed migration. Add the next numbered file instead.
- `migrations/embed.go` embeds `*.sql` into the Go binaries.
- `cmd/api` automatically applies pending migrations on startup (`DB_AUTO_MIGRATE=true` by default), so Docker users simply mount `-v mydata:/data` and run.
- `Dockerfile` verifies all migrations and idempotent seeds (running `/out/seed` twice) in its `migrate-verify` stage during build and exposes a standalone `migrate` target (`cmd/migrate`) for init-container deployments (`DB_AUTO_MIGRATE=false`).
- `make seed` runs migrations, then reapplies every idempotent `seeds/*.sql` file. Seed fixtures are not checksum-locked. Use fixed keys and `ON CONFLICT DO UPDATE`. Do not put demo rows in `migrations/`. The template ships no domain seed data.
- CI runs `oasdiff breaking` against the base revision's `api/openapi.yaml` and fails on breaking changes.

## Optional Auth Middleware

- `internal/middleware/auth.go` provides a generic `RequireAuth(verifier, enabled)` middleware and `AuthClaims(c)` helper backed by `model.AuthClaims` and `model.ErrInvalidToken`.
- It is **disabled by default** (`AUTH_ENABLED=false`), passing requests through unchanged until a project needs authentication.
- No opinionated user/password schema or auth endpoints are pre-installed. When a project needs auth, implement `middleware.TokenVerifier` (user/password JWT, sessions, OAuth/OIDC, or API keys), wire it in `cmd/api/main.go`, mount protected route groups with `deps.AuthGuard` in `internal/handler/router.go`, and set `AUTH_ENABLED=true`.

## Project Skills (`.cursor/skills/`, `.claude/skills/`, `.agents/skills/`)

- **rebrand-from-template** (`scripts/rebrand-from-template.sh`): Rebrands Go module path, OpenAPI metadata, web UI title, `README.md`, and `AGENTS.md` after creating a new repo from [ai-b2b-saas-template](https://github.com/WasinUddy/ai-b2b-saas-template). Finish with `make generate && make check`.
- **switch-to-postgres**: Replaces SQLite with Postgres at the start of a derived project. The agent asks for database name, user, password, host, and whether the server is local Docker or remote, then rewrites the driver, tests, Docker, and CI. Finish with `make check` and `make test-e2e`.
- **onboard-redis**: Wires a Redis client, `REDIS_URL`, and a `/readyz` ping at the start of a derived project. The agent asks for host, port, password, and whether Redis is local Docker or remote. Cache, session, and rate-limit features stay out of this skill. Finish with `make check`.
- **scaffold-feature** (`make scaffold ARGS="--name <resource>"`): Generates a boilerplate-free 12-file vertical slice across SQL migrations, idempotent seeds, `model`, `repository`, `gormrepo` (+ integration test), `service` (+ unit test), `handler` (+ unit test), and `webui/src/hooks` (+ Vitest suite). All skills in `.claude/skills/` and `.agents/skills/` are relative symlinks to `.cursor/skills/`.
- **verify-app**: End-to-end runtime verification playbook (`scripts/dev.sh print-env`, `make seed`, `make test-e2e`, and `.cache/e2e/` failure artifacts).

## Adding a Fullstack Feature (Checklist)

1. Add domain types in `internal/model` (no `json` tags) and repository interface in `internal/repository`.
2. Add a new numbered SQL migration in `migrations/` (never edit one that is already committed or applied) and GORM implementation in `internal/platform/gormrepo`. Cover the SQL with `OpenTestDB` (real in-memory SQLite plus `migrations.Files`). Put repeatable demo rows in `seeds/` and load them with `make seed`.
3. Add the use case in `internal/service` with fake-repo unit tests (>= 85% coverage).
4. Add request/response DTOs, swag annotations, and Fiber handlers in `internal/handler`; wire routes in `internal/handler/router.go` and dependencies in `cmd/api/main.go`.
5. Run `make generate` to update `api/swagger.yaml`, `api/openapi.yaml`, and `webui/src/types/api.gen.ts`.
6. Add contract test cases in `internal/handler/contract_test.go`.
7. Build the frontend UI in `webui/src/`: add TanStack Query hooks in `webui/src/hooks/` backed by `apiQueryClient` / `apiClient` / `streamApiEvents` from `@/services/apiClient`, consume those hooks from `components/`, `features/`, and `pages/` (respecting layer and complexity guardrails), and add Vitest tests. `@vitest/coverage-v8` enforces 80% statement, branch, function, and line coverage per file.
8. Run `make check` and fix violations that come from your changes before stopping. If a failure belongs to another agent editing the repo at the same time, leave it for that agent.

## Agent Hooks

Cursor (`.cursor/hooks.json`), Claude Code (`.claude/settings.json`), and Codex (`.codex/hooks.json`) all run:
- **Post-edit hook** (`scripts/ai-hooks/post-edit.sh`): formats edited Go (`gofmt`, `swag fmt`) and `webui/` files (Prettier), and regenerates OpenAPI specs + `webui/src/types/api.gen.ts` after backend Go edits.
- **Stop hook** (`scripts/ai-hooks/stop-check.sh`): fingerprints Go, OpenAPI, migrations, Dockerfile, and `webui/` files, runs `make check`, and sends a failure back to the agent that owns it (capped at 3 retries). A failure in another live agent's files is not handed back. The follow-up tells the agent to fix its own files and leave the rest.
