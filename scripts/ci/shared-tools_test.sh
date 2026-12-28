#!/usr/bin/env bash
set -uo pipefail
# shellcheck source-path=SCRIPTDIR
source "$(cd "$(dirname "$0")" && pwd)/work-folder.sh"
# shellcheck source-path=SCRIPTDIR
source "$(cd "$(dirname "$0")" && pwd)/shared-tools.sh"

shared_tools_test_fail() {
  echo "FAIL $1: $2" >&2
  exit 1
}

shared_tools_test_expect_equal() {
  local name="$1" expected="$2" actual="$3"
  if [ "$expected" != "$actual" ]; then shared_tools_test_fail "$name" "expected '$expected', got '$actual'"; fi
  echo "ok   $name"
}

shared_tools_test_folder_with() {
  local folder tool
  folder="$(mktemp -d "$WORK_FOLDER/XXXXXX")"
  for tool in "$@"; do
    printf '#!/bin/sh\n' > "$folder/$tool"
    chmod 755 "$folder/$tool"
  done
  echo "$folder"
}

shared_tools_test_case() {
  local name="$1" expected_status="$2" expected_message="$3" folder message status
  shift 3
  folder="$(shared_tools_test_folder_with "$@")"
  message="$(PATH="$folder"; shared_tools_ready 2>&1)"
  status=$?
  shared_tools_test_expect_equal "$name: status" "$expected_status" "$status"
  shared_tools_test_expect_equal "$name: message" "$expected_message" "$message"
  rm -rf "$folder"
}

shared_tools_test_main() {
  work_folder_remove_on_exit "$(mktemp -d)"
  shared_tools_test_case "jq, python3 and node present" 0 "" jq python3 node
  shared_tools_test_case "jq missing" 1 "gates: the shared checks need jq on the PATH; install it first" python3 node
  shared_tools_test_case "python3 missing" 1 "gates: the shared checks need python3 on the PATH; install it first" jq node
  shared_tools_test_case "node missing" 1 "gates: the shared checks need node on the PATH; install it first" jq python3
  shared_tools_test_case "all missing" 1 "gates: the shared checks need jq python3 node on the PATH; install it first"
  echo "shared-tools: all checks passed"
}

shared_tools_test_main
