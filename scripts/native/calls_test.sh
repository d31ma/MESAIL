#!/usr/bin/env bash
# shellcheck shell=bash disable=SC2016
set -uo pipefail
set +x

calls_test_fail() {
  echo "FAIL $1" >&2
  exit 1
}

calls_test_expect() {
  local name="$1" expected="$2" actual="$3"
  [ "$expected" = "$actual" ] || calls_test_fail "$name: expected '$expected', got '$actual'"
  echo "ok   $name"
}

calls_test_load_runner() {
  eval "$(sed '$d' "$(dirname "$0")/run-all.sh")"
}

calls_test_app_key_names() {
  mesail_app_secrets "$(mesail_root)/apps/$1" | grep -c '^REALTIME_CALLS_KEY=.'
}

calls_test_key_is_p256() {
  printf '%s' "$MESAIL_REALTIME_CALLS_KEY" | openssl base64 -d -A | openssl pkey -inform DER -text_pub -noout 2> /dev/null | grep -c 'P-256'
}

calls_test_secrets() {
  MESAIL_SECRETS_FILE="$(mesail_generate_secrets)"
  export MESAIL_SECRETS_FILE
  mesail_load_secrets
  calls_test_expect "realtime gets a test call key" 1 "$(calls_test_app_key_names realtime)"
  calls_test_expect "identity gets no call key" 0 "$(calls_test_app_key_names identity)"
  calls_test_expect "the key is a P-256 key" 1 "$(calls_test_key_is_p256)"
}

calls_test_profiles() {
  MESAIL_OWNER=calls-test
  mkdir -p "$(run_folder)/secret-env" "$(run_folder)/apps/realtime/server"
  : > "$(run_folder)/apps/realtime/.env"
  : > "$(secrets_file realtime)"
  calls_test_expect "without a key there is no calls profile" native "$(profile_list realtime)"
  echo REALTIME_CALLS_KEY=made-up > "$(secrets_file realtime)"
  calls_test_expect "a call key adds the calls profile" native,calls "$(profile_list realtime)"
  echo REALTIME_CALLS_PREVIOUS=made-up >> "$(secrets_file realtime)"
  calls_test_expect "a previous key adds the rotation profile" native,calls,rotation "$(profile_list realtime)"
}

calls_test_floci() {
  calls_test_expect "the Floci realtime container gets the test call key" 1 \
    "$(sed -n '/^  realtime:$/,/^  router:$/p' "$(mesail_root)/docker-compose.yml" | grep -c -F 'REALTIME_CALLS_KEY: ${MESAIL_REALTIME_CALLS_KEY:?')"
}

calls_test_main() {
  calls_test_load_runner
  CALLS_TEST_WORK="$(mktemp -d "${TMPDIR:-/tmp}/mesail-calls-test.XXXXXX")"
  trap 'rm -rf "$CALLS_TEST_WORK"' EXIT
  export TMPDIR="$CALLS_TEST_WORK"
  calls_test_secrets
  calls_test_profiles
  calls_test_floci
}

calls_test_main
