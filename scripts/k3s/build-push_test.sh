#!/usr/bin/env bash
# shellcheck shell=bash
set -uo pipefail

build_push_test_fail() {
  echo "FAIL $1: $2" >&2
  exit 1
}

build_push_test_expect_equal() {
  local name="$1" expected="$2" actual="$3"
  if [ "$expected" != "$actual" ]; then build_push_test_fail "$name" "expected '$expected', got '$actual'"; fi
  echo "ok   $name"
}

build_push_test_script() {
  echo "$(cd "$(dirname "$0")" && pwd)/build-push.sh"
}

build_push_test_hex() {
  printf "$1%.0s" $(seq 1 64)
}

build_push_test_fakes() {
  local folder="$1"
  mkdir -p "$folder/bin"
  cat > "$folder/bin/docker" << 'FAKE'
#!/bin/sh
case "$*" in *" save "*) while [ "$#" -gt 0 ]; do if [ "$1" = --output ]; then echo image > "$2"; fi; shift; done ;; esac
exit 0
FAKE
  cat > "$folder/bin/skopeo" << 'FAKE'
#!/bin/sh
case "$1" in
  copy) while [ "$#" -gt 0 ]; do if [ "$1" = --digestfile ]; then echo "sha256:$FAKE_PUSH_DIGEST" > "$2"; fi; shift; done ;;
  inspect) echo "sha256:$FAKE_REMOTE_DIGEST" ;;
esac
FAKE
  chmod +x "$folder/bin/docker" "$folder/bin/skopeo"
}

build_push_test_run() {
  local folder="$1" pushed="$2" remote="$3"
  MESAIL_LOG_DIR="$folder/logs" MESAIL_DIGESTS_FILE="$folder/digests.yaml" MESAIL_DOCKER="$folder/bin/docker" MESAIL_SKOPEO="$folder/bin/skopeo" \
    MESAIL_ZOT_AUTH="$folder/auth.json" FAKE_PUSH_DIGEST="$pushed" FAKE_REMOTE_DIGEST="$remote" \
    bash "$(build_push_test_script)" directory > "$folder/out.log" 2>&1
  echo "$?"
}

build_push_test_lines() {
  if [ ! -f "$1/digests.yaml" ]; then echo 0; return; fi
  grep -c '@sha256:' "$1/digests.yaml"
}

build_push_test_main() {
  local folder a b
  folder="$(mktemp -d)"
  # shellcheck disable=SC2064
  trap "rm -rf '$folder'" EXIT
  mkdir -p "$folder/logs"
  build_push_test_fakes "$folder"
  a="$(build_push_test_hex a)"
  b="$(build_push_test_hex b)"

  build_push_test_expect_equal "a matching digest is recorded" "0:1" "$(build_push_test_run "$folder" "$a" "$a"):$(build_push_test_lines "$folder")"
  build_push_test_expect_equal "the record names the mirror and the digest" 1 "$(grep -c "^  directory: registry.mesail.local/mesail/directory@sha256:$a\$" "$folder/digests.yaml")"
  bash "$(dirname "$(build_push_test_script)")/check-digests.sh" "$folder/digests.yaml" > /dev/null 2>&1
  build_push_test_expect_equal "digests.yaml is itself digest only" 0 "$?"

  rm -f "$folder/digests.yaml"
  build_push_test_expect_equal "a mismatch is refused and records nothing" "1:0" "$(build_push_test_run "$folder" "$a" "$b"):$(build_push_test_lines "$folder")"

  build_push_test_run "$folder" "$a" "$a" > /dev/null
  build_push_test_expect_equal "a moved tag is refused" "1:1" "$(build_push_test_run "$folder" "$b" "$b"):$(build_push_test_lines "$folder")"
  echo "all passed"
}

build_push_test_main "$@"
