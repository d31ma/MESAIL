#!/usr/bin/env bash
# shellcheck shell=bash
set -uo pipefail
# shellcheck source-path=SCRIPTDIR
source "$(cd "$(dirname "$0")" && pwd)/tool-lock.sh"

tool_lock_test_gated_commit() {
  echo 48461b9dc7b3ff3ea0c52f2b8f29fb7c21b3a28c
}

tool_lock_test_needs_folder() {
  echo "set MESAIL_BYCKR_BUILDS to the folder that holds the gated BYCKR builds"
}

tool_lock_test_fail() {
  echo "FAIL $1: $2" >&2
  exit 1
}

tool_lock_test_expect_equal() {
  local name="$1" expected="$2" actual="$3"
  if [ "$expected" != "$actual" ]; then tool_lock_test_fail "$name" "expected '$expected', got '$actual'"; fi
  echo "ok   $name"
}

tool_lock_test_expect_failure() {
  local name="$1" text="$2"
  shift 2
  local output
  if output="$("$@" 2>&1)"; then tool_lock_test_fail "$name" "expected a failure, got '$output'"; fi
  if [[ "$output" != *"$text"* ]]; then tool_lock_test_fail "$name" "'$text' not in '$output'"; fi
  echo "ok   $name"
}

tool_lock_test_url_with() {
  local folder="$1" tool="$2" platform="$3"
  (
    if [ "$folder" = unset ]; then unset MESAIL_BYCKR_BUILDS; else export MESAIL_BYCKR_BUILDS="$folder"; fi
    tool_lock_url "$tool" "$platform"
  )
}

tool_lock_test_install_with() {
  local folder="$1" destination="$2"
  (
    if [ "$folder" = unset ]; then unset MESAIL_BYCKR_BUILDS; else export MESAIL_BYCKR_BUILDS="$folder"; fi
    "$(cd "$(dirname "$0")" && pwd)/install-tools.sh" "$destination" byckr
  )
}

tool_lock_test_version_and_checksums() {
  tool_lock_test_expect_equal "byckr version" "26.45.07-develop.48461b9" "$(tool_lock_version byckr)"
  tool_lock_test_expect_equal "byckr macos-arm64 checksum" "f76371d4c887a4ffa502ed5de40a69526d02ed41f32f741dcc33a9558aec923d" "$(tool_lock_field byckr macos-arm64 5)"
  tool_lock_test_expect_equal "byckr linux-arm64 checksum" "7e1e4727ea40e09ca41e84159188fb6c8b185797caf517c54678d0858081ffa8" "$(tool_lock_field byckr linux-arm64 5)"
}

tool_lock_test_no_invented_platforms() {
  tool_lock_test_expect_failure "no byckr build for linux-x64" "tools.lock has no byckr for linux-x64" tool_lock_entry byckr linux-x64
  tool_lock_test_expect_failure "no byckr build for macos-x64" "tools.lock has no byckr for macos-x64" tool_lock_entry byckr macos-x64
}

tool_lock_test_old_name_is_gone() {
  tool_lock_test_expect_failure "no fylo entry is left" "tools.lock has no fylo for macos-arm64" tool_lock_entry fylo macos-arm64
  tool_lock_test_expect_equal "the platform's tools do not include fylo" 0 "$(tool_lock_tools macos-arm64 | grep -c -x fylo)"
  tool_lock_test_expect_equal "the platform's tools include byckr" 1 "$(tool_lock_tools macos-arm64 | grep -c -x byckr)"
}

tool_lock_test_pins_the_gated_commit_without_a_local_path() {
  local platform entry
  for platform in macos-arm64 linux-arm64; do
    entry="$(tool_lock_entry byckr "$platform")" || tool_lock_test_fail "an entry for $platform" "missing"
    tool_lock_test_expect_equal "the $platform url names the gated build" 'file://${MESAIL_BYCKR_BUILDS}'"/$(tool_lock_test_gated_commit)/$platform/byckr" "$(echo "$entry" | awk '{ print $4 }')"
    tool_lock_test_expect_equal "the $platform entry installs the file as it is" "-" "$(echo "$entry" | awk '{ print $6 }')"
  done
  tool_lock_test_expect_equal "tools.lock holds no local path" 0 "$(grep -c -E '/(Users|home|Volumes)/' "$(tool_lock_file)")"
}

