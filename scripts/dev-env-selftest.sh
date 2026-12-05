#!/usr/bin/env bash
# Lock worktree port and SQLite selection in scripts/dev.sh.
set -euo pipefail

if command -v git >/dev/null 2>&1; then
  # shellcheck disable=SC2046
  unset $(git rev-parse --local-env-vars)
fi

root=$(cd "$(dirname "$0")/.." && pwd)
dev=${root}/scripts/dev.sh

fail() {
  echo "dev-env self-test: $*" >&2
  exit 1
}

field() {
  local key=$1 text=$2
  printf '%s\n' "$text" | awk -F= -v k="$key" '$1 == k { sub(/^[^=]*=/, ""); print; found = 1; exit } END { if (!found) exit 1 }'
}

assert_eq() {
  local got=$1 want=$2 message=$3
  if [[ "$got" != "$want" ]]; then
    fail "${message}: got [${got}] want [${want}]"
  fi
}

# Drop inherited overrides so a developer shell cannot hide a regression.
run_env() {
  env -u HTTP_ADDR -u DB_DSN -u VITE_PORT -u API_PROXY_TARGET -u DEV_ISOLATE -u DEV_ROOT "$@"
}

tmp=$(mktemp -d)
trap 'rm -rf "$tmp"' EXIT

primary=${tmp}/primary
mkdir -p "${primary}/.git"
primary_env=$(run_env DEV_ROOT="$primary" bash "$dev" print-env)
assert_eq "$(field isolated "$primary_env")" 0 "primary checkout isolated"
assert_eq "$(field http_addr "$primary_env")" ":8080" "primary API port"
assert_eq "$(field vite_port "$primary_env")" 5173 "primary Vite port"
assert_eq "$(field api_proxy_target "$primary_env")" "http://127.0.0.1:8080" "primary proxy"
assert_eq "$(field db_dsn "$primary_env")" "" "primary DB DSN"

fake=${tmp}/fake-worktree
mkdir -p "$fake"
printf 'gitdir: /nowhere\n' >"${fake}/.git"
fake_env=$(run_env DEV_ROOT="$fake" bash "$dev" print-env)
fake_again=$(run_env DEV_ROOT="$fake" bash "$dev" print-env)
assert_eq "$fake_env" "$fake_again" "worktree resolution was not stable"
assert_eq "$(field isolated "$fake_env")" 1 "linked worktree not isolated"
api_port=$(field http_addr "$fake_env")
api_port=${api_port#:}
vite_port=$(field vite_port "$fake_env")
if [[ "$api_port" -lt 20000 || "$api_port" -gt 39999 ]]; then
  fail "API port ${api_port} outside 20000-39999"
fi
assert_eq "$vite_port" "$((api_port + 20000))" "Vite port is not paired with the API port"
assert_eq "$(field api_proxy_target "$fake_env")" "http://127.0.0.1:${api_port}" "worktree proxy"
fake_abs=$(cd "$fake" && pwd)
assert_eq "$(field db_dsn "$fake_env")" "file:${fake_abs}/.cache/dev/app.db?_pragma=foreign_keys(1)&_pragma=busy_timeout(5000)&_pragma=journal_mode(WAL)" "worktree DB path"
if [[ -e "${fake}/.cache" ]]; then
  fail "print-env created ${fake}/.cache"
fi

different=""
for i in 1 2 3 4 5 6 7 8; do
  other=${tmp}/other-$i
  mkdir -p "$other"
  printf 'gitdir: /nowhere\n' >"${other}/.git"
  other_env=$(run_env DEV_ROOT="$other" bash "$dev" print-env)
  if [[ "$(field http_addr "$other_env")" != "$(field http_addr "$fake_env")" ]]; then
    different=1
    assert_eq "$(field db_dsn "$other_env")" "$(field db_dsn "$other_env")" "db field readable"
    other_abs=$(cd "$other" && pwd)
    case "$(field db_dsn "$other_env")" in
      "file:${other_abs}/.cache/dev/app.db?"*) ;;
      *) fail "other worktree DB is not under ${other_abs}" ;;
    esac
    break
  fi
