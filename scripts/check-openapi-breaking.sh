#!/usr/bin/env bash
# Fail when the revision OpenAPI spec breaks the base spec.
# With two path arguments, compare those files. Otherwise compare the base
# revision's api/openapi.yaml to the working tree copy.
set -euo pipefail

root=$(cd "$(dirname "$0")/.." && pwd)
cd "$root"

script_dir=$(cd "$(dirname "$0")" && pwd)
# shellcheck disable=SC1091
source "$script_dir/schema-base.sh"

format="text"
if [[ -n "${GITHUB_ACTIONS:-}" ]]; then
  format="githubactions"
fi

run_oasdiff() {
  if [[ -x "$root/bin/oasdiff" ]]; then
    "$root/bin/oasdiff" breaking "$1" "$2" \
      --fail-on ERR \
      --format "$format" \
      --color never
  else
    go tool -modfile="$root/tools/go.mod" oasdiff breaking "$1" "$2" \
      --fail-on ERR \
      --format "$format" \
      --color never
  fi
}

if [[ $# -eq 2 ]]; then
  run_oasdiff "$1" "$2"
  exit 0
fi
if [[ $# -ne 0 ]]; then
  echo "usage: scripts/check-openapi-breaking.sh [base-spec revision-spec]" >&2
  exit 2
fi

base=""
status=0
set +e
base=$(schema_resolve_base "OpenAPI breaking-change check")
status=$?
set -e
if [[ "$status" -eq 2 ]]; then
  exit 0
fi
if [[ "$status" -ne 0 ]]; then
  exit "$status"
fi

if ! git cat-file -e "${base}:api/openapi.yaml" 2>/dev/null; then
  echo "schema-check: api/openapi.yaml is absent on ${base}; skipping oasdiff" >&2
  exit 0
fi

tmp=$(mktemp)
trap 'rm -f "$tmp"' EXIT
git show "${base}:api/openapi.yaml" >"$tmp"
run_oasdiff "$tmp" "$root/api/openapi.yaml"
