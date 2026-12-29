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
  printf '#!/bin/sh\n[ "${1:-}" = -d ] || exec "%s" "$@"\nfolder="$("%s" -d "${2:-%s/XXXXXX}")" || exit 1\necho "$folder" | tee -a "%s"\n' \
    "$(command -v mktemp)" "$(command -v mktemp)" "$1/made" "$1/calls" > "$1/bin/mktemp"
  chmod 755 "$1/bin/mktemp"
}

work_folder_test_broken_tool() {
  printf '#!/bin/sh\nexit 1\n' > "$1/bin/$2"
  chmod 755 "$1/bin/$2"
}

work_folder_test_stopping_tool() {
  printf '#!/bin/sh\nkill -TERM "$PPID"\n' > "$1/bin/$2"
  chmod 755 "$1/bin/$2"
}

work_folder_test_fresh_scratch() {
  rm -rf "${1:?}/bin" "${1:?}/made" "${1:?}/calls"
  work_folder_test_fake_mktemp "$1"
}

work_folder_test_left_behind() {
  local folder
  while read -r folder; do
    if [ -d "$folder" ]; then echo "$folder"; fi
  done < "$1/calls" | wc -l | tr -d ' '
}

work_folder_test_expect_nothing_left() {
  local scratch="$1" name="$2" left
  [ -s "$scratch/calls" ] || work_folder_test_fail "$name" "no work folder was made"
  left="$(work_folder_test_left_behind "$scratch")"
  [ "$left" = 0 ] || work_folder_test_fail "$name" "$left work folders left"
  echo "ok   $name leaves no work folder"
}

work_folder_test_failed_run() {
  local scratch="$1" script="$2"
  if PATH="$scratch/bin:$PATH" bash "$(work_folder_test_root)/$script" > "$scratch/out" 2>&1; then
    work_folder_test_fail "$script" "expected a case to fail"
  fi
  work_folder_test_expect_nothing_left "$scratch" "$script"
}

work_folder_test_failed_case() {
  local scratch="$1" script="$2" tool
  shift 2
  work_folder_test_fresh_scratch "$scratch"
  for tool in "$@"; do work_folder_test_broken_tool "$scratch" "$tool"; done
  work_folder_test_failed_run "$scratch" "$script"
}

work_folder_test_stopped_case() {
  local scratch="$1" script="$2" tool="$3"
  work_folder_test_fresh_scratch "$scratch"
  work_folder_test_stopping_tool "$scratch" "$tool"
  work_folder_test_failed_run "$scratch" "$script"
}

work_folder_test_fake_go() {
  printf '#!/bin/sh\nprintf "#!/bin/sh\\nexit %s\\n" > "$3"\nchmod 755 "$3"\n' "$2" > "$1/bin/go"
  chmod 755 "$1/bin/go"
}

work_folder_test_gates_function() {
  sed -n -e "/^$1()/,/^}/p" "$(work_folder_test_root)/scripts/gates.sh"
}

work_folder_test_run_crap() {
  local scratch="$1" root
  root="$(work_folder_test_root)"
  (
    source "$root/scripts/ci/work-folder.sh"
    eval "$(work_folder_test_gates_function crap_from_tool)"
    PATH="$scratch/bin:$PATH" crap_from_tool "$root" "$scratch/profile" "$root/tools/crap"
  ) > "$scratch/out" 2>&1
}

work_folder_test_crap_case() {
  local scratch="$1" name="$2" answer="$3" code
  work_folder_test_fresh_scratch "$scratch"
  work_folder_test_fake_go "$scratch" "$answer"
  work_folder_test_run_crap "$scratch"
  code=$?
  [ "$code" = "$answer" ] || work_folder_test_fail "$name" "expected rc $answer, got $code"
  work_folder_test_expect_nothing_left "$scratch" "$name"
}

work_folder_test_main() {
  local scratch
  WORK_FOLDER_TEST_SCRATCH="$(mktemp -d "${TMPDIR:-/tmp}/work-folder-test.XXXXXX")"
  trap 'rm -rf "$WORK_FOLDER_TEST_SCRATCH"' EXIT
  scratch="$WORK_FOLDER_TEST_SCRATCH"
  work_folder_test_failed_case "$scratch" scripts/ci/tool-lock_test.sh sha256sum shasum
  work_folder_test_failed_case "$scratch" deploy/lambda/install-tools_test.sh sha256sum shasum
  work_folder_test_stopped_case "$scratch" deploy/lambda/image-tmp-check_test.sh python3
  work_folder_test_failed_case "$scratch" deploy/lambda/warm-up_test.sh cp
  work_folder_test_failed_case "$scratch" scripts/ci/byckr-root_test.sh cat
  work_folder_test_failed_case "$scratch" scripts/ci/runner-lock_test.sh awk
  work_folder_test_failed_case "$scratch" scripts/ci/no-tailwind_test.sh grep
  work_folder_test_stopped_case "$scratch" scripts/ci/shared-tools_test.sh chmod
  work_folder_test_failed_case "$scratch" scripts/floci/capture_test.sh find
  work_folder_test_failed_case "$scratch" scripts/go-cache_test.sh cat
  work_folder_test_failed_case "$scratch" scripts/release/release-version_test.sh cat
  work_folder_test_failed_case "$scratch" scripts/start-pair_test.sh chmod
  work_folder_test_crap_case "$scratch" "gates.sh crap step, passing" 0
  work_folder_test_crap_case "$scratch" "gates.sh crap step, failing" 1
  echo "work-folder: all checks passed"
}

work_folder_test_main
