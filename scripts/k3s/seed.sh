#!/usr/bin/env bash
set -uo pipefail
set +x
# shellcheck source-path=SCRIPTDIR
. "$(dirname "$0")/../floci/common.sh"

usage() {
  cat << 'TEXT'
Usage: scripts/k3s/seed.sh http://127.0.0.1:<port>

Seeds Mesail on the K3s dev node through a forward of its router: adds and verifies the hosted domains, adds the
pending domain and seeds the fixture people of deploy/floci/stack.json. It needs MESAIL_SERVICE_CLIENT_SECRET in the
environment and prints no value of it. scripts/k3s/test.sh --seed reads it from the node and calls this script.
It fails when a hosted domain is not verified or a person is not seeded.
TEXT
  exit 2
}

fail() {
  echo "FAIL: $1" >&2
  exit 1
}

check_base_url() {
  [[ "$1" =~ ^http://127\.0\.0\.1:[0-9]+$ ]] || fail "base URL must be http://127.0.0.1:<port>"
}

check_service_secret() {
  [ -n "${MESAIL_SERVICE_CLIENT_SECRET:-}" ] || fail "MESAIL_SERVICE_CLIENT_SECRET is not set"
}

prepare_log_folder() {
  export MESAIL_LOG_DIR="${MESAIL_LOG_DIR:-${MESAIL_K3S_LOGS:-$HOME/Library/Logs/local/MESAIL/k3s-seed}}"
  mkdir -p "$MESAIL_LOG_DIR"
}

seed_log() {
  echo "$MESAIL_LOG_DIR/seed.log"
}

seed_directory() {
  mesail_seed_directory "$1" 2>&1 | tee "$(seed_log)"
  [ "${PIPESTATUS[0]}" = 0 ] || fail "the directory was not seeded (see $(seed_log))"
}

check_domain_verified() {
  grep -q "^verify domain $1: 200 " "$(seed_log)" || fail "domain $1 is not verified (see $(seed_log))"
}

check_domains_verified() {
  local domain
  for domain in $(mesail_stack '.hostedDomains[]'); do
    check_domain_verified "$domain"
  done
}

check_people_seeded() {
  ! grep -q '^warning: the directory did not seed' "$(seed_log)" || fail "a person was not seeded (see $(seed_log))"
}

main() {
  [ "$#" = 1 ] || usage
  check_base_url "$1"
  check_service_secret
  prepare_log_folder
  seed_directory "$1"
  check_domains_verified
  check_people_seeded
}

main "$@"
