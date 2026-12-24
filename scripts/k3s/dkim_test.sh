#!/usr/bin/env bash
# shellcheck shell=bash disable=SC2016
set -uo pipefail

dkim_test_fail() {
  echo "FAIL $1: $2" >&2
  exit 1
}

dkim_test_expect() {
  local name="$1" expected="$2" actual="$3"
  if [ "$expected" != "$actual" ]; then dkim_test_fail "$name" "expected '$expected', got '$actual'"; fi
  echo "ok   $name"
}

dkim_test_folder() {
  cd "$(dirname "${BASH_SOURCE[0]}")" && pwd
}

dkim_test_fake_ssh() {
  printf '#!/bin/sh\n%s\n' 'echo "ssh $*" >> "$FAKE_LOG"
case "$*" in
  *" get secret mesail-dkim "*) [ "$FAKE_SECRET_THERE" != yes ] || echo secret/mesail-dkim ;;
  *" get configmap mesail-relay-sink-dkim "*) [ "$FAKE_RECORDS_THERE" != yes ] || echo configmap/mesail-relay-sink-dkim ;;
  *" get "*) exit 1 ;;
  *" apply "*)
    input="$(cat)"
    kind="$(printf "%s" "$input" | jq -r .kind)"
    printf "%s" "$input" > "$FAKE_STORE/$kind.json"
    echo "$input" >&2
    [ "$FAKE_REFUSED" != "$kind" ] || exit 1 ;;
  *) exit 1 ;;
esac' > "$1"
  chmod +x "$1"
}

dkim_test_run() {
  local work="$1"
  shift
  : > "$work/log"
  rm -rf "$work/store"
  mkdir -p "$work/store"
  FAKE_LOG="$work/log" FAKE_STORE="$work/store" FAKE_SECRET_THERE="${SECRET_THERE:-no}" \
    FAKE_RECORDS_THERE="${RECORDS_THERE:-no}" FAKE_REFUSED="${REFUSED:-none}" PATH="$work/bin:$PATH" \
    timeout 60 env ${TRACE:+SHELLOPTS=xtrace} bash "$(dkim_test_folder)/dkim.sh" "$@" > "$work/out" 2>&1
  echo "$?"
}

dkim_test_key() {
  jq -r --arg name "$2" '.stringData[$name] // empty' "$1/store/Secret.json"
}

dkim_test_record() {
  jq -r '.data.RELAY_SINK_DKIM_RECORDS' "$1/store/ConfigMap.json" | jq -r --arg name "$2" '.[$name] // empty'
}

dkim_test_public_of() {
  printf 'v=DKIM1; k=ed25519; p=%s' "$(printf '%s\n' "$1" | openssl pkey -pubout -outform DER | tail -c 32 | base64)"
}

dkim_test_stored() {
  (cd "$1/store" && find . -type f | sed 's|^\./||' | sort | paste -s -d ' ' -)
}

dkim_test_pair() {
  local work="$1" domain="$2" variable="$3" key
  key="$(dkim_test_key "$work" "$variable")"
  dkim_test_expect "the record of $domain is the public half of $variable" \
    "$(dkim_test_public_of "$key")" "$(dkim_test_record "$work" "mesail._domainkey.$domain")"
}

dkim_test_no_key_in() {
  local work="$1" text="$2" path="$3" variable line
  if grep -q -F -- "PRIVATE KEY" "$path"; then dkim_test_fail "$text" "a PEM key is in $(basename "$path")"; fi
  for variable in MESAIL_SECRET_DKIM_EXAMPLE_COM_MESAIL MESAIL_SECRET_DKIM_EXAMPLE_ORG_MESAIL; do
    line="$(dkim_test_key "$work" "$variable" | sed -n 2p)"
    [ -n "$line" ] || dkim_test_fail "$text" "no key was made, so the check proves nothing"
    if grep -q -F -- "$line" "$path"; then dkim_test_fail "$text" "key text is in $(basename "$path")"; fi
  done
  echo "ok   $text"
}

