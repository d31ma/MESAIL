# shellcheck shell=bash

show_output_and_find_missing_command() {
  LC_ALL=C awk '
    { print; fflush() }
    /: line [0-9]+: .*: command not found$/ { found = found $0 "\n" }
    END { printf "%s", found | "cat >&2"; exit found != "" }
  '
}

keep_file_exit_code() {
  local file_code="$1" missing_code="$2"
  return $((file_code == 0 ? missing_code : file_code))
}

complete_test_file() {
  local file="$1" codes
  "$file" 2>&1 | show_output_and_find_missing_command
  codes=("${PIPESTATUS[@]}")
  keep_file_exit_code "${codes[@]}"
}
