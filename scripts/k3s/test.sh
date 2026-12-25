#!/usr/bin/env bash
# shellcheck source-path=SCRIPTDIR
set -uo pipefail
set +x
# shellcheck source-path=SCRIPTDIR
. "$(dirname "$0")/guest.sh"

usage() {
  cat << 'TEXT'
Usage: scripts/k3s/test.sh [--seed] [--tokens] [--dry-run] [--no-tunnel | --base-url http://127.0.0.1:<port>]

Runs Mesail's blackbox flows against the router on the K3s dev node (ADR 0014, slice MSL-K43), from the Mac,
on 127.0.0.1 only. The Mesail dev host must be running (ask mesail-devhost for the slot first).
  1. checks that the host port is free and, if not, names the holder and stops;
  2. starts one ssh session (its own connection) that runs a bounded kubectl port-forward of svc/mesail-router in the guest and forwards the port to the Mac;
  3. waits, with a bound, for /_router/ready;
  4. forwards the SMTP edge (svc/mesail-smtp, port 22525 on the Mac) and the relay sink list (svc/mesail-relay-sink,
     port 12580) the same way, and sets MESAIL_SMTP_ADDR and MESAIL_RELAY_SINK_ADDR. A Service that is not on the node
     is named in the output, its variable is not set and its tests skip. The calls server (svc/mesail-calls,
     port 18120) is forwarded the same way and sets MESAIL_CALLS_URL;
  5. runs the blackbox tests named by MESAIL_K3S_TESTS (default ^TestK3s) with MESAIL_BASE_URL set to the forward.
--tokens: reads the service client secret that the dev tool generated (Secret mesail on the node) into the
environment, without printing or writing it, signs in the fixture people of deploy/floci/stack.json and passes their
tokens and passwords to the tests.
--seed: as --tokens, and before the sign-in makes the test DKIM keys with scripts/k3s/dkim.sh and the test call key with
scripts/k3s/calls.sh, and seeds the node with scripts/k3s/seed.sh (verifies both domains).
--dry-run: prints the steps of this call and starts nothing.
--no-tunnel: the dev host's own forward of that port is used (no ssh tunnel, no guest port-forward is started,
so no mail forward either); the port must then be held by the dev host (limactl or ssh).
--base-url: use any forward you made yourself (no port check, no tunnel); 127.0.0.1 only.
Settings: MESAIL_K3S_PORT (28080), MESAIL_K3S_READY_SECONDS (120), MESAIL_K3S_LIFETIME_SECONDS (900),
MESAIL_K3S_NAMESPACE (develop), MESAIL_K3S_TESTS, MESAIL_K3S_LOGS, MESAIL_K3S_SMTP_PORT (22525),
MESAIL_K3S_SINK_PORT (12580),
MESAIL_K3S_CALLS_PORT (18120). A long run needs a longer lifetime and GOFLAGS=-timeout=60m.
File links are signed for the address in deploy/k3s/settings.json; on another port the run says so and goes on.
Only --seed changes data on the node. The Floci runner (scripts/int/floci.sh) is not used or changed.
TEXT
  exit 2
}

fail() {
  echo "FAIL: $1" >&2
  exit 1
}

root_folder() {
  cd "$(dirname "$0")/../.." && pwd
}

port() {
  echo "${MESAIL_K3S_PORT:-28080}"
}

mail_variable() {
  case "$1" in
    smtp) echo MESAIL_SMTP_ADDR ;;
    sink) echo MESAIL_RELAY_SINK_ADDR ;;
  esac
}

mail_port() {
  case "$1" in
    smtp) echo "${MESAIL_K3S_SMTP_PORT:-22525}" ;;
    sink) echo "${MESAIL_K3S_SINK_PORT:-12580}" ;;
  esac
}

mail_service() {
  case "$1" in
    smtp) echo mesail-smtp ;;
    sink) echo mesail-relay-sink ;;
  esac
}

