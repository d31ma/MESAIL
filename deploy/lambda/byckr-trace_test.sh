#!/bin/bash
set -uo pipefail

fail() {
  echo "FAIL $1: $2" >&2
  exit 1
}

expect_line() {
  local name="$1" pattern="$2" file="$3"
  if ! grep -q -E -- "$pattern" "$file"; then fail "$name" "no line matching '$pattern' in $(cat "$file" 2> /dev/null)"; fi
  echo "ok   $name"
}

check_installed() {
  if [ ! -x /usr/local/lib/mesail/byckr.real ]; then fail "wrapper installed" "no byckr.real (image built without MESAIL_BYCKR_TRACE=1)"; fi
  echo "ok   wrapper installed"
}

check_same_pid() {
  local pid
  byckr version > /dev/null 2>&1 &
  pid=$!
  wait "$pid"
  expect_line "start line with the same pid" "^[0-9T:.-]+Z byckr-start pid=$pid subcommand=version$" "/tmp/byckr-trace-$pid.log"
  expect_line "start line in the shared list" "pid=$pid subcommand=version" /tmp/byckr-trace-starts.log
}

check_arguments_hidden() {
  local pid
  byckr --root=/tmp/secret-value-x status > /dev/null 2>&1 &
  pid=$!
  wait "$pid"
  expect_line "first argument not a word is hidden" "pid=$pid subcommand=other$" "/tmp/byckr-trace-$pid.log"
  if grep -q secret-value-x "/tmp/byckr-trace-$pid.log"; then fail "arguments hidden" "an argument reached the log"; fi
  echo "ok   arguments hidden"
}

check_stderr_logged() {
  local pid
  byckr no-such-command > /dev/null 2> /tmp/visible-stderr &
  pid=$!
  wait "$pid"
  if [ -s /tmp/visible-stderr ]; then fail "stderr only to the log" "stderr also reached the caller"; fi
  expect_line "stderr lines have a time" "^[0-9T:.-]+Z [^f]" "/tmp/byckr-trace-$pid.log"
}

real_byckr_running() {
  local link
  for link in /proc/[0-9]*/exe; do
    if [ "$(readlink "$link" 2> /dev/null)" = /usr/local/lib/mesail/byckr.real ]; then return 0; fi
  done
  return 1
}

check_kill_leaves_nothing() {
  local pid
  sleep 30 | byckr exec --request - > /dev/null &
  pid=$!
  sleep 1
  if ! real_byckr_running; then fail "byckr runs before the kill" "no byckr.real process"; fi
  kill -KILL "$pid"
  wait "$pid" 2> /dev/null
  sleep 1
  if kill -0 "$pid" 2> /dev/null; then fail "SIGKILL stops byckr" "pid $pid still runs"; fi
  if real_byckr_running; then fail "no orphan byckr" "a byckr.real process still runs"; fi
  echo "ok   SIGKILL leaves no byckr running"
}

main() {
  check_installed
  check_same_pid
  check_arguments_hidden
  check_stderr_logged
  check_kill_leaves_nothing
  echo "byckr-trace_test: all passed"
}

main "$@"
