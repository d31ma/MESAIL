#!/usr/bin/env bash
# shellcheck shell=bash
set -uo pipefail
set +x

rotation_test_fail() {
  echo "FAIL $1" >&2
  exit 1
}

rotation_test_expect() {
  local name="$1" expected="$2" actual="$3"
  [ "$expected" = "$actual" ] || rotation_test_fail "$name: expected '$expected', got '$actual'"
  echo "ok   $name"
}

rotation_test_load_runner() {
  eval "$(sed '$d' "$(dirname "$0")/run-all.sh")"
}

rotation_test_made_up() {
  openssl rand -base64 32
}

rotation_test_made_up_key() {
  openssl genpkey -algorithm EC -pkeyopt ec_paramgen_curve:P-256 -outform DER 2> /dev/null | openssl base64 -A
}

rotation_test_old_key_line() {
  if [ "$1" = old-key ]; then echo "IDENTITY_SIGNING_PREVIOUS=$(rotation_test_made_up_key)"; fi
}

rotation_test_old_secret_line() {
  if [ "$1" = old-secret ]; then echo "SERVICE_CLIENT_PREVIOUS=made-up-old-service-secret-000000000000"; fi
}

rotation_test_write_secrets() {
  {
    echo "IDENTITY_CLIENT_SECRET=$(rotation_test_made_up)"
    echo "IDENTITY_ACCOUNT_SECRET=$(rotation_test_made_up)"
    echo "IDENTITY_SESSION_KEY=$(rotation_test_made_up)"
    echo "IDENTITY_SIGNING_KEY=$(rotation_test_made_up_key)"
    echo "SERVICE_CLIENT_SECRET=made-up-new-service-secret-000000000000"
    rotation_test_old_key_line "$1"
    rotation_test_old_secret_line "$2"
  } > "$(secrets_file identity)"
}

rotation_test_prepare() {
  mkdir -p "$(run_folder)/secret-env"
  copy_app identity
  : > "$(run_folder)/apps/identity/.env"
  printf '{ "server": { "host": "127.0.0.1", "port": 8101 } }\n' > "$(run_folder)/apps/identity/server/application.native.json"
  "$(kwyckr_binary)" bundle "$(run_folder)/apps/identity" > "$ROTATION_TEST_WORK/bundle.log" 2>&1 || rotation_test_fail "the identity bundle failed"
}

rotation_test_answers() {
  curl -sf -o /dev/null "$ROTATION_TEST_URL/health"
}

rotation_test_wait() {
  local tenths
  for ((tenths = 0; tenths < 1800; tenths++)); do
    if rotation_test_answers; then return 0; fi
    kill -0 "$ROTATION_TEST_SERVER" 2> /dev/null || break
    sleep 0.1
  done
  rotation_test_fail "identity did not start with profiles $(profile_list identity)"
}

rotation_test_start() {
  local port pair
  port="$(free_port)"
  pair="$(mesail_root)/scripts/start-pair.sh"
  ROTATION_TEST_URL="http://127.0.0.1:$port/api/v1/identity"
  (cd "$(run_folder)/apps/identity" && load_app_secrets identity && PATH="$(engine_path):$PATH" \
    exec "$pair" "$(run_folder)/apps/identity" --port "$port" --profile "$(profile_list identity)") > "$ROTATION_TEST_WORK/identity.log" 2>&1 &
  ROTATION_TEST_SERVER=$!
  rotation_test_wait
}

rotation_test_stop() {
  if [ -z "${ROTATION_TEST_SERVER:-}" ]; then return 0; fi
  kill -TERM "$ROTATION_TEST_SERVER" 2> /dev/null
  wait "$ROTATION_TEST_SERVER" 2> /dev/null
  ROTATION_TEST_SERVER=
}

rotation_test_listed_keys() {
  curl -sf "$ROTATION_TEST_URL/jwks" | jq '.keys | length'
}

rotation_test_token() {
  local status
  status="$(curl -s -o /dev/null -w '%{http_code}' -H 'content-type: application/json' \
    -d "{\"clientId\":\"mesail-service\",\"clientSecret\":\"made-up-$1-service-secret-000000000000\",\"domainId\":\"example.com\"}" \
    "$ROTATION_TEST_URL/service-token")"
  case "$status" in
    2*) echo given ;;
    *) echo refused ;;
  esac
}

rotation_test_case() {
  local name="$1" key="$2" secret="$3" listed="$4" old="$5"
  rotation_test_write_secrets "$key" "$secret"
  rotation_test_start
  rotation_test_expect "$name: public keys listed" "$listed" "$(rotation_test_listed_keys)"
  rotation_test_expect "$name: token for the new service secret" given "$(rotation_test_token new)"
  rotation_test_expect "$name: token for the old service secret" "$old" "$(rotation_test_token old)"
  rotation_test_stop
}

rotation_test_launcher() {
  local script="$1"
  (
    eval "$(sed '$d' "$(mesail_root)/$script")"
    MESAIL_APP_ROOT="$(run_folder)/apps/identity"
    IDENTITY_SIGNING_PREVIOUS=made-up SERVICE_CLIENT_PREVIOUS=made-up
    profiles
  )
}

rotation_test_launchers() {
  rotation_test_expect "the Lambda start adds both rotation profiles" \
    lambda,deploy,secrets,rotation,secretrotation "$(rotation_test_launcher deploy/lambda/start.sh)"
  rotation_test_expect "the container start adds both rotation profiles" \
    container,deploy,secrets,rotation,secretrotation "$(rotation_test_launcher deploy/container/start.sh)"
}

rotation_test_show_log() {
  [ "$1" = 0 ] || cat "$ROTATION_TEST_WORK/identity.log" >&2
}

rotation_test_clean_up() {
  local status=$?
  rotation_test_stop
  rotation_test_show_log "$status"
  rm -rf "$ROTATION_TEST_WORK"
}

rotation_test_main() {
  rotation_test_load_runner
  ROTATION_TEST_WORK="$(mktemp -d "${TMPDIR:-/tmp}/mesail-rotation-test.XXXXXX")"
  trap 'rotation_test_clean_up' EXIT
  export TMPDIR="$ROTATION_TEST_WORK"
  MESAIL_OWNER=rotation-test
  rotation_test_prepare
  rotation_test_case "no rotation" none none 1 refused
  rotation_test_case "both rotate" old-key old-secret 2 given
  rotation_test_case "only the signing key rotates" old-key none 2 refused
  rotation_test_case "only the service secret rotates" none old-secret 1 given
  rotation_test_launchers
  echo "all key rotation tests passed"
}

rotation_test_main
