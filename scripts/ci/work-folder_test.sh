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
  printf '#!/bin/sh\nif [ "${1:-}" = -d ]; then echo made >> "%s"; exec "%s" -d "%s/XXXXXX"; fi\nexec "%s" "$@"\n' \
    "$1/calls" "$(command -v mktemp)" "$1/made" "$(command -v mktemp)" > "$1/bin/mktemp"
  chmod 755 "$1/bin/mktemp"
}

work_folder_test_broken_tool() {
  printf '#!/bin/sh\nexit 1\n' > "$1/bin/$2"
  chmod 755 "$1/bin/$2"
}

work_folder_test_left_behind() {
  find "$1/made" -mindepth 1 -maxdepth 1 | wc -l | tr -d ' '
}

work_folder_test_failed_case() {
  local scratch="$1" script="$2" left
  rm -rf "$scratch/made" "$scratch/calls" && mkdir -p "$scratch/made"
  if PATH="$scratch/bin:$PATH" bash "$(work_folder_test_root)/$script" > "$scratch/out" 2>&1; then
    work_folder_test_fail "$script" "expected a case to fail"
  fi
  [ -s "$scratch/calls" ] || work_folder_test_fail "$script" "no work folder was made before the case failed"
  left="$(work_folder_test_left_behind "$scratch")"
  [ "$left" = 0 ] || work_folder_test_fail "$script" "$left work folders left after a failed case"
  echo "ok   $script leaves no work folder after a failed case"
}

work_folder_test_main() {
  WORK_FOLDER_TEST_SCRATCH="$(mktemp -d "${TMPDIR:-/tmp}/work-folder-test.XXXXXX")"
  trap 'rm -rf "$WORK_FOLDER_TEST_SCRATCH"' EXIT
  work_folder_test_fake_mktemp "$WORK_FOLDER_TEST_SCRATCH"
  work_folder_test_broken_tool "$WORK_FOLDER_TEST_SCRATCH" sha256sum
  work_folder_test_broken_tool "$WORK_FOLDER_TEST_SCRATCH" shasum
  work_folder_test_failed_case "$WORK_FOLDER_TEST_SCRATCH" scripts/ci/tool-lock_test.sh
  work_folder_test_failed_case "$WORK_FOLDER_TEST_SCRATCH" deploy/lambda/install-tools_test.sh
  echo "work-folder: all checks passed"
}

work_folder_test_main
