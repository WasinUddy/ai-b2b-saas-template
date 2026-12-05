#!/usr/bin/env bash
# Shared base-revision lookup for migration and OpenAPI schema checks.
# schema_resolve_base prints a git revision on stdout.
# It returns 2 when the check should skip, and 1 when it must fail.

schema_resolve_base() {
  local label=$1
  local base="${SCHEMA_BASE:-}"

  if ! git rev-parse --is-inside-work-tree >/dev/null 2>&1; then
    if [[ "${SCHEMA_CHECK_REQUIRED:-}" == "1" ]]; then
      echo "schema-check: SCHEMA_CHECK_REQUIRED is set, but this is not a git repository" >&2
      return 1
    fi
    echo "schema-check: not a git repository; skipping ${label}" >&2
    return 2
  fi

  if [[ -z "$base" ]]; then
    if git rev-parse --verify --quiet origin/main >/dev/null; then
      base="origin/main"
    elif git rev-parse --verify --quiet main >/dev/null; then
      base="main"
    elif [[ "${SCHEMA_CHECK_REQUIRED:-}" == "1" ]]; then
      echo "schema-check: no SCHEMA_BASE and no main branch to compare" >&2
      return 1
    else
      echo "schema-check: no base revision; skipping ${label}" >&2
      return 2
    fi
  fi

  if [[ "$base" =~ ^0+$ ]]; then
    echo "schema-check: base revision is all zeros; skipping ${label}" >&2
    return 2
  fi

  if ! git rev-parse --verify --quiet "${base}^{commit}" >/dev/null; then
    echo "schema-check: base revision ${base} is not available" >&2
    if [[ "${SCHEMA_CHECK_REQUIRED:-}" == "1" ]]; then
      return 1
    fi
    echo "schema-check: skipping ${label}" >&2
    return 2
  fi

  printf '%s\n' "$base"
}