done
if [[ -z "$different" ]]; then
  fail "API port ignored the worktree path"
fi

forced=$(run_env DEV_ROOT="$fake" DEV_ISOLATE=0 bash "$dev" print-env)
assert_eq "$(field isolated "$forced")" 0 "DEV_ISOLATE=0 did not disable isolation"
assert_eq "$(field http_addr "$forced")" ":8080" "DEV_ISOLATE=0 API port"
assert_eq "$(field db_dsn "$forced")" "" "DEV_ISOLATE=0 DB DSN"

forced_on=$(run_env DEV_ROOT="$primary" DEV_ISOLATE=1 bash "$dev" print-env)
assert_eq "$(field isolated "$forced_on")" 1 "DEV_ISOLATE=1 did not isolate the primary checkout"
primary_abs=$(cd "$primary" && pwd)
case "$(field db_dsn "$forced_on")" in
  "file:${primary_abs}/.cache/dev/app.db?"*) ;;
  *) fail "DEV_ISOLATE=1 DB is not under ${primary_abs}" ;;
esac

override=$(run_env DEV_ROOT="$fake" HTTP_ADDR=0.0.0.0:9090 VITE_PORT=5999 DB_DSN='file:/tmp/custom.db?x=1' bash "$dev" print-env)
assert_eq "$(field http_addr "$override")" "0.0.0.0:9090" "HTTP_ADDR override"
assert_eq "$(field api_proxy_target "$override")" "http://127.0.0.1:9090" "wildcard HTTP_ADDR proxy"
assert_eq "$(field vite_port "$override")" 5999 "VITE_PORT override"
assert_eq "$(field db_dsn "$override")" "file:/tmp/custom.db?x=1" "DB_DSN override"

proxy=$(run_env DEV_ROOT="$primary" HTTP_ADDR=:9091 bash "$dev" print-env)
assert_eq "$(field api_proxy_target "$proxy")" "http://127.0.0.1:9091" "bare :port proxy"

kept=$(run_env DEV_ROOT="$fake" API_PROXY_TARGET=http://127.0.0.1:9090 bash "$dev" print-env)
assert_eq "$(field api_proxy_target "$kept")" "http://127.0.0.1:9090" "API_PROXY_TARGET override"

if run_env DEV_ROOT="$primary" bash "$dev" no-such >/dev/null 2>&1; then
  fail "unknown argument exited 0"
fi
if run_env DEV_ROOT="$primary" DEV_ISOLATE=maybe bash "$dev" print-env >/dev/null 2>&1; then
  fail "invalid DEV_ISOLATE exited 0"
fi

if ! command -v git >/dev/null 2>&1; then
  fail "git is required to prove linked-worktree detection"
fi
repo=${tmp}/repo
mkdir -p "$repo"
git -C "$repo" init -q -b main
printf 'fixture\n' >"${repo}/README"
git -C "$repo" add README
git -C "$repo" -c user.email="dev-env@example.com" -c user.name="dev-env" -c commit.gpgsign=false commit -q -m init
linked=${tmp}/linked
git -C "$repo" worktree add -q "$linked" HEAD
if [[ ! -f "${linked}/.git" ]]; then
  fail "git worktree did not create a .git file"
fi
linked_env=$(run_env DEV_ROOT="$linked" bash "$dev" print-env)
assert_eq "$(field isolated "$linked_env")" 1 "real git worktree was not isolated"
repo_env=$(run_env DEV_ROOT="$repo" bash "$dev" print-env)
assert_eq "$(field isolated "$repo_env")" 0 "main git checkout was isolated"
linked_abs=$(cd "$linked" && pwd)
case "$(field db_dsn "$linked_env")" in
  "file:${linked_abs}/.cache/dev/app.db?"*) ;;
  *) fail "real worktree DB is not under ${linked_abs}" ;;
esac

echo "dev-env self-test: ok"