mail_service_port() {
  case "$1" in
    smtp) echo 25 ;;
    sink) echo 8025 ;;
  esac
}

calls_port() {
  echo "${MESAIL_K3S_CALLS_PORT:-18120}"
}

calls_url() {
  echo "http://127.0.0.1:$(calls_port)"
}

calls_answers() {
  curl --fail --silent --output /dev/null --max-time 3 "$(calls_url)/api/v1/calls/live"
}

smtp_answers() {
  curl --silent --output /dev/null --max-time 3 --request NOOP "smtp://127.0.0.1:$(mail_port smtp)"
}

sink_answers() {
  curl --fail --silent --output /dev/null --max-time 3 "http://127.0.0.1:$(mail_port sink)/messages"
}

mail_silence() {
  case "$1" in
    smtp) echo "no SMTP greeting on 127.0.0.1:$(mail_port smtp)" ;;
    sink) echo "no message list on 127.0.0.1:$(mail_port sink)" ;;
  esac
}

port_holder() {
  lsof -nP -iTCP:"$1" -sTCP:LISTEN 2> /dev/null | sed -n '2p'
}

dev_host_holder() {
  case "$(port_holder "$(port)" | awk '{ print $1 }')" in
    limactl* | ssh*) return 0 ;;
  esac
  return 1
}

check_port_free() {
  local holder
  holder="$(port_holder "$1")"
  [ -z "$holder" ] || fail "port $1 is held by: $holder"
}

check_forward_present() {
  local holder
  holder="$(port_holder "$(port)")"
  [ -n "$holder" ] || fail "nothing listens on port $(port); the dev host forward is not applied (run without --no-tunnel)"
  dev_host_holder || fail "port $(port) is held by: $holder (not the dev host)"
}

start_forward() {
  local local_port="$1" service="$2" service_port="$3"
  ssh -tt -F "$(lima_folder)/ssh.config" -o ControlPath=none -o ExitOnForwardFailure=yes -o ServerAliveInterval=10 \
    -L "127.0.0.1:$local_port:127.0.0.1:$local_port" lima-mesail \
    "timeout ${MESAIL_K3S_LIFETIME_SECONDS:-900} sudo k3s kubectl -n $(namespace) port-forward --address 127.0.0.1 svc/$service $local_port:$service_port" \
    >> "$(log_folder)/tunnel.log" 2>&1 < /dev/null &
  CHILDREN="$CHILDREN $!"
}

guest() {
  timeout 60 ssh -F "$(lima_folder)/ssh.config" -o ControlPath=none lima-mesail "$1" 2>> "$(log_folder)/tunnel.log" < /dev/null
}

router_answers() {
  [ "$(curl --silent --output /dev/null --max-time 3 --write-out '%{http_code}' "$(base_url)/_router/ready")" = 200 ]
}

base_url() {
  echo "${BASE_URL:-http://127.0.0.1:$(port)}"
}

file_link_base() {
  jq -r '.attachments.attachments.link.base' "$(root_folder)/deploy/k3s/settings.json"
}

warn_file_port() {
  local links
  links="$(file_link_base)"
  [ "$links" = "$(base_url)/blobs" ] && return 0
  links="${links%/blobs}"
  echo "WARN: the node makes file links for $links, not for $(base_url). The tests that upload or download a file cannot pass there; use port ${links##*:} for them." >&2
}

wait_for() {
  local silence="$1" limit="${MESAIL_K3S_READY_SECONDS:-120}" started
  shift
  started="$(date +%s)"
  until "$@"; do
    [ $(($(date +%s) - started)) -lt "$limit" ] || fail "$silence within $limit s"
    sleep 1
  done
}

wait_for_router() {
  wait_for "router did not answer /_router/ready" router_answers
  echo "router ready at $(base_url)"
}

log_folder() {
  mkdir -p "$LOG_FOLDER"
  echo "$LOG_FOLDER"
}

