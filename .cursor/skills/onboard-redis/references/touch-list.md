# Redis touch list

Read this while applying `onboard-redis`. The template has no Redis client.

## Shape

```text
cmd/api
  opens database and redisclient
  service.NewHealthService(dbRepo, redisClient)
       |
       +--> repository.HealthRepository.Ping   (existing database)
       +--> repository.RedisPinger.Ping        (new)
                |
                +--> internal/platform/redisclient
```

`repository` does not import platform. `service` does not import `go-redis`.
`handler` stays on `HealthService.Ready` and does not grow a Redis type.
Depguard already forbids those imports. Keep it that way.

## Files

Create:

- `internal/repository/redis.go` — `RedisPinger`
- `internal/platform/redisclient/client.go`
- `internal/platform/redisclient/client_test.go` — miniredis

Edit:

- `internal/platform/config/config.go`
- `internal/platform/config/config_test.go`
- `internal/service/health.go`
- `internal/service/health_test.go`
- `cmd/api/main.go`
- `.golangci.yml` `persistence-only-in-platform` deny list
- `configs/app.env` (gitignored) and `configs/app.env.example`
- `scripts/dev.sh` so an existing `configs/app.env` exports `REDIS_URL` unless
  the environment already has one
- `deploy/compose.yaml`
- `.github/workflows/ci.yml` job `e2e`
- `webui/e2e/server.ts`
- `go.mod`, `go.sum`
- `AGENTS.md`, `README.md`

Leave `scripts/ai-hooks/**` alone.

## Client

```go
opt, err := redis.ParseURL(rawURL)
client := redis.NewClient(opt)
```

`Open` pings before returning. On ping failure, close the client and return the
error. `Ping` uses the caller's context. `Close` closes the go-redis client.

Suggested failures to wrap: `parse redis url`, `ping redis`, `close redis`.

miniredis test:

```text
srv := miniredis.RunT(t)
client := Open("redis://" + srv.Addr() + "/0")
Ping succeeds
srv.Close()
Ping fails
```

Do not start Docker from the unit test.

## Readiness

`NewHealthService` currently takes one `repository.HealthRepository`. Add
`repository.RedisPinger` as the second argument. Call sites are `cmd/api/main.go`
and `internal/service/health_test.go`.

`Ready`:

1. Database `Ping`. On error, `fmt.Errorf("readiness: %w", err)`.
2. Redis `Ping`. Same wrap.
3. Return `model.HealthStatus{Status: "ok"}`.

Tests, with fakes, not miniredis:

- both pings succeed
- database ping fails and Redis is not required to succeed
- Redis ping fails after the database ping succeeds

`cmd/api` defers `Close` and still returns the close error only through the
existing log-on-shutdown style used for the database. Startup fails when `Open`
fails, so a missing Redis never serves traffic.

If `run` exceeds 60 lines, extract the Redis open and defer into a helper that
`run` calls. golangci-lint `funlen` counts non-blank, non-comment lines.

## Depguard

Inside `persistence-only-in-platform`, next to the other database denies:

```yaml
- pkg: github.com/redis/go-redis
  desc: redis access belongs in internal/platform
- pkg: github.com/alicebob/miniredis
  desc: redis access belongs in internal/platform
```

Platform files are already excluded by that rule (`!**/internal/platform/**/*.go`).

## Compose

Add this service. Keep a `postgres` service and its volume if they exist.
Create the `services:` map if the file is new.

```yaml
redis:
  image: redis:7
  ports:
    - "6379:6379"
  healthcheck:
    test: ["CMD", "redis-cli", "ping"]
    interval: 5s
    timeout: 5s
    retries: 10
```

No password and no volume. The compiled default URL talks to this port.

Start with:

```bash
docker compose -f deploy/compose.yaml up -d
```

## CI

`e2e` job, beside `steps`. Merge with a Postgres service instead of replacing
the `services:` key.

```yaml
services:
  redis:
    image: redis:7
    ports:
      - 6379:6379
    options: >-
      --health-cmd "redis-cli ping"
      --health-interval 10s
      --health-timeout 5s
      --health-retries 5
```

Job env:

```yaml
REDIS_URL: redis://127.0.0.1:6379/0
```

`go-test` does not need Redis. The client tests use miniredis.

## E2E runner

`webui/e2e/server.ts` `spawnApi` env must include `REDIS_URL`. Read it from
`process.env.REDIS_URL`. If it is missing or empty, fail before `spawn` with
an error that tells the developer to start `deploy/compose.yaml` or export
`REDIS_URL`.

The child already spreads `process.env`. Set the key explicitly anyway so a
test cannot forget it.

Readiness: `GET /readyz` returns 200 before the test uses the base URL. Keep
that check if `switch-to-postgres` already added it. `/healthz` alone does not
prove Redis is up.

Do not remove `DB_DSN` / `E2E_DATABASE_URL` handling. This skill only adds Redis.

## dev.sh

If `configs/app.env` is sourced for `DB_DSN`, the same source exports
`REDIS_URL`. If Postgres has not been switched yet, source the file when it
exists, and let an already exported `REDIS_URL` win.

Start log redaction: replace the userinfo password with `***` before printing.
`print-env` may print `redis_target`, `redis_host`, `redis_port`, and
`redis_db`. Update `scripts/dev-env-selftest.sh` only if those new fields are
asserted. Do not change its database assertions while applying this skill
unless the source change broke them.

## Docs

`AGENTS.md` Project Skills does not need a second copy of this procedure. Add
an architecture bullet near the database notes:

```text
Redis: internal/platform/redisclient opens REDIS_URL. /readyz pings it through
repository.RedisPinger. Cache, session, and rate-limit use cases belong on a
repository interface implemented in internal/platform.
```

`README.md`: add `REDIS_URL` to the environment list next to `DB_DSN`. Say
`/readyz` pings Redis. The example file's comment block is the other place
operators look.

`configs/app.env.example`:

```bash
# Local dev default. A remote URL belongs in configs/app.env (gitignored).
REDIS_URL="redis://127.0.0.1:6379/0"
REDIS_TARGET="local"
```
