#!/bin/sh
# Restore lockfile-backed dependencies after the checkout is mounted.
# Idempotent. Does not start the API or Vite.
set -eu

root=$(CDPATH= cd -- "$(dirname "$0")/.." && pwd)
cd "$root"

pnpm --dir webui install --frozen-lockfile &
frontend_pid=$!
go mod download &
backend_pid=$!
go -C tools mod download &
tools_pid=$!

failed=0
wait "$frontend_pid" || failed=1
wait "$backend_pid" || failed=1
wait "$tools_pid" || failed=1
if [ "$failed" -ne 0 ]; then
  echo "devcontainer: dependency install failed" >&2
  exit 1
fi

go test ./internal/platform/config
webui/node_modules/.bin/spectral --version
