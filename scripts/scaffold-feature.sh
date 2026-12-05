#!/usr/bin/env bash
# Generate migrations, backend layers, and React Query hooks for a new resource.
set -euo pipefail

ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
cd "$ROOT"
export GOTOOLCHAIN=local

exec go run -C "$ROOT/tools" ./cmd/scaffold "$@"