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

k3s_test_seed_script() {
  echo "$(cd "$(dirname "$0")" && pwd)/seed.sh"
}

k3s_test_fake() {
  printf '#!/bin/sh\n%s\n' "$2" > "$1"
  chmod +x "$1"
}

k3s_test_fake_curl() {
  k3s_test_fake "$1" 'echo "curl $*" >> "$FAKE_LOG"
for url in "$@"; do :; done
case "$url" in
  */_router/ready) case "$FAKE_READY" in yes) printf 200;; *) printf 000; exit 7;; esac ;;
  */api/v1/identity/*) cat > /dev/null; echo "{\"accessToken\":\"fake-token-value\"}" ;;
  */verify) printf "%s time=0.01s" "$FAKE_VERIFY" ;;
  */api/v1/directory/*) printf "200 time=0.01s" ;;
  smtp://*) [ "$FAKE_GREETING" = yes ] || exit 28 ;;
  */messages) [ "$FAKE_LISTING" = yes ] || exit 7 ;;
  */api/v1/calls/live) [ "$FAKE_CALLS" = yes ] || exit 7 ;;
esac'
}

k3s_test_fake_ssh() {
  k3s_test_fake "$1" 'echo "ssh $*" >> "$FAKE_LOG"
case "$*" in
  *"get secret mesail-dkim "*) echo secret/mesail-dkim ;;
  *"get secret mesail-calls "*) echo secret/mesail-calls ;;
  *"get configmap mesail-relay-sink-dkim "*) echo configmap/mesail-relay-sink-dkim ;;
  *"get secret"*) printf "%s" "$FAKE_SECRET" ;;
  *"get service"*) [ "$FAKE_MAIL" != yes ] || echo service/fake ;;
  *) exec sleep 30 ;;
esac'
}

k3s_test_fake_go() {
  k3s_test_fake "$1" 'echo "go base=$MESAIL_BASE_URL $*" >> "$FAKE_LOG"
echo "env smtp=${MESAIL_SMTP_ADDR:-} sink=${MESAIL_RELAY_SINK_ADDR:-}" >> "$FAKE_LOG"
echo "env calls=${MESAIL_CALLS_URL:-};" >> "$FAKE_LOG"
echo "fixtures ana=${MESAIL_TOKEN_ANA:+set} operator=${MESAIL_TOKEN_OPERATOR:+set} password=${MESAIL_PASSWORD_ANA:+set} service=${MESAIL_SERVICE_CLIENT_SECRET:+set}" >> "$FAKE_LOG"'
}

k3s_test_fake_jq() {
  k3s_test_fake "$1" 'echo "jq $*" >> "$FAKE_LOG"; exec '"$(command -v jq)"' "$@"'
}

k3s_test_bin() {
  local bin="$1/bin"
  mkdir -p "$bin"
  k3s_test_fake_jq "$bin/jq"
  k3s_test_fake "$bin/lsof" 'echo "lsof $*" >> "$FAKE_LOG"
case "$*" in *"$FAKE_HOLDER_PORT"*) if [ -n "$FAKE_HOLDER" ]; then echo "COMMAND PID USER"; echo "$FAKE_HOLDER"; exit 0; fi ;; esac
exit 1'
  k3s_test_fake_curl "$bin/curl"
  k3s_test_fake_ssh "$bin/ssh"
  k3s_test_fake_go "$bin/go"
}

k3s_test_run() {
  local work="$1"
  shift
  : > "$work/log"
  rm -rf "$work/logs"
  FAKE_LOG="$work/log" FAKE_HOLDER="${HOLDER:-}" FAKE_HOLDER_PORT="${HOLDER_PORT:-}" FAKE_READY="${READY:-yes}" \
    FAKE_MAIL="${MAIL:-no}" FAKE_GREETING="${GREETING:-yes}" FAKE_LISTING="${LISTING:-yes}" FAKE_CALLS="${CALLS:-yes}" FAKE_VERIFY="${VERIFY:-200}" \
    FAKE_SECRET="${SECRET-fake-service-value}" MESAIL_K3S_READY_SECONDS=2 MESAIL_K3S_PORT=28080 \
    MESAIL_K3S_LOGS="$work/logs" PATH="$work/bin:$PATH" timeout 60 env ${TRACE:+SHELLOPTS=xtrace} bash "$(k3s_test_script)" "$@" > "$work/out" 2>&1
  echo "$?"
}

k3s_test_expect_absent() {
  local name="$1" text="$2" path="$3"
  if grep -r -q -F -- "$text" "$path" 2> /dev/null; then k3s_test_fail "$name" "'$text' is in $path"; fi
  echo "ok   $name"
}

k3s_test_expect_no_values() {
  local work="$1" path
  for path in "$work/out" "$work/logs"; do
    k3s_test_expect_absent "the service secret is not in $(basename "$path")" "fake-service-value" "$path"
    k3s_test_expect_absent "no token is in $(basename "$path")" "fake-token-value" "$path"
  done
  k3s_test_expect_absent "the service secret is on no command line" "fake-service-value" "$work/log"
}

