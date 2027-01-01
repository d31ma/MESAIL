#!/usr/bin/env bash
# shellcheck shell=bash
set -uo pipefail
# shellcheck source-path=SCRIPTDIR
source "$(cd "$(dirname "$0")/../ci" && pwd)/work-folder.sh"

rotation_test_test_fail() {
  echo "FAIL $1: $2" >&2
  exit 1
}

rotation_test_test_script() {
  echo "$(cd "$(dirname "$0")" && pwd)/rotation_test.sh"
}

rotation_test_test_run() {
  local work="$1" last_command="$2"
  mkdir -p "$work"
  # shellcheck disable=SC2016
  TMPDIR="$work" LAST_COMMAND="$last_command" bash -c '
    eval "$(sed "\$d" "$0")"
    rotation_test_load_runner() { :; }
    rotation_test_prepare() { :; }
    rotation_test_launchers() { :; }
    rotation_test_case() {
      printf "identity line %s\n" $(seq 1 30) > "$ROTATION_TEST_WORK/identity.log"
      eval "$LAST_COMMAND"
    }
    rotation_test_main
  ' "$(rotation_test_test_script)" 2>&1
}

rotation_test_test_expect_equal() {
  local name="$1" expected="$2" actual="$3"
  [ "$expected" = "$actual" ] || rotation_test_test_fail "$name" "expected '$expected', got '$actual'"
  echo "ok   $name"
}

rotation_test_test_left_in() {
  find "$1" -mindepth 1 | wc -l | tr -d ' '
}

rotation_test_test_failed_run() {
  local work="$1" output code
  output="$(rotation_test_test_run "$work" 'rotation_test_fail "made-up failure"')"
  code=$?
  rotation_test_test_expect_equal "a failed run ends with a failure" 1 "$code"
  rotation_test_test_expect_equal "a failed run keeps the first line of identity.log" 1 "$(grep -c -x 'identity line 1' <<< "$output")"
  rotation_test_test_expect_equal "a failed run keeps the last line of identity.log" 1 "$(grep -c -x 'identity line 30' <<< "$output")"
  rotation_test_test_expect_equal "a failed run removes its work folder" 0 "$(rotation_test_test_left_in "$work")"
}

rotation_test_test_passed_run() {
  local work="$1" output code
  output="$(rotation_test_test_run "$work" ':')"
  code=$?
  rotation_test_test_expect_equal "a passed run ends with success" 0 "$code"
  rotation_test_test_expect_equal "a passed run does not print identity.log" 0 "$(grep -c '^identity line' <<< "$output")"
  rotation_test_test_expect_equal "a passed run removes its work folder" 0 "$(rotation_test_test_left_in "$work")"
}

rotation_test_test_main() {
  local work
  work="$(mktemp -d "${TMPDIR:-/tmp}/rotation-test-test.XXXXXX")" || exit 1
  work_folder_remove_on_exit "$work"
  rotation_test_test_failed_run "$work/failed"
  rotation_test_test_passed_run "$work/passed"
  echo "rotation test log: all checks passed"
}

rotation_test_test_main
