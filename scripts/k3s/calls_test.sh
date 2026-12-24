#!/usr/bin/env bash
# shellcheck shell=bash disable=SC2016
set -uo pipefail

calls_test_fail() {
  echo "FAIL $1: $2" >&2
  exit 1
}

calls_test_expect() {
  local name="$1" expected="$2" actual="$3"
  if [ "$expected" != "$actual" ]; then calls_test_fail "$name" "expected '$expected', got '$actual'"; fi
  echo "ok   $name"
}

calls_test_folder() {
  cd "$(dirname "${BASH_SOURCE[0]}")" && pwd
}

calls_test_fake_ssh() {
  printf '#!/bin/sh\n%s\n' 'echo "ssh $*" >> "$FAKE_LOG"
case "$*" in
  *" get secret mesail-calls "*)
    [ "$FAKE_UNREACHABLE" != yes ] || exit 255
    [ "$FAKE_SECRET_THERE" != yes ] || echo secret/mesail-calls ;;
  *" apply "*)
    input="$(cat)"
    [ -z "$input" ] || printf "%s" "$input" > "$FAKE_STORE/Secret.json"
    echo "$input" >&2
    echo "$input"
    [ "$FAKE_REFUSED" != yes ] && [ -n "$input" ] || exit 1 ;;
  *) exit 1 ;;
esac' > "$1"
  chmod +x "$1"
}

calls_test_run() {
  local work="$1"
  shift
  : > "$work/log"
  rm -rf "$work/store"
  mkdir -p "$work/store"
  FAKE_LOG="$work/log" FAKE_STORE="$work/store" FAKE_SECRET_THERE="${SECRET_THERE:-no}" \
    FAKE_UNREACHABLE="${UNREACHABLE:-no}" FAKE_REFUSED="${REFUSED:-no}" PATH="$work/bin:$PATH" \
    timeout 60 env ${TRACE:+SHELLOPTS=xtrace} bash "$(calls_test_folder)/calls.sh" "$@" > "$work/out" 2>&1
  echo "$?"
}

calls_test_key() {
  jq -r '.stringData.MESAIL_REALTIME_CALLS_KEY // empty' "$1/store/Secret.json"
}

calls_test_stored() {
  find "$1/store" -type f | wc -l | tr -d ' '
}

calls_test_kind_of() {
  calls_test_key "$1" | base64 -d | openssl asn1parse -inform DER 2> /dev/null \
    | awk -F: '/OBJECT/ { print $NF }' | paste -s -d ' ' -
}

calls_test_no_key_in() {
  local work="$1" text="$2" path="$3" key
  key="$(calls_test_key "$work")"
  [ -n "$key" ] || calls_test_fail "$text" "no key was made, so the check proves nothing"
  if grep -q -F -- "${key:40:40}" "$path"; then calls_test_fail "$text" "key text is in $(basename "$path")"; fi
  echo "ok   $text"
}

calls_test_makes_key() {
  local work="$1"
  calls_test_expect "a node without the key gets one" 0 "$(calls_test_run "$work")"
  calls_test_expect "the secret is named and in the namespace" "mesail-calls develop Opaque" \
    "$(jq -r '"\(.metadata.name) \(.metadata.namespace) \(.type)"' "$work/store/Secret.json")"
  calls_test_expect "it holds one value" MESAIL_REALTIME_CALLS_KEY \
    "$(jq -r '.stringData | keys | join(" ")' "$work/store/Secret.json")"
  calls_test_expect "the value is one line" 1 "$(calls_test_key "$work" | wc -l | tr -d ' ')"
  calls_test_expect "the value is a PKCS #8 P-256 key" "id-ecPublicKey prime256v1" "$(calls_test_kind_of "$work")"
  calls_test_no_key_in "$work" "no key text is in the output" "$work/out"
  calls_test_no_key_in "$work" "no key is on a command line" "$work/log"
}

calls_test_traced() {
  local work="$1"
  calls_test_expect "a traced call still succeeds" 0 "$(TRACE=1 calls_test_run "$work")"
  calls_test_no_key_in "$work" "a traced call prints no key" "$work/out"
}

calls_test_keeps() {
  local work="$1"
  calls_test_expect "a node with the secret succeeds" 0 "$(SECRET_THERE=yes calls_test_run "$work")"
  calls_test_expect "and nothing is applied" 0 "$(calls_test_stored "$work")"
}

calls_test_refused() {
  local work="$1"
  calls_test_expect "a refused secret fails the step" 1 "$(REFUSED=yes calls_test_run "$work")"
  calls_test_no_key_in "$work" "a refusal that echoes the manifest prints no key" "$work/out"
}

calls_test_unreachable() {
  local work="$1"
  calls_test_expect "a node that does not answer fails the step" 1 "$(UNREACHABLE=yes calls_test_run "$work")"
  calls_test_expect "and no key is applied over an unknown one" 0 "$(calls_test_stored "$work")"
}

calls_test_no_openssl() {
  local work="$1"
  printf '#!/bin/sh\nexit 1\n' > "$work/bin/openssl"
  chmod +x "$work/bin/openssl"
  calls_test_expect "a failed key generator fails the step" 1 "$(calls_test_run "$work")"
  calls_test_expect "and stores no empty key" 0 "$(calls_test_stored "$work")"
  rm "$work/bin/openssl"
}

main() {
  local work
  work="$(mktemp -d)"
  # shellcheck disable=SC2064
  trap "rm -rf '$work'" EXIT
  mkdir -p "$work/bin"
  calls_test_fake_ssh "$work/bin/ssh"
  calls_test_makes_key "$work"
  calls_test_traced "$work"
  calls_test_keeps "$work"
  calls_test_refused "$work"
  calls_test_unreachable "$work"
  calls_test_no_openssl "$work"
}

main "$@"
