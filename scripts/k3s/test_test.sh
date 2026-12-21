#!/usr/bin/env bash
# shellcheck shell=bash disable=SC2016
set -uo pipefail

k3s_test_fail() {
  echo "FAIL $1: $2" >&2
  exit 1
}

k3s_test_expect() {
  local name="$1" expected="$2" actual="$3"
  if [ "$expected" != "$actual" ]; then k3s_test_fail "$name" "expected '$expected', got '$actual'"; fi
  echo "ok   $name"
}

k3s_test_expect_contains() {
  local name="$1" text="$2" file="$3"
  if ! grep -q -F -- "$text" "$file"; then k3s_test_fail "$name" "'$text' not in $(cat "$file")"; fi
  echo "ok   $name"
}

k3s_test_script() {
  echo "$(cd "$(dirname "$0")" && pwd)/test.sh"
}

k3s_test_fake() {
  printf '#!/bin/sh\n%s\n' "$2" > "$1"
  chmod +x "$1"
}

k3s_test_bin() {
  local bin="$1/bin"
  mkdir -p "$bin"
  k3s_test_fake "$bin/lsof" 'if [ -n "$FAKE_HOLDER" ]; then echo "COMMAND PID USER"; echo "$FAKE_HOLDER"; exit 0; fi; exit 1'
  k3s_test_fake "$bin/curl" 'echo "$@" >> "$FAKE_LOG"; case "$FAKE_READY" in yes) printf 200;; *) printf 000; exit 7;; esac'
  k3s_test_fake "$bin/mesail-devhost" 'echo "devhost $@" >> "$FAKE_LOG"; sleep 30'
  k3s_test_fake "$bin/ssh" 'echo "ssh $@" >> "$FAKE_LOG"; sleep 30'
  k3s_test_fake "$bin/go" 'echo "go base=$MESAIL_BASE_URL $@" >> "$FAKE_LOG"'
}

k3s_test_run() {
  local work="$1"
  shift
  : > "$work/log"
  FAKE_LOG="$work/log" FAKE_HOLDER="${HOLDER:-}" FAKE_READY="${READY:-yes}" MESAIL_K3S_READY_SECONDS=2 MESAIL_K3S_PORT=28080 \
    MESAIL_K3S_LOGS="$work/logs" PATH="$work/bin:$PATH" timeout 60 bash "$(k3s_test_script)" "$@" > "$work/out" 2>&1
  echo "$?"
}

k3s_test_main() {
  local work status
  work="$(mktemp -d "${TMPDIR:-/tmp}/mesail-k3s-test.XXXXXX")"
  K3S_TEST_WORK="$work"
  trap 'rm -rf "$K3S_TEST_WORK"' EXIT
  k3s_test_bin "$work"

  status="$(HOLDER='Python 4242 peregrine' k3s_test_run "$work")"
  k3s_test_expect "a taken port refuses the run" 1 "$status"
  k3s_test_expect_contains "the refusal names the holder" "port 28080 is held by: Python 4242 peregrine" "$work/out"
  k3s_test_expect "no tunnel starts when the port is taken" 0 "$(grep -c '^ssh' "$work/log")"

  status="$(READY=no k3s_test_run "$work")"
  k3s_test_expect "a router that never answers fails the run" 1 "$status"
  k3s_test_expect_contains "the wait is bounded and says so" "router did not answer /_router/ready within 2 s" "$work/out"
  k3s_test_expect "no test run starts without a ready router" 0 "$(grep -c '^go' "$work/log")"

  status="$(k3s_test_run "$work")"
  k3s_test_expect "a ready router runs the tests" 0 "$status"
  k3s_test_expect_contains "the tests get the forwarded address" "go base=http://127.0.0.1:28080 test -tags blackbox" "$work/log"
  k3s_test_expect_contains "the default tests are the K3s set" "^TestK3s" "$work/log"
  k3s_test_expect_contains "the guest forward targets the router Service" "port-forward" "$work/log"

  status="$(HOLDER='ssh 77 peregrine' k3s_test_run "$work" --no-tunnel)"
  k3s_test_expect "no-tunnel accepts the dev host forward as holder" 0 "$status"
  k3s_test_expect "no-tunnel starts no ssh tunnel" 0 "$(grep -c '^ssh' "$work/log")"

  status="$(HOLDER='Python 4242 peregrine' k3s_test_run "$work" --no-tunnel)"
  k3s_test_expect "no-tunnel refuses a foreign holder" 1 "$status"
  status="$(k3s_test_run "$work" --no-tunnel)"
  k3s_test_expect "no-tunnel refuses when nothing listens" 1 "$status"
  k3s_test_expect_contains "it says the forward is missing" "nothing listens on port 28080" "$work/out"

  status="$(HOLDER='Python 4242 peregrine' k3s_test_run "$work" --base-url http://127.0.0.1:39999)"
  k3s_test_expect "a given base URL ignores the port check and runs" 0 "$status"
  k3s_test_expect_contains "the tests get the given base URL" "go base=http://127.0.0.1:39999 test" "$work/log"
  k3s_test_expect "a given base URL starts no ssh" 0 "$(grep -c '^ssh' "$work/log")"
  status="$(k3s_test_run "$work" --base-url http://example.com:80)"
  k3s_test_expect "a base URL outside localhost is refused" 1 "$status"
  k3s_test_expect_contains "it says localhost only" "base URL must be http://127.0.0.1:<port>" "$work/out"

  status="$(k3s_test_run "$work" --bogus)"
  k3s_test_expect "an unknown option is refused" 1 "$status"
}

k3s_test_main
