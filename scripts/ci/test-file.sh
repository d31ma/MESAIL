# shellcheck shell=bash

no_missing_command() {
  ! grep -E ': line [0-9]+: .*: command not found$' "$1" >&2
}

run_test_file_into() {
  local file="$1" output="$2"
  "$file" 2>&1 | tee "$output"
  return "${PIPESTATUS[0]}"
}

complete_test_file() {
  local file="$1" output code
  output="$(mktemp "${TMPDIR:-/tmp}/test-file.XXXXXX")"
  run_test_file_into "$file" "$output"
  code=$?
  no_missing_command "$output" || code=$((code == 0 ? 1 : code))
  rm -f "$output"
  return "$code"
}
