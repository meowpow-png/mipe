#!/usr/bin/env bash

set -euo pipefail

ROOT_DIR="$(git rev-parse --show-toplevel)"
TEMPLATE="${ROOT_DIR}/.github/templates/release-summary.md"

required=(
  RELEASE_TAG
  RELEASE_VERSION
  SOURCE_SHA
  RUN_ID
  REPOSITORY

  VALIDATE_STATUS
  UNIT_TESTS_STATUS
  TEST_IMAGE_STATUS
  INTEGRATION_TESTS_STATUS
  PUBLISH_STATUS
  PROMOTE_STATUS
  VERIFY_STATUS
)

missing=()

for variable in "${required[@]}"; do
  if [[ -z "${!variable:-}" ]]; then
    missing+=("$variable")
  fi
done

if ((${#missing[@]})); then
  printf 'Missing required release-summary variables:\n' >&2
  printf '  %s\n' "${missing[@]}" >&2
  exit 1
fi

status_marker() {
  case "${1,,}" in
    success) printf '✅' ;;
    failure) printf '❌' ;;
    skipped) printf '⏭️' ;;
    cancelled) printf '🚫' ;;
    *) printf '%s' "$1" ;;
  esac
}

for variable in VALIDATE_STATUS UNIT_TESTS_STATUS TEST_IMAGE_STATUS INTEGRATION_TESTS_STATUS PUBLISH_STATUS PROMOTE_STATUS VERIFY_STATUS; do
  display_variable="${variable}_DISPLAY"
  printf -v "$display_variable" '%s' "$(status_marker "${!variable}")"
  export "$display_variable"
done

envsubst < "$TEMPLATE"
