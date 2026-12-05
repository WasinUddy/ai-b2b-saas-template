#!/usr/bin/env bash
# Prove migration immutability and oasdiff breaking checks still fire.
set -euo pipefail

if command -v git >/dev/null 2>&1; then
  # shellcheck disable=SC2046
  unset $(git rev-parse --local-env-vars)
fi

root=$(cd "$(dirname "$0")/.." && pwd)
cd "$root"
unset SCHEMA_BASE SCHEMA_CHECK_REQUIRED

GITHUB_ACTIONS='' bash scripts/check-openapi-breaking.sh api/openapi.yaml api/openapi.yaml
GITHUB_ACTIONS=true bash scripts/check-openapi-breaking.sh api/openapi.yaml api/openapi.yaml
GITHUB_ACTIONS='' bash scripts/check-openapi-breaking.sh api/testdata/oasdiff/base.yaml api/testdata/oasdiff/base.yaml
GITHUB_ACTIONS=true bash scripts/check-openapi-breaking.sh api/testdata/oasdiff/base.yaml api/testdata/oasdiff/base.yaml
for gha in '' true; do
  status=0
  set +e
  out=$(GITHUB_ACTIONS="$gha" bash scripts/check-openapi-breaking.sh api/testdata/oasdiff/base.yaml api/testdata/oasdiff/breaking.yaml 2>&1)
  status=$?
  set -e
  if [[ "$status" -ne 1 ]]; then
    echo "schema-check self-test: breaking OpenAPI fixture must exit 1 (got ${status}, GITHUB_ACTIONS=${gha})" >&2
    printf '%s\n' "$out" >&2
    exit 1
  fi
done

tmp=$(mktemp -d)
trap 'rm -rf "$tmp"' EXIT

git init -q "$tmp"
mkdir -p "$tmp/migrations"
printf '%s\n' 'CREATE TABLE items (id TEXT PRIMARY KEY);' >"$tmp/migrations/0001_create_items.sql"
printf '%s\n' 'package migrations' >"$tmp/migrations/embed.go"
git -C "$tmp" add migrations
git -C "$tmp" \
  -c user.name=schema-check \
  -c user.email=schema-check@example.com \
  -c commit.gpgsign=false \
  commit -q -m "add migration"

run_mig() {
  (
    cd "$tmp"
    SCHEMA_BASE=HEAD SCHEMA_CHECK_REQUIRED='' bash "$root/scripts/check-migration-immutability.sh"
  )
}

run_mig

printf '%s\n' 'ALTER TABLE items ADD COLUMN name TEXT;' >>"$tmp/migrations/0001_create_items.sql"
if out=$(run_mig 2>&1); then
  echo "schema-check self-test: editing a committed migration must fail" >&2
  printf '%s\n' "$out" >&2
  exit 1
fi

git -C "$tmp" checkout -q -- migrations/0001_create_items.sql
printf '\n%s\n' '// note' >>"$tmp/migrations/embed.go"
run_mig

printf '%s\n' 'ALTER TABLE items ADD COLUMN name TEXT;' >"$tmp/migrations/0002_add_name.sql"
git -C "$tmp" add migrations/0002_add_name.sql
run_mig

rm "$tmp/migrations/0001_create_items.sql"
if out=$(run_mig 2>&1); then
  echo "schema-check self-test: deleting a committed migration must fail" >&2
  printf '%s\n' "$out" >&2
  exit 1
fi

echo "schema-check self-test: ok"
