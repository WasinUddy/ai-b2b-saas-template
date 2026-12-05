---
name: verify-app
description: >-
  End-to-end verification of the running app: isolated dev env, health probes,
  X-Request-Id JSON log correlation, Playwright E2E with axe-core, and evidence
  collection. Use before release, after large changes, or when smoke-testing.
metadata:
  short-description: Verify dev, health, request logs, and E2E gates
---

# Verify app

Loaded from `.cursor/skills/`, `.claude/skills/`, or `.agents/skills/` (symlinked
from `.cursor/skills/verify-app/`).

Production-grade verification: launch an isolated stack, prove readiness,
drive E2E with accessibility and console gates, correlate any errors via
`X-Request-Id`, collect evidence, then shut down safely.

## Launch

Resolve ports and database paths without guessing:

```bash
scripts/dev.sh print-env
```

Primary checkout uses API `:8080`, Vite `:5173` (proxying `/api`, `/healthz`,
and `/readyz`), and default `app.db`. Linked git worktrees get deterministic
high ports, `.cache/dev/app.db`, `.cache/dev/air`, and `.cache/dev/requests.jsonl`.

Seed deterministic data when needed:

```bash
make seed
```

## Doctor

With `make dev` running, verify both the Go API and Vite dev proxy:

```bash
curl -fsS -i "http://127.0.0.1:${HTTP_ADDR#*:}/readyz"
curl -fsS -i "http://127.0.0.1:${VITE_PORT}/readyz"
```

Every response includes `X-Request-Id`, and any error body includes
`error.requestId` matching `.cache/dev/requests.jsonl` (`rg <requestId> .cache/dev/requests.jsonl`).

## Drive

Run the full E2E gate (builds `webui`, compiles `cmd/api` on `127.0.0.1:0` with
a temporary migrated SQLite DB, and runs Playwright + `@axe-core/playwright`):

```bash
make test-e2e
```

Failures include console errors, page errors, or axe-core violations. Never mute
gates to pass.

## Evidence

| Path | Contents |
| --- | --- |
| `.cache/e2e/test-results` | Failure screenshots and Playwright traces |
| `.cache/e2e/report` | HTML report |
| `.cache/e2e/api-*.log` | Human-readable API stdout/stderr |
| `.cache/e2e/requests-*.jsonl` | Structured JSON request & error logs keyed by `request_id` |

## Cleanup

Stop only processes you started (`kill <pid>` for recorded PIDs — never `pkill`
or broad pattern kills that hit sibling agents or worktrees).