k3s_test_mail() {
  local work="$1" status
  status="$(MAIL=yes k3s_test_run "$work")"
  k3s_test_expect "a node with the mail services runs the tests" 0 "$status"
  k3s_test_expect_contains "the tests get the mail addresses" "env smtp=127.0.0.1:22525 sink=127.0.0.1:12580" "$work/log"
  k3s_test_expect_contains "the SMTP forward targets the edge Service" "svc/mesail-smtp 22525:25" "$work/log"
  k3s_test_expect_contains "the listing forward targets the sink Service" "svc/mesail-relay-sink 12580:8025" "$work/log"
  k3s_test_expect_contains "both forwards stay on localhost" "127.0.0.1:22525:127.0.0.1:22525" "$work/log"
  k3s_test_expect_contains "the SMTP probe sends no mail" "--request NOOP smtp://127.0.0.1:22525" "$work/log"

  status="$(MESAIL_SMTP_ADDR=127.0.0.1:1 k3s_test_run "$work")"
  k3s_test_expect "a node without the mail services still runs the tests" 0 "$status"
  k3s_test_expect_contains "no stale mail address reaches the tests" "env smtp= sink=" "$work/log"
  k3s_test_expect_contains "it says which Service is missing" "Service mesail-smtp is not on the node" "$work/out"
  k3s_test_expect "no forward starts for a missing Service" 0 "$(grep -c 'svc/mesail-smtp' "$work/log")"

  status="$(MAIL=yes HOLDER='Python 4242 peregrine' HOLDER_PORT=:22525 k3s_test_run "$work")"
  k3s_test_expect "a taken SMTP port refuses the run" 1 "$status"
  k3s_test_expect_contains "the refusal names the SMTP port" "port 22525 is held by" "$work/out"

  status="$(MAIL=yes GREETING=no k3s_test_run "$work")"
  k3s_test_expect "an SMTP forward without a greeting fails the run" 1 "$status"
  k3s_test_expect_contains "it says the greeting is missing" "no SMTP greeting on 127.0.0.1:22525 within 2 s" "$work/out"

  status="$(MAIL=yes LISTING=no k3s_test_run "$work")"
  k3s_test_expect "a sink forward without a list fails the run" 1 "$status"
  k3s_test_expect_contains "it says the list is missing" "no message list on 127.0.0.1:12580 within 2 s" "$work/out"

  status="$(MAIL=yes HOLDER='ssh 77 peregrine' k3s_test_run "$work" --no-tunnel)"
  k3s_test_expect "no-tunnel makes no mail forward" 0 "$(grep -c '^ssh' "$work/log")"
}

k3s_test_calls() {
  local work="$1" status
  status="$(MAIL=yes k3s_test_run "$work")"
  k3s_test_expect "a node with the calls server runs the tests" 0 "$status"
  k3s_test_expect_contains "the tests get the calls address" "env calls=http://127.0.0.1:18120;" "$work/log"
  k3s_test_expect_contains "the calls forward targets the calls Service" "svc/mesail-calls 18120:8120" "$work/log"

  status="$(MESAIL_CALLS_URL=http://127.0.0.1:1 k3s_test_run "$work")"
  k3s_test_expect "a node without the calls server still runs the tests" 0 "$status"
  k3s_test_expect_contains "no stale calls address reaches the tests" "env calls=;" "$work/log"
  k3s_test_expect_contains "it says the calls Service is missing" "Service mesail-calls is not on the node" "$work/out"

  status="$(MAIL=yes CALLS=no k3s_test_run "$work")"
  k3s_test_expect "a calls forward without an answer fails the run" 1 "$status"
  k3s_test_expect_contains "it says the calls server is silent" "no calls server on 127.0.0.1:18120 within 2 s" "$work/out"

  status="$(k3s_test_run "$work" --dry-run)"
  k3s_test_expect_contains "a dry run lists the calls forward" "127.0.0.1:18120 -> svc/mesail-calls:8120" "$work/out"
}

k3s_test_tokens() {
  local work="$1" status
  status="$(k3s_test_run "$work" --tokens)"
  k3s_test_expect "a run with tokens passes" 0 "$status"
  k3s_test_expect_contains "the tests get tokens, passwords and the secret" "fixtures ana=set operator=set password=set service=set" "$work/log"
  k3s_test_expect "tokens alone seed nothing" 0 "$(grep -c '/api/v1/directory/' "$work/log")"
  k3s_test_expect_no_values "$work"

  status="$(SECRET='' k3s_test_run "$work" --tokens)"
  k3s_test_expect "an unreadable secret fails the run" 1 "$status"
  k3s_test_expect_contains "it says the secret was not read" "could not read the service client secret" "$work/out"
  k3s_test_expect "no test run starts without the secret" 0 "$(grep -c '^go' "$work/log")"

  status="$(k3s_test_run "$work")"
  k3s_test_expect "a plain run reads no secret" 0 "$(grep -c 'get secret' "$work/log")"
}

