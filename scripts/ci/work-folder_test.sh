#!/usr/bin/env bash
# shellcheck shell=bash
set -uo pipefail

work_folder_test_root() {
  cd "$(dirname "${BASH_SOURCE[0]}")/../.." && pwd
}

work_folder_test_fail() {
  echo "FAIL $1: $2" >&2
  exit 1
}

work_folder_test_fake_mktemp() {
  mkdir -p "$1/bin" "$1/made"
  printf '#!/bin/sh\nif [ "${1:-}" = -d ]; then exec "%s" -d "%s/XXXXXX"; fi\nexec "%s" "$@"\n' \
    "$(command -v mktemp)" "$1/made" "$(command -v mktemp)" > "$1/bin/mktemp"
  chmod 755 "$1/bin/mktemp"
}

work_folder_test_fake_byckr() {
  local folder="$1/builds/2cf5bb8300e354ae76af2fbcccd81278bd73b791" platform
  for platform in macos-arm64 linux-arm64; do
    mkdir -p "$folder/$platform"
    printf 'not the pinned build\n' > "$folder/$platform/byckr"
  done
}

work_folder_test_left_behind() {
  find "$1/made" -mindepth 1 -maxdepth 1 | wc -l | tr -d ' '
}

work_folder_test_failed_case() {
  local scratch="$1" script="$2" variable="$3" left
  rm -rf "$scratch/made" && mkdir -p "$scratch/made"
  if env PATH="$scratch/bin:$PATH" "$variable=$scratch/builds" bash "$(work_folder_test_root)/$script" > "$scratch/out" 2>&1; then
    work_folder_test_fail "$script" "expected a case to fail"
  fi
  left="$(work_folder_test_left_behind "$scratch")"
  [ "$left" = 0 ] || work_folder_test_fail "$script" "$left work folders left after a failed case"
  echo "ok   $script leaves no work folder after a failed case"
}

work_folder_test_main() {
  WORK_FOLDER_TEST_SCRATCH="$(mktemp -d "${TMPDIR:-/tmp}/work-folder-test.XXXXXX")"
  trap 'rm -rf "$WORK_FOLDER_TEST_SCRATCH"' EXIT
  work_folder_test_fake_mktemp "$WORK_FOLDER_TEST_SCRATCH"
  work_folder_test_fake_byckr "$WORK_FOLDER_TEST_SCRATCH"
  work_folder_test_failed_case "$WORK_FOLDER_TEST_SCRATCH" scripts/ci/tool-lock_test.sh MESAIL_BYCKR_BUILDS
  work_folder_test_failed_case "$WORK_FOLDER_TEST_SCRATCH" deploy/lambda/install-tools_test.sh MESAIL_KWYCKR_BUILDS
  echo "work-folder: all checks passed"
}

work_folder_test_main
