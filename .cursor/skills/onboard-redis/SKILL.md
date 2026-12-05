---
name: onboard-redis
description: >-
  Wires Redis into this template at the start of a derived project: platform
  client, REDIS_URL, and a readiness ping. Use when the user wants to add or
  onboard Redis, or provides a Redis host, port, password, username, or says
  Redis is local or remote.
metadata:
  short-description: Add Redis client and readiness at project start
---

# Onboard Redis

Loaded from `.cursor/skills/`, `.claude/skills/`, or `.agents/skills/` (symlinked
from `.cursor/skills/onboard-redis/`).

Run this at the start of a repository created from this template. Add a Redis
client, configuration, and a `/readyz` ping. Do not add sessions, a rate
limiter, or a cache API. Later cache, session, and rate-limit code goes through
a repository interface implemented in `internal/platform`.

Read [references/touch-list.md](references/touch-list.md) before editing.

## Stop before editing

Stop and ask when either of these is true:

- `internal/platform/redisclient` already exists, or `REDIS_URL` is already loaded.
- The user has not confirmed every value in the next section.

## Gather, then confirm

Use values the user already gave. Ask only for the rest:

1. **Where** — local Docker, or a remote host.
2. **Host** — local default `127.0.0.1`.
3. **Port** — default `6379`.
4. **Username** — optional. Empty when they have none.
5. **Password** — optional. Empty when they have none.
6. **DB index** — default `0`. It must be an integer from 0 through 15.
7. **TLS** — off for local Docker (`redis://`). On for remote (`rediss://`), unless they override it.

Percent-encode the user and password. Build one URL. `github.com/redis/go-redis/v9` `ParseURL` is the only parser. Do not fill `redis.Options` by hand.

```text
redis://127.0.0.1:6379/0
redis://:password@127.0.0.1:6379/0
rediss://user:password@cache.internal:6379/0
```

Show host, port, database index, username if any, TLS, and local-or-remote.
Say whether a password is set. Show the password in that confirmation because
the user just supplied it. Wait for a yes. After that, do not write the
password into a log line, a Dockerfile, a CI workflow, or a README.

The compiled default is the passwordless local URL `redis://127.0.0.1:6379/0`.
CI uses that same URL against a passwordless `redis:7` service. A remote URL,
and any local password, live only in gitignored `configs/app.env`.

## Write configuration

Merge into `configs/app.env`. Do not drop `DB_DSN` or other keys. Quote the URL.

```bash
REDIS_TARGET="local"   # or remote
REDIS_URL="redis://127.0.0.1:6379/0"
```

`configs/app.env.example` documents `REDIS_URL` and `REDIS_TARGET` with the
local placeholder and a comment that the process does not load the file until
`scripts/dev.sh` sources it.

`internal/platform/config/config.go`:

- Add `RedisURL string` to `Config`.
- Default `redis://127.0.0.1:6379/0` when `REDIS_URL` is unset.
- Reject an empty resolved URL the same way an empty `DB_DSN` is rejected.
- `config_test.go` covers the default, an explicit URL, and an empty `REDIS_URL`.

`scripts/dev.sh` must source `configs/app.env` when the file exists, without
overriding a `REDIS_URL` the user already exported. Do not rewrite a Redis URL
for a git worktree. One local Redis is shared. Do not print the raw URL on
start. Print host, port, database index, and TLS, with the password redacted.

If `switch-to-postgres` already taught `dev.sh` to source `configs/app.env`,
extend that path. Do not remove its `DB_DSN` behavior.

## Wire the client

Package `internal/platform/redisclient`:

- `Open(rawURL string) (*Client, error)` parses the URL, pings with a short
  timeout, and closes the client if the ping fails.
- `Ping(ctx)` and `Close()`.
- `var _ repository.RedisPinger = (*Client)(nil)`.

Add the interface next to the health contract. `service` and `handler` must
not import `go-redis` or this package.

```go
type RedisPinger interface {
    Ping(ctx context.Context) error
}
```

`HealthService` takes the existing database repository and a `RedisPinger`.
`Ready` pings the database first, then Redis. Wrap both failures with
`readiness:`. Update `internal/service/health_test.go` so each failure path
is covered. `cmd/api` opens Redis after config load, closes it on the way out
the same way it closes the database, and passes it to `NewHealthService`.

`run` in `cmd/api/main.go` is already near the 60-line function cap. If adding
Redis pushes it over, move the open into a helper. Keep complexity at or below
15. Do not log `REDIS_URL`.

Depguard: deny `github.com/redis/go-redis` outside `internal/platform`. A test
dependency on `github.com/alicebob/miniredis/v2` stays in
`internal/platform/redisclient`. Deny that module outside platform too.

`go get github.com/redis/go-redis/v9` and
`go get github.com/alicebob/miniredis/v2`, then `go mod tidy`.

Unit tests dial miniredis. They must not need a running Redis, so `make check`
stays offline for this package. Cover a successful ping and a closed server.

## Compose, CI, and E2E

Add a `redis` service to `deploy/compose.yaml`. Create the file if the Postgres
skill has not. If `postgres` is already there, keep it.

Local compose is passwordless `redis:7` on host port `6379`, matching the
compiled default. Do not put a remote password in the compose file. If the
user insisted on a local password, document that `REDIS_URL` in `configs/app.env`
is what `make dev` must export, and leave the committed default passwordless
so CI does not need that password.

On the `e2e` job in `.github/workflows/ci.yml`, add a Redis service and:

```yaml
REDIS_URL: redis://127.0.0.1:6379/0
```

Keep a Postgres service that is already on that job.

`webui/e2e/server.ts` passes `REDIS_URL` into the API process. When the
variable is missing, throw a message that names compose and the e2e job.
`GET /readyz` must return 200, because `/healthz` does not ping Redis. Keep
an existing `DB_DSN` or `E2E_DATABASE_URL` setup. `e2e/**/*.ts` still has a
60-line function cap.

`make dev` and `/readyz` use the real URL. A down Redis fails startup and
readiness.

## Document the boundary

In `AGENTS.md`, add a short Redis bullet: the client lives in
`internal/platform/redisclient`, `/readyz` pings it, and cache, session, and
rate-limit features must be a `repository` interface with a platform
implementation. Do not build those features in this skill.

Mention `REDIS_URL` where `README.md` and `configs/app.env.example` list
environment variables. `/readyz` pings Redis as well as the database.

## Finish

```bash
make check
```

When Redis is up, also run `make test-e2e` so the spawned API gets `REDIS_URL`
and `/readyz` passes. Do not lower coverage or weaken linters.

## Reference

[references/touch-list.md](references/touch-list.md)