service_on_node() {
  local found
  found="$(guest "sudo k3s kubectl -n $(namespace) get service $1 --ignore-not-found -o name")" \
    || fail "could not ask the node for Service $1 (see $(log_folder)/tunnel.log)"
  [ -n "$found" ]
}

open_mail_forward() {
  local kind="$1" variable
  variable="$(mail_variable "$kind")"
  check_port_free "$(mail_port "$kind")"
  start_forward "$(mail_port "$kind")" "$(mail_service "$kind")" "$(mail_service_port "$kind")"
  wait_for "$(mail_silence "$kind")" "${kind}_answers"
  export "$variable=127.0.0.1:$(mail_port "$kind")"
  echo "$variable=127.0.0.1:$(mail_port "$kind")"
}

skip_mail_forward() {
  unset "$(mail_variable "$1")"
  echo "Service $(mail_service "$1") is not on the node, so $(mail_variable "$1") is not set and its tests skip"
}

forward_mail() {
  if service_on_node "$(mail_service "$1")"; then open_mail_forward "$1"; return; fi
  skip_mail_forward "$1"
}

open_calls_forward() {
  check_port_free "$(calls_port)"
  start_forward "$(calls_port)" mesail-calls 8120
  wait_for "no calls server on 127.0.0.1:$(calls_port)" calls_answers
  MESAIL_CALLS_URL="$(calls_url)"
  export MESAIL_CALLS_URL
  echo "MESAIL_CALLS_URL=$MESAIL_CALLS_URL"
}

skip_calls_forward() {
  unset MESAIL_CALLS_URL
  echo "Service mesail-calls is not on the node, so MESAIL_CALLS_URL is not set and its test skips"
}

forward_calls() {
  if service_on_node mesail-calls; then open_calls_forward; return; fi
  skip_calls_forward
}

forward_mail_services() {
  if [ -n "$BASE_URL" ] || [ "$TUNNEL" = 0 ]; then return 0; fi
  forward_mail smtp
  forward_mail sink
  forward_calls
}

read_service_secret() {
  MESAIL_SERVICE_CLIENT_SECRET="$(guest "sudo k3s kubectl -n $(namespace) get secret mesail -o jsonpath='{.data.MESAIL_SERVICE_CLIENT_SECRET}' | base64 -d")"
  [ -n "$MESAIL_SERVICE_CLIENT_SECRET" ] || fail "could not read the service client secret of Secret mesail (see $(log_folder)/tunnel.log)"
  export MESAIL_SERVICE_CLIENT_SECRET
}

make_dkim_keys() {
  "$(root_folder)/scripts/k3s/dkim.sh" || fail "the test DKIM keys were not made"
}

make_call_key() {
  "$(root_folder)/scripts/k3s/calls.sh" || fail "the test call key was not made"
}

seed_node() {
  if [ "$SEED" = 0 ]; then return 0; fi
  make_dkim_keys
  make_call_key
  MESAIL_LOG_DIR="$(log_folder)" "$(root_folder)/scripts/k3s/seed.sh" "$(base_url)" || fail "the node was not seeded"
}

sign_in_person() {
  local username="$1" password="$2" name="$3" token
  token="$(mesail_sign_in "$(base_url)" "$username" "$password" 2> /dev/null)"
  [ -n "$token" ] || fail "no token for $username from identity"
  export "MESAIL_TOKEN_$name=$token" "MESAIL_PASSWORD_$name=$password"
}

sign_in_people() {
  local username password name
  while read -r username password name; do
    sign_in_person "$username" "$password" "$name"
  done < <(mesail_stack '.people[] | "\(.username) \(.password) \(.token)"')
  echo "fixture people signed in"
}

prepare_people() {
  if [ "$TOKENS" = 0 ]; then return 0; fi
  # shellcheck source=../floci/common.sh
  . "$(root_folder)/scripts/floci/common.sh"
  read_service_secret
  seed_node
  sign_in_people
}

