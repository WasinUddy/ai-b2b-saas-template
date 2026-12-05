---
name: scaffold-feature
description: >-
  Scaffolds a new full-stack CRUD resource (migration, seeds, model, repository,
  gormrepo + integration tests, service + unit tests, handler + unit tests, and
  React Query hooks + Vitest tests) with template conventions. Use when adding a
  domain resource or when the user asks to scaffold a feature.
metadata:
  short-description: Scaffold a full-stack CRUD resource
---

# Scaffold feature

Loaded from `.cursor/skills/`, `.claude/skills/`, or `.agents/skills/` (symlinked
from `.cursor/skills/scaffold-feature/`).

## Generate boilerplate

From the repository root:

```bash
make scaffold ARGS="--name <singular>"
```

Optional flags via `ARGS`: `--plural`, `--module`, `--root`, `--dry-run`, `--force`.

The generator writes 12 files:
- `migrations/NNNN_create_<plural>.sql` and `seeds/NNNN_<plural>.sql`
- `internal/model/<singular>.go` and `internal/repository/<singular>.go`
- `internal/platform/gormrepo/<singular>.go` (participating in `WithinTx`) and `<singular>_test.go` (`OpenTestDB` + cursor page-2 test)
- `internal/service/<singular>.go` and `<singular>_test.go` (100% statement + `gremlins` coverage)
- `internal/handler/<singular>.go` (`bindJSON`, `bindQuery`, `bindParams`, `clampPageSize`, `encodePageToken`/`decodePageToken`, `minimum(1) maximum(100)`) and `<singular>_test.go`
- `webui/src/hooks/use<Plural>.ts` and `webui/src/hooks/use<Plural>.test.tsx`

## Wire the API

1. **`internal/handler/router.go`** — Add `*handler.<Singular>Handler` to `Dependencies` and mount `POST`/`GET /api/v1/<plural>` and `GET`/`DELETE /api/v1/<plural>/{<paramId>}`.
2. **`cmd/api/main.go`** — Add `// @tag.name <plural>` and `// @tag.description <Singular> operations.` above `package main`, then construct `gormrepo`, `service`, and `handler`.
3. **`internal/handler/contract_test.go`** — Add contract test cases for `create<Singular>`, `list<Plural>`, `get<Singular>`, and `delete<Singular>`.

## Regenerate contracts and verify

```bash
make generate && make check
```

Build pages/features consuming `webui/src/hooks/use<Plural>.ts` and `@/components/ui` primitives (`Button`, `Input`, `Alert`, `Dialog`, `ErrorBoundary`), keeping >= 80% per-file Vitest coverage. Run `make seed` to load deterministic demo rows.
