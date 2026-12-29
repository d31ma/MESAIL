#!/usr/bin/env bash
# shellcheck shell=bash
set -uo pipefail
# shellcheck source-path=SCRIPTDIR
source "$(cd "$(dirname "$0")/ci" && pwd)/work-folder.sh"

start_pair_leftovers_test_fail() {
  echo "FAIL $1: $2" >&2
  exit 1
}

start_pair_leftovers_test_copy() {
  local work="$1" folder
  folder="$(cd "$(dirname "$0")" && pwd)"
  mkdir -p "$work/scripts/ci"
  cp "$folder/start-pair_test.sh" "$work/scripts/"
  cp "$folder/ci/work-folder.sh" "$work/scripts/ci/"
  sed 's/ --port 0 / --port 00 /' "$folder/start-pair.sh" > "$work/scripts/start-pair.sh"
}

start_pair_leftovers_test_group_is_empty() {
  local group="$1" tenths=0
  while pgrep -g "$group" > /dev/null; do
    if [ "$tenths" -ge 50 ]; then return 1; fi
    sleep 0.1
    tenths=$((tenths + 1))
  done
}

start_pair_leftovers_test_expect_nothing_running() {
  local group="$1" left
  if ! start_pair_leftovers_test_group_is_empty "$group"; then
    left="$(ps -o pid=,command= -p "$(pgrep -g "$group" | paste -sd, -)")"
    kill -KILL -- "-$group" 2> /dev/null
    start_pair_leftovers_test_fail "a failed case leaves no process behind" "still running: $left"
  fi
  echo "ok   a failed case leaves no process behind"
}

start_pair_leftovers_test_failed_case() {
  local work="$1" runner code=0
  set -m
  bash "$work/scripts/start-pair_test.sh" > "$work/out" 2>&1 &
  runner=$!
  set +m
  wait "$runner" || code=$?
  [ "$code" = 1 ] || start_pair_leftovers_test_fail "the broken copy fails a case" "exit $code: $(cat "$work/out")"
  grep -q '^FAIL kyckr serves the app' "$work/out" || start_pair_leftovers_test_fail "the case fails after the start" "$(cat "$work/out")"
  echo "ok   a case fails while the pair runs"
  start_pair_leftovers_test_expect_nothing_running "$runner"
}

start_pair_leftovers_test_main() {
  local work
  work="$(mktemp -d)" || exit 1
  work_folder_remove_on_exit "$work"
  start_pair_leftovers_test_copy "$work"
  start_pair_leftovers_test_failed_case "$work"
  echo "start-pair leftovers: all checks passed"
}

start_pair_leftovers_test_main
