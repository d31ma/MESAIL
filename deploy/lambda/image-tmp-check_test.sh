#!/usr/bin/env bash
set -uo pipefail

image_tmp_test_root() {
  cd "$(dirname "$0")/../.." && pwd
}

image_tmp_test_fail() {
  echo "FAIL $1: $2" >&2
  exit 1
}

# shellcheck disable=SC2016
image_tmp_test_make_docker() {
  mkdir -p "$1/bin"
  printf '#!/bin/sh\nprintf "%%s" "$FAKE_FOUND"\n' > "$1/bin/docker"
  chmod 755 "$1/bin/docker"
}

image_tmp_test_cleanup_lines() {
  grep -n 'rm -rf .*/tmp\|find /tmp' "$(image_tmp_test_root)/Dockerfile"
}

image_tmp_test_dockerfile_removes_dot_entries() {
  local old
  old="$(image_tmp_test_cleanup_lines | grep 'rm -rf' || true)"
  if [ -n "$old" ]; then image_tmp_test_fail "dockerfile cleanup" "a rm list leaves dot entries: $old"; fi
  local count
  count="$(image_tmp_test_cleanup_lines | grep -c 'find /tmp -mindepth 1 -delete')"
  if [ "$count" -lt 3 ]; then image_tmp_test_fail "dockerfile cleanup" "expected find cleanup in the tools, lambda and realtime stages, found $count"; fi
  echo "ok   dockerfile cleanup removes every entry of /tmp ($count stages)"
}

image_tmp_test_check_result() {
  local name="$1" found="$2" expected="$3" folder code
  folder="$(mktemp -d)"
  image_tmp_test_make_docker "$folder"
  PATH="$folder/bin:$PATH" FAKE_FOUND="$found" "$(image_tmp_test_root)/deploy/lambda/image-tmp-check.sh" some-image > "$folder/out" 2>&1
  code=$?
  rm -rf "$folder"
  if [ "$code" != "$expected" ]; then image_tmp_test_fail "$name" "expected rc $expected, got $code"; fi
  echo "ok   $name"
}

main() {
  image_tmp_test_dockerfile_removes_dot_entries
  image_tmp_test_check_result "clean image passes" "" 0
  image_tmp_test_check_result "root-owned dot folder fails" "/tmp/.yckr" 1
  echo "image-tmp-check_test: all passed"
}

main "$@"
