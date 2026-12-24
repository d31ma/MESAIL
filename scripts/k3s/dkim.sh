#!/usr/bin/env bash
set -uo pipefail
set +x
# shellcheck source-path=SCRIPTDIR
. "$(dirname "$0")/../floci/common.sh"
# shellcheck source-path=SCRIPTDIR
. "$(dirname "$0")/../floci/dkim.sh"
# shellcheck source-path=SCRIPTDIR
. "$(dirname "$0")/guest.sh"

usage() {
  cat << 'TEXT'
Usage: scripts/k3s/dkim.sh

Makes a throwaway Ed25519 DKIM key for every hosted domain of deploy/floci/stack.json, for the K3s dev node only.
The private keys go straight into Secret mesail-dkim on the node, over ssh on standard input. They are never
printed or written to a file on the Mac. The public records go into ConfigMap mesail-relay-sink-dkim.
When the node has both objects they are kept. When one is missing, both are made again.
The Mesail dev host must be running. Setting: MESAIL_K3S_NAMESPACE (develop).
TEXT
  exit 2
}

fail() {
  echo "FAIL: $1" >&2
  exit 1
}

secret_name() {
  echo mesail-dkim
}

records_name() {
  echo mesail-relay-sink-dkim
}

kubectl_on_node() {
  timeout 60 ssh -F "$(lima_folder)/ssh.config" -o ControlPath=none lima-mesail \
    "sudo k3s kubectl -n $(namespace) $*" 2> /dev/null
}

found_on_node() {
  kubectl_on_node get "$1" "$2" --ignore-not-found -o name
}

apply_on_node() {
  kubectl_on_node apply --server-side --force-conflicts --field-manager=mesail-dkim -f - > /dev/null
}

new_key() {
  openssl genpkey -algorithm ed25519 2> /dev/null
}

with_key() {
  DKIM_KEY="$2" jq -c --arg name "$(dkim_variable "$1")" '. + {($name): env.DKIM_KEY}'
}

with_record() {
  local name
  name="$(dkim_selector)._domainkey.$1"
  jq -c --arg name "$name" --arg record "$(printf '%s\n' "$2" | dkim_public_record)" '. + {($name): $record}'
}

make_key() {
  local domain="$1" key
  key="$(new_key)" || fail "openssl made no key for $domain"
  keys="$(printf '%s' "$keys" | with_key "$domain" "$key")" || fail "the key of $domain was not added"
  records="$(printf '%s' "$records" | with_record "$domain" "$key")" || fail "the record of $domain was not added"
}

make_keys() {
  local domain
  keys='{}'
  records='{}'
  for domain in $(mesail_stack '.hostedDomains[]'); do
    make_key "$domain"
  done
}

secret_manifest() {
  printf '%s' "$keys" | jq -c --arg name "$(secret_name)" --arg namespace "$(namespace)" \
    '{apiVersion: "v1", kind: "Secret", metadata: {name: $name, namespace: $namespace}, type: "Opaque", stringData: .}'
}

records_manifest() {
  jq -n -c --arg name "$(records_name)" --arg namespace "$(namespace)" --arg records "$records" \
    '{apiVersion: "v1", kind: "ConfigMap", metadata: {name: $name, namespace: $namespace}, data: {RELAY_SINK_DKIM_RECORDS: $records}}'
}

store_keys() {
  secret_manifest | apply_on_node || fail "the node did not take Secret $(secret_name)"
  records_manifest | apply_on_node || fail "the node did not take ConfigMap $(records_name)"
}

keys_on_node() {
  local secret config
  secret="$(found_on_node secret "$(secret_name)")" || fail "could not ask the node for Secret $(secret_name)"
  config="$(found_on_node configmap "$(records_name)")" || fail "could not ask the node for ConfigMap $(records_name)"
  [ -n "$secret" ] && [ -n "$config" ]
}

ensure_keys() {
  if keys_on_node; then
    echo "test DKIM keys are on the node (Secret $(secret_name), ConfigMap $(records_name)); kept"
    return
  fi
  make_keys
  store_keys
  echo "made test DKIM keys (Secret $(secret_name), ConfigMap $(records_name)); restart mail-out and mesail-relay-sink if they run"
}

main() {
  [ "$#" = 0 ] || usage
  ensure_keys
}

main "$@"
