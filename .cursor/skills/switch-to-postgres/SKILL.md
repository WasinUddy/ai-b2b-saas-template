---
name: switch-to-postgres
description: >-
  Replaces this template's SQLite database with Postgres at the start of a
  derived project. Use when the user wants Postgres instead of SQLite, asks to
  switch the database, or provides a database name, user, password, host, or
  says the database is local or remote.
metadata:
  short-description: Replace SQLite with Postgres at project start
---

# Switch to Postgres

Loaded from `.cursor/skills/`, `.claude/skills/`, or `.agents/skills/` (symlinked
from `.cursor/skills/switch-to-postgres/`).

Run this once at the start of a repository created from this template, before
any shared database has applied migrations. Replace SQLite. Do not leave a
second driver behind.

Read [references/touch-list.md](references/touch-list.md) before editing. It has
the file list and the dialect traps.

## Stop before editing

Stop and ask when any of these are true:

- `database.Open` already uses `gorm.io/driver/postgres`.
- The target database has a `schema_migrations` table with one or more rows.
- The user has not confirmed every value in the next section.

A missing database, or a database with no `schema_migrations` table, is the
greenfield case. Continue.

## Gather, then confirm

Use values the user already gave. Ask only for the rest:

1. **Where** — local Docker, or a remote host.
2. **Host** — local default `127.0.0.1`.
3. **Port** — default `5432`.
4. **Database name**.
5. **User**.
6. **Password**.
7. **sslmode** — `disable` for local Docker, `require` for remote, unless the user overrides it.

Database name and user must match `[A-Za-z_][A-Za-z0-9_]*`. Reject any other
shape. Do not quote arbitrary text into `CREATE DATABASE`.

Percent-encode the password and build:

```text
postgres://<user>:<password>@<host>:<port>/<database>?sslmode=<sslmode>
```

Show host, port, database name, user, sslmode, and local-or-remote. Show the
password in that confirmation because the user just supplied it. Wait for a
yes. After that, do not put the password in a log line, a Dockerfile, a CI
workflow, or a README.

A local dev password is part of the compiled default and `deploy/compose.yaml`,
so `make dev` and `make test` work without a secret store. Say that in the
confirmation. If the user does not want that password committed, committed
files use user `app`, password `app`, and database `app`, and the real URL
lives only in `configs/app.env`.

A remote password is never a compiled default and never a compose default.

## Write configuration

`configs/app.env` is gitignored. The process does not load it until `scripts/dev.sh`
is taught to. Merge; do not drop unrelated keys. Quote the DSN because it
contains `&`.

```bash
DB_TARGET="local"   # or remote
DB_DSN="postgres://..."
DB_MAX_OPEN_CONNS="10"
```

`configs/app.env.example` gets the same keys with a placeholder password and a
one-line comment that the API does not load the file by itself.

`internal/platform/config/config.go`:

- `defaultDBDSN` is the local compose URL (`sslmode=disable`), including the
  local dev password the user agreed to commit. A remote URL is selected only
  by `DB_DSN` in `configs/app.env`.
- `defaultDBMaxOpenConns` becomes `10`.
- `config_test.go` currently expects the pool default `1` and sets
  `DB_DSN=file:test.db`. Expect `10`, and use a `postgres://` URL in the test.
  `Load` does not connect.

Tests connect with `TEST_DATABASE_URL`, then `DB_DSN`, then the local default.
Never point `go test` at the remote database.

## Prove the database is unused

Check before rewriting SQL. Pass the URL in the environment. Do not commit the
command with the password in it.

Local: add the compose service from the touch list, start it, then look for
`schema_migrations`. Create the local database if it is missing. Remote: only
check. Do not `CREATE DATABASE` on a remote server, and do not invent a second
remote database for a git worktree.

## Replace SQLite

Follow the touch list. These rules are the ones that break the build when skipped:

- Remove `github.com/glebarez/sqlite`. Open with `gorm.io/driver/postgres`.
  `go get` that module and `go mod tidy`. pgx is pure Go; keep `CGO_ENABLED=0`.
- Delete the startup `PRAGMA`s in `internal/platform/database/database.go`.
- Raw `database/sql` in `migrate.go` uses `?`. pgx rejects `?`. Use `$1`, `$2`,
  `$3`. GORM's own `db.Exec` / `db.Raw` may keep `?`.
- pgx rejects several commands in one prepared statement. `applyMigrationFile`
  and `execSeedFile` send a whole file in one `ExecContext`. Split on
  semicolons that sit outside single quotes, and run each statement in the
  same transaction. If a file contains dollar quotes (`$$`), stop and handle
  that file by hand.
- Replace `pragma_table_info` with `information_schema.columns` filtered by
  `current_schema()`. Keep the checksum column and the `TEXT` `applied_at` value.
- Error strings say `postgres`, not `sqlite`.
- In `.golangci.yml`, delete the `github.com/glebarez` and `modernc.org/sqlite`
  denies. Deny `github.com/jackc/pgx` outside `internal/platform`. The existing
  `gorm.io` deny already covers the driver.
