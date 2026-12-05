#!/usr/bin/env bash
# Run the Go API and Vite frontend dev server concurrently with clean shutdown.
#
# The primary checkout keeps :8080, Vite :5173, and the process default app.db.
# A linked git worktree (.git is a file) gets a deterministic API port in
# 20000-39999, a Vite port 20000 higher, and SQLite at .cache/dev/app.db.
# HTTP_ADDR, VITE_PORT, API_PROXY_TARGET, and DB_DSN win when they are set.
# DEV_ISOLATE=1 forces isolation. DEV_ISOLATE=0 forces the primary defaults.
# `scripts/dev.sh print-env` prints the resolution and does not start servers.
set -euo pipefail

usage() {
  echo "usage: scripts/dev.sh [print-env]" >&2
}

if [[ $# -gt 1 ]]; then
  usage
  exit 1
fi
mode=${1:-start}
case "$mode" in
  start | print-env) ;;
  *)
    usage
    exit 1
    ;;
esac

root=${DEV_ROOT:-$(cd "$(dirname "$0")/.." && pwd)}
root=$(cd "$root" && pwd)
cd "$root"
export GOTOOLCHAIN=local

db_pragmas='_pragma=foreign_keys(1)&_pragma=busy_timeout(5000)&_pragma=journal_mode(WAL)'

digest() {
  local value=$1
  if command -v sha1sum >/dev/null 2>&1; then
    printf '%s' "$value" | sha1sum | awk '{print $1}'
  elif command -v shasum >/dev/null 2>&1; then
    printf '%s' "$value" | shasum | awk '{print $1}'
  else
    echo "dev.sh: sha1sum or shasum is required to derive worktree ports" >&2
    return 1
  fi
}

# Turn HTTP_ADDR into a URL Vite can proxy to. A wildcard bind is not a
# connectable host, so 0.0.0.0 and :: become 127.0.0.1.
proxy_for_addr() {
  local addr=$1 host port
  case "$addr" in
    :*)
      printf 'http://127.0.0.1%s' "$addr"
      ;;
    \[*:*)
      port=${addr##*:}
      printf 'http://127.0.0.1:%s' "$port"
      ;;
    *:*)
      host=${addr%:*}
      port=${addr##*:}
      case "$host" in
        "" | 0.0.0.0 | "::" | "[::]") host=127.0.0.1 ;;
      esac
      printf 'http://%s:%s' "$host" "$port"
      ;;
    *)
      printf 'http://127.0.0.1:%s' "$addr"
      ;;
  esac
}

isolated=0
case "${DEV_ISOLATE:-auto}" in
  1 | true | TRUE | yes | YES) isolated=1 ;;
  0 | false | FALSE | no | NO) isolated=0 ;;
  auto | "")
    if [[ -f "${root}/.git" ]]; then
      isolated=1
    fi
    ;;
  *)
    echo "dev.sh: DEV_ISOLATE must be 1, 0, or auto" >&2
    exit 1
    ;;
esac

offset=0
if [[ "$isolated" -eq 1 ]]; then
  if [[ -z "${HTTP_ADDR:-}" || -z "${VITE_PORT:-}" ]]; then
    hash=$(digest "$root")
    offset=$((16#${hash:0:4} % 20000))
  fi
fi

if [[ -z "${HTTP_ADDR:-}" ]]; then
  if [[ "$isolated" -eq 1 ]]; then
    HTTP_ADDR=":$((20000 + offset))"
  else
    HTTP_ADDR=":8080"
  fi
fi

if [[ -n "${VITE_PORT:-}" ]]; then
  vite_port=$VITE_PORT
elif [[ "$isolated" -eq 1 ]]; then
  vite_port=$((40000 + offset))
else
  vite_port=5173
fi

if [[ -z "${API_PROXY_TARGET:-}" ]]; then
  API_PROXY_TARGET=$(proxy_for_addr "$HTTP_ADDR")
fi

if [[ -z "${DB_DSN+x}" && "$isolated" -eq 1 ]]; then
  DB_DSN="file:${root}/.cache/dev/app.db?${db_pragmas}"
fi

export HTTP_ADDR API_PROXY_TARGET
if [[ -n "${DB_DSN+x}" ]]; then
  export DB_DSN
fi

if [[ "$mode" == "print-env" ]]; then
  printf 'isolated=%s\n' "$isolated"
  printf 'http_addr=%s\n' "$HTTP_ADDR"
  printf 'vite_port=%s\n' "$vite_port"
  printf 'api_proxy_target=%s\n' "$API_PROXY_TARGET"
  if [[ -n "${DB_DSN+x}" ]]; then
    printf 'db_dsn=%s\n' "$DB_DSN"
  else
    printf 'db_dsn=\n'
  fi
  exit 0
fi

if [[ ! -d webui/node_modules ]]; then
  echo "[dev] installing webui dependencies..."
  pnpm --dir webui install --frozen-lockfile
fi

mkdir -p "${root}/.cache/dev"
export REQUEST_LOG_FILE="${REQUEST_LOG_FILE:-${root}/.cache/dev/requests.jsonl}"

pids=()
cleanup() {
  local code=$?
  trap - INT TERM EXIT
  for pid in "${pids[@]:-}"; do
    if kill -0 "$pid" 2>/dev/null; then
      kill "$pid" 2>/dev/null || true
    fi
  done
  wait 2>/dev/null || true
  exit "$code"
}
trap cleanup INT TERM EXIT

echo "[dev] starting Go API on ${HTTP_ADDR} (WEBUI_DIR disabled; Vite serves frontend)"
if [[ -n "${DB_DSN+x}" ]]; then
  echo "[dev] SQLite ${DB_DSN}"
fi
if command -v air >/dev/null 2>&1; then
  mkdir -p "${root}/.cache/dev/air"
  WEBUI_DIR="" air -tmp_dir "${root}/.cache/dev/air" &
else
  WEBUI_DIR="" go run ./cmd/api &
fi
pids+=("$!")

echo "[dev] starting Vite on :${vite_port} (proxying /api, /healthz, /readyz -> ${API_PROXY_TARGET})"
pnpm --dir webui dev -- --host 127.0.0.1 --port "$vite_port" --strictPort &
pids+=("$!")

wait
