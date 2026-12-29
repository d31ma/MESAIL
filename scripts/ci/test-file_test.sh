#!/usr/bin/env bash
# shellcheck shell=bash
set -uo pipefail
# shellcheck source-path=SCRIPTDIR
source "$(cd "$(dirname "$0")" && pwd)/test-file.sh"

test_file_test_script() {
  local folder="$1" name="$2"
  shift 2
  printf '#!/usr/bin/env bash\nset -uo pipefail\n' > "$folder/$name"
  printf '%s\n' "$@" >> "$folder/$name"
  chmod +x "$folder/$name"
  echo "$folder/$name"
}

test_file_test_fail() {
  echo "test-file: $1" >&2
  TEST_FILE_TEST_FAILED=1
}

test_file_test_passes_a_complete_file() {
  local file output
  file="$(test_file_test_script "$1" complete "echo checked")"
  output="$(complete_test_file "$file")" || test_file_test_fail "a complete test file must pass"
  [[ "$output" == *checked* ]] || test_file_test_fail "the output of the test file must be shown"
}

test_file_test_fails_a_missing_check() {
  local file
  file="$(test_file_test_script "$1" missing "no_such_check_function" "echo done")"
  if complete_test_file "$file" > /dev/null 2>&1; then
    test_file_test_fail "a test file that calls a missing check function must fail"
  fi
}

test_file_test_keeps_the_failure_of_a_file() {
  local file code=0
  file="$(test_file_test_script "$1" failing "exit 3")"
  complete_test_file "$file" > /dev/null 2>&1 || code=$?
  [ "$code" = 3 ] || test_file_test_fail "a failing test file must keep its exit code, got $code"
}

test_file_test_gates_use_it() {
  local gates bare
  gates="$(cd "$(dirname "$0")/.." && pwd)/gates.sh"
  bare="$(grep -E 'run_step .*_test\.sh"' "$gates" | grep -v ' complete_test_file ')"
  [ -z "$bare" ] || test_file_test_fail "gates.sh runs a test file without complete_test_file: $bare"
}

test_file_test_main() {
  TEST_FILE_TEST_FAILED=0
  TEST_FILE_TEST_WORK="$(mktemp -d "${TMPDIR:-/tmp}/test-file-test.XXXXXX")"
  trap 'rm -rf "$TEST_FILE_TEST_WORK"' EXIT
  test_file_test_passes_a_complete_file "$TEST_FILE_TEST_WORK"
  test_file_test_fails_a_missing_check "$TEST_FILE_TEST_WORK"
  test_file_test_keeps_the_failure_of_a_file "$TEST_FILE_TEST_WORK"
  test_file_test_gates_use_it
  [ "$TEST_FILE_TEST_FAILED" = 0 ] || return 1
  echo "test-file: all checks passed"
}

test_file_test_main