- Keep layer direction. `cmd/api` may construct platform types. `service`,
  `handler`, and `repository` must not import the driver.
- Stay inside funlen (60 lines), complexity 15, and the 85% coverage gate.
  Do not weaken linters or coverage.

`OpenTestDB` creates schema `t_<n>` on a maintenance connection, then opens
with `search_path` in the DSN (`options=-csearch_path%3Dt_<n>`) so every pooled
connection uses it. Do not `SET search_path` on a single connection. Drop the
schema `CASCADE` from the maintenance connection on cleanup.

`database_test.go` asserts `PRAGMA foreign_keys` and a WAL file. Replace it
with a unique schema, concurrent inserts that all commit, and a foreign-key
failure. Postgres `INTEGER PRIMARY KEY` does not autoincrement; that test
already sends ids.

`migrate_test.go` uses `sqlite_master`, `pragma_table_info`, and `?` on
`sql.DB`. Use `information_schema` and `$n`.

## Dev, image, and CI

Details are in the touch list.

- `scripts/dev.sh print-env` only prints. It must not connect. Redact the
  password in the start log (`postgres://user:***@host:port/db?...`). Update
  `scripts/dev-env-selftest.sh` to the new strings. The selftest stays offline.
- A `DB_DSN` already exported in the environment wins and is never rewritten.
- `DB_TARGET=local`, and no exported `DB_DSN`: an isolated worktree (the same
  rule as today, or `DEV_ISOLATE=1`) uses database `<name>_<8 hex chars>` from
  the digest `dev.sh` already computes. On start, `docker compose exec` creates
  that database when it is missing. If compose is not running, tell the user
  the exact start command and stop.
- `DB_TARGET=remote`: use the confirmed URL unchanged on every worktree. Do not
  create a database.
- Primary checkout, local, no exported `DB_DSN`: leave the process on the
  compiled default. That URL and the URL `dev.sh` would build must match.
- Do not edit `scripts/ai-hooks/`. The SQLite file there is Cursor's plan
  database, not the app.
- `Dockerfile`: remove the scratch `file:/tmp/verify.db` run, the baked
  `/data/app.db` `DB_DSN`, and the `/data` volume that existed for that file.
  Runtime and the migrate target start only when `DB_DSN` is set. Copy
  binaries from the build stage.
- `.github/workflows/ci.yml`: add a Postgres service to the `go-test` and `e2e`
  jobs. Set `TEST_DATABASE_URL` on `go-test`. After `make test`, run
  `cmd/migrate`, then `cmd/seed`, then `cmd/seed` again against that URL.
  CI's host port is `5432` even when local compose maps a different host port.
- If `deploy/compose.yaml` already has Redis, keep that service.
- If `webui/e2e/server.ts` already passes `REDIS_URL`, keep it.

E2E uses `E2E_DATABASE_URL` as the child process `DB_DSN`. Do not fall back to
a developer `DB_DSN` that might be the remote database. `make test-e2e` defaults
`E2E_DATABASE_URL` to the local database name plus `_e2e` and creates that
database with compose when CI has not set the variable. CI sets
`E2E_DATABASE_URL` to the job's Postgres service. Delete the temp SQLite file,
`sqliteDSN`, and `assertSQLiteHeader`. `GET /readyz` returning 200 is the proof
the database accepted a connection. `e2e/**/*.ts` still has a 60-line function
cap; shrink `startApi` while removing the file check.

## Docs and future SQL

Rewrite the SQLite sentences in `README.md`, `AGENTS.md`, `webui/README.md`,
and `.cursor/skills/verify-app/SKILL.md`. The `.claude` and `.agents` copies of
that skill are symlinks. Describe Postgres, the pool default of 10, schema-per-test
`OpenTestDB`, compose, and CI. Do not describe a SQLite file or a `/data/app.db` volume.

`tools/scaffold/gen_sql.go`: store `created_at` and `updated_at` as
`TIMESTAMPTZ NOT NULL`, and use `ON CONFLICT (id) DO UPDATE`.

This template ships no domain SQL. If `migrations/*.sql` or `seeds/*.sql` exist
only in the working tree, rewrite SQLite-only syntax in place. If the file is
already in the base revision, `make schema-check` rejects the edit. Leave that
file alone and add a new migration instead. Do not edit a migration that has
been applied.

Search leftovers with:

```bash
rg -n 'sqlite|SQLite|glebarez|pragma_table_info|sqlite_master|file:app\.db' \
  -g '!webui/node_modules/**' \
  -g '!scripts/ai-hooks/**' \
  -g '!.cursor/skills/switch-to-postgres/**' \
  -g '!.claude/skills/**' \
  -g '!.agents/skills/**'
```

`rebrand-from-template` still says it skips SQLite artifact files. Leave that
sentence. It is about `*.db` files, not the engine.

## Finish

Start local Postgres, or export `TEST_DATABASE_URL` to it. Then:

```bash
make check
make test-e2e
```

Do not lower coverage, weaken golangci-lint, Spectral, or apilint, and do not
skip `make check`.

## Reference

[references/touch-list.md](references/touch-list.md)
