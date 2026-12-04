#!/usr/bin/env bash
# shellcheck shell=bash
set -uo pipefail

install_node_test_fail() {
  echo "FAIL $1: $2" >&2
  exit 1
}

install_node_test_expect_equal() {
  local name="$1" expected="$2" actual="$3"
  if [ "$expected" != "$actual" ]; then install_node_test_fail "$name" "expected '$expected', got '$actual'"; fi
  echo "ok   $name"
}

install_node_test_folder() {
  cd "$(dirname "$0")" && pwd
}

install_node_test_script() {
  echo "$(install_node_test_folder)/install-node.sh"
}

install_node_test_pinned_sha() {
  python3 -I -c 'import json,sys; print(json.load(open(sys.argv[1]))["k3s"]["files"]["k3s-arm64"])' "$(install_node_test_folder)/../../deploy/k3s/node/pins.json"
}

install_node_test_fake_host() {
  local folder="$1"
  mkdir -p "$folder"
  cat > "$folder/mesail-devhost" << 'FAKE_HOST'
#!/bin/sh
printf '%s\n' "$*" >> "$FAKE_HOST_LOG"
case "$3" in
  tee) cat > /dev/null ;;
  sha256sum) printf '%s  %s\n' "$FAKE_HOST_SHA" "$4" ;;
esac
exit 0
FAKE_HOST
  chmod +x "$folder/mesail-devhost"
}

install_node_test_run() {
  local work="$1" sha="$2"
  : > "$work/host.log"
  FAKE_HOST_LOG="$work/host.log" FAKE_HOST_SHA="$sha" MESAIL_K3S_STAGE="$work/stage" PATH="$work/bin:$PATH" \
    bash "$(install_node_test_script)" install_k3s_binary > "$work/run.out" 2>&1
  echo "$?"
}

install_node_test_count() {
  local pattern="$1" file="$2"
  grep -c -E -- "$pattern" "$file" | tr -d ' '
}

install_node_test_main() {
  local work sha
  work="$(mktemp -d)"
  # shellcheck disable=SC2064
  trap "rm -rf '$work'" EXIT
  mkdir -p "$work/stage"
  : > "$work/stage/k3s-arm64"
  install_node_test_fake_host "$work/bin"
  sha="$(install_node_test_pinned_sha)"

  install_node_test_expect_equal "the fake host stands in for mesail-devhost" "$work/bin/mesail-devhost" "$(PATH="$work/bin:$PATH" command -v mesail-devhost)"

  install_node_test_expect_equal "the k3s-binary step succeeds" 0 "$(install_node_test_run "$work" "$sha")"
  install_node_test_expect_equal "it copies the k3s binary to the guest" 1 "$(install_node_test_count '^exec sudo tee /usr/local/bin/k3s\.part$' "$work/host.log")"
  install_node_test_expect_equal "it checks the k3s binary's SHA-256" 1 "$(install_node_test_count '^exec sudo sha256sum /usr/local/bin/k3s$' "$work/host.log")"
  install_node_test_expect_equal "it writes config.yaml" 1 "$(install_node_test_count '^exec sudo tee /etc/rancher/k3s/config\.yaml\.part$' "$work/host.log")"
  install_node_test_expect_equal "it writes registries.yaml" 1 "$(install_node_test_count '^exec sudo tee /etc/rancher/k3s/registries\.yaml\.part$' "$work/host.log")"
  install_node_test_expect_equal "it makes no link in the guest" 0 "$(install_node_test_count '(^| )ln( |$)' "$work/host.log")"
  install_node_test_expect_equal "it never names kubectl in the guest" 0 "$(install_node_test_count 'kubectl' "$work/host.log")"
  install_node_test_expect_equal "the installer never links kubectl in any step" 0 "$(install_node_test_count '(^|[[:space:]])ln[[:space:]].*kubectl' "$(install_node_test_script)")"

  install_node_test_expect_equal "a wrong SHA-256 stops the step" 1 "$(install_node_test_run "$work" 0000)"
  install_node_test_expect_equal "a wrong SHA-256 writes no config" 0 "$(install_node_test_count 'config\.yaml' "$work/host.log")"
}

install_node_test_main "$@"
