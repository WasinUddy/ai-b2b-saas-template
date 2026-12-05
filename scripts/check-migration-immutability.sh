#!/usr/bin/env bash
# Fail when a committed migrations/*.sql file is edited, deleted, or renamed.
# Adding a new numbered file is allowed. The check runs in the current directory.
set -euo pipefail

script_dir=$(cd "$(dirname "$0")" && pwd)
# shellcheck disable=SC1091
source "$script_dir/schema-base.sh"

base=""
status=0
set +e
base=$(schema_resolve_base "migration immutability check")
status=$?
set -e
if [[ "$status" -eq 2 ]]; then
  exit 0
fi
if [[ "$status" -ne 0 ]]; then
  exit "$status"
fi

diff_out=""
diff_status=0
set +e
diff_out=$(git diff --name-status --find-renames "$base" -- migrations)
diff_status=$?
set -e
if [[ "$diff_status" -gt 1 ]]; then
  echo "schema-check: git diff failed" >&2
  exit "$diff_status"
fi

failed=0
while IFS=$'\t' read -r status path _extra; do
  [[ -z "${status:-}" ]] && continue
  case "$path" in
    *.sql) ;;
    *) continue ;;
  esac
  case "$status" in
    A) ;;
    *)
      printf 'schema-check: %s %s is immutable; add a new migrations/NNNN_*.sql file instead\n' "$status" "$path" >&2
      failed=1
      ;;
  esac
done <<<"$diff_out"

exit "$failed"