dkim_test_makes_keys() {
  local work="$1"
  dkim_test_expect "a node without keys gets them" 0 "$(dkim_test_run "$work")"
  dkim_test_expect "the secret is named and in the namespace" "mesail-dkim develop Opaque" \
    "$(jq -r '"\(.metadata.name) \(.metadata.namespace) \(.type)"' "$work/store/Secret.json")"
  dkim_test_expect "the secret holds one key per hosted domain" \
    "MESAIL_SECRET_DKIM_EXAMPLE_COM_MESAIL MESAIL_SECRET_DKIM_EXAMPLE_ORG_MESAIL" \
    "$(jq -r '.stringData | keys | join(" ")' "$work/store/Secret.json")"
  dkim_test_expect "the records are a config map for the sink" "mesail-relay-sink-dkim develop" \
    "$(jq -r '"\(.metadata.name) \(.metadata.namespace)"' "$work/store/ConfigMap.json")"
  dkim_test_pair "$work" example.com MESAIL_SECRET_DKIM_EXAMPLE_COM_MESAIL
  dkim_test_pair "$work" example.org MESAIL_SECRET_DKIM_EXAMPLE_ORG_MESAIL
  dkim_test_no_key_in "$work" "no key text is in the output" "$work/out"
  dkim_test_no_key_in "$work" "no key is on a command line" "$work/log"
}

dkim_test_traced() {
  local work="$1"
  dkim_test_expect "a traced call still succeeds" 0 "$(TRACE=1 dkim_test_run "$work")"
  dkim_test_no_key_in "$work" "a traced call prints no key" "$work/out"
}

dkim_test_keeps() {
  local work="$1"
  dkim_test_expect "a node with both objects succeeds" 0 "$(SECRET_THERE=yes RECORDS_THERE=yes dkim_test_run "$work")"
  dkim_test_expect "and nothing is applied" "" "$(dkim_test_stored "$work")"
}

dkim_test_half() {
  local work="$1"
  dkim_test_expect "a secret without records is made again" 0 "$(SECRET_THERE=yes dkim_test_run "$work")"
  dkim_test_expect "with both objects" "ConfigMap.json Secret.json" "$(dkim_test_stored "$work")"
}

dkim_test_refused() {
  local work="$1" status
  status="$(REFUSED=Secret dkim_test_run "$work")"
  dkim_test_expect "a refused secret fails the step" 1 "$status"
  dkim_test_expect "and no record is applied for it" "Secret.json" "$(dkim_test_stored "$work")"
  dkim_test_no_key_in "$work" "a refusal that echoes the manifest prints no key" "$work/out"
}

dkim_test_floci() {
  local work="$1" variables
  mkdir -p "$work/floci-tmp" "$work/floci-logs"
  variables="$(TMPDIR="$work/floci-tmp" MESAIL_LOG_DIR="$work/floci-logs" \
    bash -c 'eval "$(sed "\$d" "$0")" && dkim_keys mail-out' "$(dkim_test_folder)/../floci/deploy.sh" | jq -s add)"
  dkim_test_expect "the Floci deploy still writes a matching record" \
    "$(dkim_test_public_of "$(jq -r .MESAIL_SECRET_DKIM_EXAMPLE_COM_MESAIL <<< "$variables")")" \
    "$(cat "$work/floci-logs/dkim-records/mesail._domainkey.example.com" 2> /dev/null)"
}

main() {
  local work
  work="$(mktemp -d)"
  # shellcheck disable=SC2064
  trap "rm -rf '$work'" EXIT
  mkdir -p "$work/bin"
  dkim_test_fake_ssh "$work/bin/ssh"
  dkim_test_makes_keys "$work"
  dkim_test_traced "$work"
  dkim_test_keeps "$work"
  dkim_test_half "$work"
  dkim_test_refused "$work"
  dkim_test_floci "$work"
}

main "$@"
