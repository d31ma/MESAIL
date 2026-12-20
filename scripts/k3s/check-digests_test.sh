#!/usr/bin/env bash
# shellcheck shell=bash
set -uo pipefail

check_digests_test_fail() {
  echo "FAIL $1: $2" >&2
  exit 1
}

check_digests_test_expect_equal() {
  local name="$1" expected="$2" actual="$3"
  if [ "$expected" != "$actual" ]; then check_digests_test_fail "$name" "expected '$expected', got '$actual'"; fi
  echo "ok   $name"
}

check_digests_test_script() {
  echo "$(cd "$(dirname "$0")" && pwd)/check-digests.sh"
}

check_digests_test_hex() {
  printf 'a%.0s' $(seq 1 64)
}

check_digests_test_manifest() {
  local file="$1" image="$2"
  printf 'kind: Deployment\nspec:\n  template:\n    spec:\n      containers:\n        - name: app\n          image: %s\n' "$image" > "$file"
}

check_digests_test_run() {
  bash "$(check_digests_test_script)" "$@" > "$1.out" 2>&1
  echo "$?"
}

check_digests_test_main() {
  local root hex
  root="$(mktemp -d)"
  # shellcheck disable=SC2064
  trap "rm -rf '$root'" EXIT
  hex="$(check_digests_test_hex)"

  check_digests_test_manifest "$root/digest.yaml" "registry.mesail.local/mesail/directory@sha256:$hex"
  check_digests_test_expect_equal "a digest passes" 0 "$(check_digests_test_run "$root/digest.yaml")"

  check_digests_test_manifest "$root/tag.yaml" "registry.mesail.local/mesail/directory:dev"
  check_digests_test_expect_equal "a tag fails" 1 "$(check_digests_test_run "$root/tag.yaml")"

  check_digests_test_manifest "$root/latest.yaml" "registry.mesail.local/mesail/directory"
  check_digests_test_expect_equal "no tag and no digest fails" 1 "$(check_digests_test_run "$root/latest.yaml")"

  check_digests_test_manifest "$root/both.yaml" "registry.mesail.local/mesail/directory:dev@sha256:$hex"
  check_digests_test_expect_equal "a tag with a digest fails" 1 "$(check_digests_test_run "$root/both.yaml")"

  check_digests_test_manifest "$root/short.yaml" "registry.mesail.local/mesail/directory@sha256:abc123"
  check_digests_test_expect_equal "a short digest fails" 1 "$(check_digests_test_run "$root/short.yaml")"

  printf 'images:\n  - name: mesail/directory\n    newTag: dev\n' > "$root/kustomization.yaml"
  check_digests_test_expect_equal "a kustomize newTag fails" 1 "$(check_digests_test_run "$root/kustomization.yaml")"

  printf 'images:\n  - name: mesail/directory\n    digest: sha256:%s\n' "$hex" > "$root/kustomize-digest.yaml"
  check_digests_test_expect_equal "a kustomize digest passes" 0 "$(check_digests_test_run "$root/kustomize-digest.yaml")"

  mkdir -p "$root/folder"
  cp "$root/digest.yaml" "$root/folder/a.yaml"
  cp "$root/tag.yaml" "$root/folder/b.yml"
  check_digests_test_expect_equal "a folder is searched" 1 "$(check_digests_test_run "$root/folder")"

  check_digests_test_expect_equal "no files is an error" 2 "$(check_digests_test_run "$root/missing")"
  echo "all passed"
}

check_digests_test_main "$@"
