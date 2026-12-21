#!/usr/bin/env bash
set -uo pipefail

usage() {
  cat << 'TEXT'
Usage: scripts/k3s/test.sh [--no-tunnel | --base-url http://127.0.0.1:<port>]

Runs Mesail's blackbox flows against the router on the K3s dev node (ADR 0014, slice MSL-K43), from the Mac,
on 127.0.0.1 only. The Mesail dev host must be running (ask mesail-devhost for the slot first).
  1. checks that the host port is free and, if not, names the holder and stops;
  2. starts one ssh session (its own connection) that runs a bounded kubectl port-forward of svc/mesail-router in the guest and forwards the port to the Mac;
  3. waits, with a bound, for /_router/ready;
  4. runs the blackbox tests named by MESAIL_K3S_TESTS (default ^TestK3s) with MESAIL_BASE_URL set to the forward.
--no-tunnel: the dev host's own forward of that port is used (no ssh tunnel, no guest port-forward is started);
the port must then be held by the dev host (limactl or ssh).
--base-url: use any forward you made yourself (no port check, no tunnel); 127.0.0.1 only.
Settings: MESAIL_K3S_PORT (28080), MESAIL_K3S_READY_SECONDS (120), MESAIL_K3S_LIFETIME_SECONDS (900),
MESAIL_K3S_NAMESPACE (develop), MESAIL_K3S_TESTS, MESAIL_K3S_LOGS.
It changes nothing on the node. The Floci runner (scripts/int/floci.sh) is not used or changed.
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

port_holder() {
  lsof -nP -iTCP:"$(port)" -sTCP:LISTEN 2> /dev/null | sed -n '2p'
}

dev_host_holder() {
  case "$(port_holder | awk '{ print $1 }')" in
    limactl* | ssh*) return 0 ;;
  esac
  return 1
}

check_port_free() {
  local holder
  holder="$(port_holder)"
  [ -z "$holder" ] || fail "port $(port) is held by: $holder"
}

check_forward_present() {
  local holder
  holder="$(port_holder)"
  [ -n "$holder" ] || fail "nothing listens on port $(port); the dev host forward is not applied (run without --no-tunnel)"
  dev_host_holder || fail "port $(port) is held by: $holder (not the dev host)"
}

start_tunnel() {
  local lima="${LIMA_HOME:-/Volumes/HANGAR/mesail/lima}/mesail"
  ssh -tt -F "$lima/ssh.config" -o ControlPath=none -o ExitOnForwardFailure=yes -o ServerAliveInterval=10 \
    -L "127.0.0.1:$(port):127.0.0.1:$(port)" lima-mesail \
    "timeout ${MESAIL_K3S_LIFETIME_SECONDS:-900} sudo k3s kubectl -n ${MESAIL_K3S_NAMESPACE:-develop} port-forward --address 127.0.0.1 svc/mesail-router $(port):8080" \
    >> "$(log_folder)/tunnel.log" 2>&1 < /dev/null &
  CHILDREN="$CHILDREN $!"
}

router_answers() {
  [ "$(curl --silent --output /dev/null --max-time 3 --write-out '%{http_code}' "$(base_url)/_router/ready")" = 200 ]
}

base_url() {
  echo "${BASE_URL:-http://127.0.0.1:$(port)}"
}

wait_for_router() {
  local limit="${MESAIL_K3S_READY_SECONDS:-120}" started
  started="$(date +%s)"
  until router_answers; do
    [ $(($(date +%s) - started)) -lt "$limit" ] || fail "router did not answer /_router/ready within $limit s"
    sleep 1
  done
  echo "router ready at $(base_url)"
}

log_folder() {
  mkdir -p "$LOG_FOLDER"
  echo "$LOG_FOLDER"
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
  while [ "$#" -gt 0 ]; do
    case "$1" in
      --no-tunnel) TUNNEL=0 ;;
      --base-url) BASE_URL="${2:-}"; shift ;;
      -h | --help) usage ;;
      *) fail "unknown option $1 (see --help)" ;;
    esac
    shift
  done
}

check_base_url() {
  [[ "$BASE_URL" =~ ^http://127\.0\.0\.1:[0-9]+$ ]] || fail "base URL must be http://127.0.0.1:<port>"
}

open_forward() {
  if [ -n "$BASE_URL" ]; then check_base_url; return; fi
  if [ "$TUNNEL" = 0 ]; then check_forward_present; return; fi
  check_port_free || return 1
  start_tunnel
}

main() {
  CHILDREN=""
  LOG_FOLDER="${MESAIL_K3S_LOGS:-$HOME/Library/Logs/local/MESAIL/k3s-test/$(date +%Y%m%d-%H%M%S)}"
  parse_arguments "$@"
  trap stop_children EXIT
  open_forward || exit 1
  wait_for_router || exit 1
  run_blackbox
}

main "$@"