plan_mail_forward() {
  echo "would forward 127.0.0.1:$(mail_port "$1") -> svc/$(mail_service "$1"):$(mail_service_port "$1"), if that Service is on the node, and set $(mail_variable "$1")"
}

plan_calls_forward() {
  echo "would forward 127.0.0.1:$(calls_port) -> svc/mesail-calls:8120, if that Service is on the node, and set MESAIL_CALLS_URL"
}

plan_forwards() {
  if [ -n "$BASE_URL" ]; then echo "would use the forward at $BASE_URL"; return; fi
  if [ "$TUNNEL" = 0 ]; then echo "would use the dev host forward of port $(port)"; return; fi
  echo "would forward 127.0.0.1:$(port) -> svc/mesail-router:8080 (namespace $(namespace))"
  plan_mail_forward smtp
  plan_mail_forward sink
  plan_calls_forward
}

plan_seed() {
  if [ "$SEED" = 0 ]; then return 0; fi
  echo "would make the test DKIM keys, if the node has none: scripts/k3s/dkim.sh"
  echo "would make the test call key, if the node has none: scripts/k3s/calls.sh"
  echo "would seed the node: scripts/k3s/seed.sh $(base_url)"
}

plan_people() {
  if [ "$TOKENS" = 0 ]; then return 0; fi
  echo "would read the service client secret from Secret mesail (never shown)"
  plan_seed
  echo "would sign in the fixture people"
}

print_plan() {
  echo "dry run: nothing is started, read or changed"
  plan_forwards
  echo "would wait for $(base_url)/_router/ready"
  plan_people
  echo "would run: go test -tags blackbox -run ${MESAIL_K3S_TESTS:-^TestK3s}"
}

run_blackbox() {
  cd "$(root_folder)/tests/blackbox" || return 1
  MESAIL_BASE_URL="$(base_url)" go test -tags blackbox -count=1 -v -run "${MESAIL_K3S_TESTS:-^TestK3s}" ./...
}

stop_children() {
  local child
  for child in $CHILDREN; do
    kill "$child" 2> /dev/null || true
  done
}

parse_arguments() {
  TUNNEL=1
  BASE_URL=""
  SEED=0
  TOKENS=0
  DRY_RUN=0
  while [ "$#" -gt 0 ]; do
    case "$1" in
      --no-tunnel) TUNNEL=0 ;;
      --seed) SEED=1; TOKENS=1 ;;
      --tokens) TOKENS=1 ;;
      --dry-run) DRY_RUN=1 ;;
      --base-url) BASE_URL="${2:-}"; shift ;;
      -h | --help) usage ;;
      *) fail "unknown option $1 (see --help)" ;;
    esac
    shift
  done
}

check_base_url() {
  if [ -z "$BASE_URL" ]; then return 0; fi
  [[ "$BASE_URL" =~ ^http://127\.0\.0\.1:[0-9]+$ ]] || fail "base URL must be http://127.0.0.1:<port>"
}

open_forward() {
  if [ -n "$BASE_URL" ]; then return 0; fi
  if [ "$TUNNEL" = 0 ]; then check_forward_present; return; fi
  check_port_free "$(port)"
  start_forward "$(port)" mesail-router 8080
}

run_steps() {
  trap stop_children EXIT
  warn_file_port
  open_forward
  wait_for_router
  forward_mail_services
  prepare_people
  run_blackbox
}

main() {
  CHILDREN=""
  LOG_FOLDER="${MESAIL_K3S_LOGS:-$HOME/Library/Logs/local/MESAIL/k3s-test/$(date +%Y%m%d-%H%M%S)}"
  parse_arguments "$@"
  check_base_url
  if [ "$DRY_RUN" = 1 ]; then print_plan; return; fi
  run_steps
}

main "$@"