k3s_test_seed() {
  local work="$1" status
  status="$(k3s_test_run "$work" --seed)"
  k3s_test_expect "a seeding run passes" 0 "$status"
  k3s_test_expect_contains "the first domain is verified" "/api/v1/directory/domains/example.com/verify" "$work/log"
  k3s_test_expect_contains "the second domain is verified" "/api/v1/directory/domains/example.org/verify" "$work/log"
  k3s_test_expect_contains "the people are seeded" "/api/v1/directory/people/seed" "$work/log"
  k3s_test_expect_contains "the tests then get tokens" "fixtures ana=set operator=set password=set service=set" "$work/log"
  k3s_test_expect_contains "seeding sees to the test DKIM keys" "get secret mesail-dkim " "$work/log"
  k3s_test_expect_contains "seeding sees to the test call key" "get secret mesail-calls " "$work/log"
  k3s_test_expect_contains "it says the node keeps the call key" "the test call key is on the node" "$work/out"
  k3s_test_expect_contains "it says the node keeps them" "test DKIM keys are on the node" "$work/out"
  k3s_test_expect_no_values "$work"

  status="$(VERIFY=503 k3s_test_run "$work" --seed)"
  k3s_test_expect "a domain that is not verified fails the run" 1 "$status"
  k3s_test_expect_contains "it names the domain" "domain example.com is not verified" "$work/out"
  k3s_test_expect "no test run starts on a half seeded node" 0 "$(grep -c '^go' "$work/log")"

  status="$(PATH="$work/bin:$PATH" timeout 30 bash "$(k3s_test_seed_script)" http://127.0.0.1:28080 > "$work/out" 2>&1; echo "$?")"
  k3s_test_expect "seeding without the secret fails" 1 "$status"
  k3s_test_expect_contains "it names the missing variable" "MESAIL_SERVICE_CLIENT_SECRET is not set" "$work/out"
  status="$(MESAIL_SERVICE_CLIENT_SECRET=x timeout 30 bash "$(k3s_test_seed_script)" http://example.com:80 > "$work/out" 2>&1; echo "$?")"
  k3s_test_expect "seeding outside localhost is refused" 1 "$status"
}

k3s_test_secret_hidden() {
  local work="$1" status
  status="$(MESAIL_SERVICE_CLIENT_SECRET=made-up-env-value k3s_test_run "$work" --dry-run --seed)"
  k3s_test_expect "a dry run with the secret set passes" 0 "$status"
  k3s_test_expect_absent "the dry run does not show the secret" "made-up-env-value" "$work/out"
  k3s_test_expect_absent "the dry run writes the secret to no log" "made-up-env-value" "$work/logs"

  status="$(TRACE=yes k3s_test_run "$work" --seed)"
  k3s_test_expect "a seeding run with tracing asked for passes" 0 "$status"
  k3s_test_expect_no_values "$work"
}

k3s_test_dry_run() {
  local work="$1" status
  status="$(k3s_test_run "$work" --dry-run --seed)"
  k3s_test_expect "a dry run passes" 0 "$status"
  k3s_test_expect "a dry run starts no program" 0 "$(grep -c . "$work/log")"
  k3s_test_expect_contains "it lists the SMTP forward" "127.0.0.1:22525 -> svc/mesail-smtp:25" "$work/out"
  k3s_test_expect_contains "it lists the sink forward" "127.0.0.1:12580 -> svc/mesail-relay-sink:8025" "$work/out"
  k3s_test_expect_contains "it lists the key step" "scripts/k3s/dkim.sh" "$work/out"
  k3s_test_expect_contains "it lists the call key step" "scripts/k3s/calls.sh" "$work/out"
  k3s_test_expect_contains "it lists the seed step" "seed.sh http://127.0.0.1:28080" "$work/out"
  k3s_test_expect_contains "it lists the test run" "go test -tags blackbox -run ^TestK3s" "$work/out"
}

k3s_test_file_port() {
  local work="$1" status
  status="$(k3s_test_run "$work")"
  k3s_test_expect_absent "the port of the file links gets no warning" "makes file links" "$work/out"
  status="$(k3s_test_run "$work" --base-url http://127.0.0.1:28099)"
  k3s_test_expect "another port still runs the tests" 0 "$status"
  k3s_test_expect_contains "it says file links do not reach that port" "the node makes file links for http://127.0.0.1:28080, not for http://127.0.0.1:28099" "$work/out"
  k3s_test_expect_contains "it says which tests cannot pass and what to do" "tests that upload or download a file cannot pass there; use port 28080 for them" "$work/out"
}

k3s_test_main() {
  local work status
  work="$(mktemp -d "${TMPDIR:-/tmp}/mesail-k3s-test.XXXXXX")"
  K3S_TEST_WORK="$work"
  unset MESAIL_SMTP_ADDR MESAIL_RELAY_SINK_ADDR MESAIL_CALLS_URL MESAIL_SERVICE_CLIENT_SECRET MESAIL_LOG_DIR \
    MESAIL_TOKEN_ANA MESAIL_TOKEN_OPERATOR MESAIL_PASSWORD_ANA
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

  k3s_test_file_port "$work"
  k3s_test_mail "$work"
  k3s_test_calls "$work"
  k3s_test_tokens "$work"
  k3s_test_seed "$work"
  k3s_test_dry_run "$work"
  k3s_test_secret_hidden "$work"
}

k3s_test_main
