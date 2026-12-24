#!/usr/bin/env bash
set -uo pipefail
set +x
# shellcheck source-path=SCRIPTDIR
. "$(dirname "$0")/guest.sh"

usage() {
  cat << 'TEXT'
Usage: scripts/k3s/calls.sh

Makes a throwaway P-256 key that signs the join tokens of group calls, for the K3s dev node only.
The key goes straight into Secret mesail-calls on the node, over ssh on standard input. It is never printed or
written to a file on the Mac. A Secret that is on the node is kept.
The Mesail dev host must be running. Setting: MESAIL_K3S_NAMESPACE (develop).
TEXT
  exit 2
}

fail() {
  echo "FAIL: $1" >&2
  exit 1
}

secret_name() {
  echo mesail-calls
}

apply_on_node() {
  kubectl_on_node apply --server-side --field-manager=mesail-calls -f - > /dev/null
}

new_key() {
  openssl genpkey -algorithm EC -pkeyopt ec_paramgen_curve:P-256 -outform DER 2> /dev/null | base64
}

secret_manifest() {
  jq -R -s -c --arg name "$(secret_name)" --arg namespace "$(namespace)" \
    'gsub("\\s"; "") | if . == "" then error("no key") else . end
    | {apiVersion: "v1", kind: "Secret", metadata: {name: $name, namespace: $namespace}, type: "Opaque",
       stringData: {MESAIL_REALTIME_CALLS_KEY: .}}' 2> /dev/null
}

store_key() {
  new_key | secret_manifest | apply_on_node || fail "no key was stored in Secret $(secret_name)"
}

ensure_key() {
  local found
  found="$(kubectl_on_node get secret "$(secret_name)" --ignore-not-found -o name)" \
    || fail "could not ask the node for Secret $(secret_name)"
  if [ -n "$found" ]; then
    echo "the test call key is on the node (Secret $(secret_name)); kept"
    return
  fi
  store_key
  echo "made the test call key (Secret $(secret_name)); restart realtime if it runs"
}

main() {
  [ "$#" = 0 ] || usage
  ensure_key
}

main "$@"