tool_lock_test_resolves_the_builds_folder() {
  local work="$1" commit
  commit="$(tool_lock_test_gated_commit)"
  tool_lock_test_expect_equal "the url uses the builds folder" "file://$work/builds/$commit/macos-arm64/byckr" "$(tool_lock_test_url_with "$work/builds" byckr macos-arm64)"
  tool_lock_test_expect_equal "a trailing slash is not doubled" "file://$work/builds/$commit/linux-arm64/byckr" "$(tool_lock_test_url_with "$work/builds/" byckr linux-arm64)"
  tool_lock_test_expect_equal "a released tool url is not changed" "https://go.dev/dl/go1.27.3.linux-arm64.tar.gz" "$(tool_lock_test_url_with unset go linux-arm64)"
}

tool_lock_test_asks_for_the_builds_folder() {
  tool_lock_test_expect_failure "an unset builds folder is named" "$(tool_lock_test_needs_folder), for example <folder>/fylo-builds" tool_lock_test_url_with unset byckr macos-arm64
  tool_lock_test_expect_failure "an empty builds folder is named" "$(tool_lock_test_needs_folder)" tool_lock_test_url_with "" byckr macos-arm64
  tool_lock_test_expect_failure "a relative builds folder is refused" "must be an absolute path" tool_lock_test_url_with relative/folder byckr macos-arm64
}

tool_lock_test_install_needs_the_builds_folder() {
  local work="$1"
  tool_lock_test_expect_failure "install says which folder is missing" "$(tool_lock_test_needs_folder)" tool_lock_test_install_with unset "$work/install-unset"
}

tool_lock_test_install_checks_the_checksum() {
  local work="$1" platform commit
  platform="$(tool_lock_platform)"
  commit="$(tool_lock_test_gated_commit)"
  if ! tool_lock_entry byckr "$platform" > /dev/null 2>&1; then echo "skip the checksum install check: no byckr entry for $platform"; return 0; fi
  mkdir -p "$work/fake/$commit/$platform"
  printf 'not the gated build\n' > "$work/fake/$commit/$platform/byckr"
  tool_lock_test_expect_failure "a file with another checksum is refused" "checksum mismatch" tool_lock_test_install_with "$work/fake" "$work/install-fake"
}

tool_lock_test_installs_the_caller_build() {
  local work="$1" builds="$2" platform file
  platform="$(tool_lock_platform)"
  file="$builds/$(tool_lock_test_gated_commit)/$platform/byckr"
  if [ -z "$builds" ] || [ ! -f "$file" ]; then echo "skip the install check: MESAIL_BYCKR_BUILDS does not hold the gated build for $platform"; return 0; fi
  tool_lock_test_install_with "$builds" "$work/install" > "$work/install.out" 2>&1 || tool_lock_test_fail "install byckr" "$(cat "$work/install.out")"
  tool_lock_test_expect_equal "the installed byckr prints the locked version" "$(tool_lock_version byckr)" "$("$work/install/bin/byckr" --version)"
}

tool_lock_test_main() {
  local work builds="${MESAIL_BYCKR_BUILDS:-}"
  work="$(mktemp -d)"
  tool_lock_test_version_and_checksums
  tool_lock_test_no_invented_platforms
  tool_lock_test_old_name_is_gone
  tool_lock_test_pins_the_gated_commit_without_a_local_path
  tool_lock_test_resolves_the_builds_folder "$work"
  tool_lock_test_asks_for_the_builds_folder
  tool_lock_test_install_needs_the_builds_folder "$work"
  tool_lock_test_install_checks_the_checksum "$work"
  tool_lock_test_installs_the_caller_build "$work" "$builds"
  rm -rf "$work"
  echo "tool-lock: all checks passed"
}

tool_lock_test_main
