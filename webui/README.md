# webui

Vite, React, TypeScript, React Router, TanStack Query (`@tanstack/react-query` + `openapi-react-query`), and Tailwind CSS, managed with pnpm. Requires Node 24 and pnpm 11 (pinned in `package.json` as `packageManager`).

## Commands

Run these from `webui/`.

```bash
pnpm install          # install dependencies
pnpm dev              # start the dev server
pnpm lint             # ESLint + guardrail self-test (layering, apiClient boundary, complexity caps)
pnpm typecheck        # tsc -b
pnpm format:check     # Prettier check (use `pnpm format` to fix)
pnpm test             # Vitest with v8 coverage thresholds, single run (`pnpm test:watch` to watch)
pnpm check            # typecheck, lint, format:check, test
pnpm build            # tsc -b, then vite build into dist/
pnpm test:e2e         # Playwright only; prefer `make test-e2e` from the repo root
```

From the repository root, `make dev` runs the Go API and Vite dev server together. A linked git worktree gets its own API port, Vite port, and SQLite file; `bash scripts/dev.sh print-env` prints them. `make check` runs all backend checks plus `make webui-check`. `make test-e2e` builds `dist/`, compiles `cmd/api` onto an ephemeral port with a temporary migrated SQLite database, and runs the browser tests in `e2e/`. Those tests fail on console errors, page errors, and axe-core violations, and write screenshots to `.cache/e2e/`.

## Calling the Go API (OpenAPI-typed + TanStack Query)

All local backend calls **must** go through `@/services/apiClient`, which wraps `openapi-fetch` and `openapi-react-query` with the generated types from `@/types/api.gen.ts` (produced from `api/openapi.yaml` by `make generate`).

Direct imports of `@/services/apiClient` (as well as `openapi-fetch` and `openapi-react-query`) are **restricted by ESLint to `src/services/` and `src/hooks/`**. Define server-state hooks in `src/hooks/` and consume those hooks from `components/`, `features/`, and `pages/`:

```ts
import { apiQueryClient } from '@/services/apiClient'

export function useHealthQuery() {
  return apiQueryClient.useQuery('get', '/healthz')
}
```

For imperative calls inside `src/services/` or `src/hooks/` (and Server-Sent Events streams), use `apiClient`, `unwrapApiResponse`, `unwrapNoContent`, `setAuthToken`, and `streamApiEvents` from `@/services/apiClient`. UI layers that inspect API failures can import `ApiError`, `getApiErrorMessage`, `getFieldErrors`, and `getApiErrorRequestId` from `@/services/apiError`. ESLint blocks direct `fetch()` and `EventSource` calls outside `src/services/apiClient.ts` and test files.

Never edit `src/types/api.gen.ts` by hand; run `make generate` from the repository root after editing Go handlers or DTOs. `make api-check` fails if generated types drift.

### Development proxy

`vite.config.ts` proxies `/api`, `/healthz`, and `/readyz` to the Go API without rewriting the path. The default target is `http://localhost:8080`, which is the backend's default `HTTP_ADDR` (`:8080`, from `internal/platform/config`). If the API listens elsewhere, set `API_PROXY_TARGET` (shell variable or `webui/.env.local`):

```bash
API_PROXY_TARGET=http://localhost:9000 pnpm dev
```

Frontend client routes must not start with `/api`, `/healthz`, or `/readyz`.

### Production

The Go API serves `dist/` itself from `WEBUI_DIR` (default `webui/dist` relative to where the API runs). Build with `pnpm build`, then start the API from the repository root. Unmatched `/api/*` paths return the API's JSON 404 instead of `index.html`. The root `Dockerfile` does both steps and ships only the API binary, migrator binary, and `dist/`. See the root README, "Frontend".

## Structure

```text
src/
  index.css      Tailwind CSS entry point and theme configuration
  app/           app setup: QueryClientProvider, router, layout + ErrorBoundary
  pages/         route-level components
  components/ui/ accessible Tailwind v4 primitives (Button, Input, Alert, Dialog, ErrorBoundary)
  hooks/         OpenAPI-typed TanStack Query & SSE hooks
  services/      OpenAPI client (apiClient.ts), QueryClient (queryClient.ts), error helpers (apiError.ts)
  types/         generated OpenAPI types (api.gen.ts) and shared domain types
  test/          Vitest setup
```

Add `features/` when there is domain UI to put in it. Feature code is imported through its `index.ts` only (`@/features/<name>`).

## Styling

Tailwind CSS v4 is wired through `@tailwindcss/vite` in `vite.config.ts` and loaded from `src/index.css` (`@import 'tailwindcss';`). Add custom design tokens with `@theme` in `src/index.css`. Prettier sorts Tailwind utility classes via `prettier-plugin-tailwindcss`.

## Layering & Complexity Guardrails

Lower layers must not import higher ones. ESLint enforces this (`import-x/no-restricted-paths`), along with `import-x/no-cycle`, the no-deep-feature-import rule, the `services/` + `hooks/` boundary on `@/services/apiClient`, and Go-matching maintainability limits:

- `max-lines-per-function`: `60` (`skipBlankLines: true`, `skipComments: true`; test files exempt)
- `complexity`: `15`
- `max-depth`: `4`
- TypeScript strictness: `no-explicit-any`, `no-non-null-assertion`, `switch-exhaustiveness-check`, `@typescript-eslint/ban-ts-comment`, plus `no-console` and `consistent-type-assertions` (`assertionStyle: 'never'`) in production `src/`
- No comments (`local/no-comments`): line, block, JSDoc, JSX, and lint-suppression comments are banned; only `/// <reference ... />`, `prettier-ignore`, and `// why: <external constraint>` are allowed

Config is in `eslint.config.js` and self-tested in `eslint.selftest.js`.

```text
types  <  services  <  hooks  <  components  <  features  <  pages  <  app
```

Use the `@/` alias for imports from `src/`.
