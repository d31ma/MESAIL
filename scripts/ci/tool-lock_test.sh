#!/usr/bin/env bash
# shellcheck shell=bash
set -uo pipefail
# shellcheck source-path=SCRIPTDIR
source "$(cd "$(dirname "$0")" && pwd)/tool-lock.sh"

tool_lock_test_byckr_commit() {
  echo 2007bd49ad3829323b6b39fcd91107bb138c0439
}

tool_lock_test_kwyckr_commit() {
  echo 0e31dd3a3f1e058a172f1e1e79582b69886d4ae9
}

tool_lock_test_byckr_message() {
  echo "set MESAIL_BYCKR_BUILDS to the folder that holds the gated BYCKR builds, for example <folder>/fylo-builds"
}

tool_lock_test_kwyckr_message() {
  echo "set MESAIL_KWYCKR_BUILDS to the folder that holds the KWYCKR builds, for example <folder>/kwyckr-builds"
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

tool_lock_test_set_folder() {
  local variable="$1" folder="$2"
  if [ "$folder" = unset ]; then unset "$variable"; return; fi
  export "$variable=$folder"
}

tool_lock_test_url_with() {
  local variable="$1" folder="$2" tool="$3" platform="$4"
  (
    unset MESAIL_BYCKR_BUILDS MESAIL_KWYCKR_BUILDS
    tool_lock_test_set_folder "$variable" "$folder"
    tool_lock_url "$tool" "$platform"
  )
}

tool_lock_test_install_with() {
  local variable="$1" folder="$2" destination="$3" tool="$4"
  (
    unset MESAIL_BYCKR_BUILDS MESAIL_KWYCKR_BUILDS
    tool_lock_test_set_folder "$variable" "$folder"
    "$(cd "$(dirname "$0")" && pwd)/install-tools.sh" "$destination" "$tool"
  )
}

tool_lock_test_has_entry() {
  tool_lock_entry "$1" "$(tool_lock_platform)" > /dev/null 2>&1
}

tool_lock_test_byckr_version_and_checksums() {
  tool_lock_test_expect_equal "byckr version" "26.45.07-develop.2007bd4" "$(tool_lock_version byckr)"
  tool_lock_test_expect_equal "byckr macos-arm64 checksum" "53713baf104469311192cd1fa58828250bc479fefc7949c426f1062ead1d8df1" "$(tool_lock_field byckr macos-arm64 5)"
  tool_lock_test_expect_equal "byckr linux-arm64 checksum" "e6f5a999944d1f7e3fa6d3ba31183cd9b69c30327c6348fce32020c82b175cda" "$(tool_lock_field byckr linux-arm64 5)"
  tool_lock_test_expect_equal "the earlier byckr build is not named in the lock" 0 "$(grep -c '48461b9' "$(tool_lock_file)")"
}

tool_lock_test_repository_file() {
  echo "$(cd "$(dirname "$0")/../.." && pwd)/$1"
}

tool_lock_test_defaults_follow_the_lock() {
  local dockerfile version
  dockerfile="$(tool_lock_test_repository_file Dockerfile)"
  version="$(tool_lock_version byckr)"
  tool_lock_test_expect_equal "the Dockerfile names the pinned byckr version" "ARG BYCKR_VERSION=$version" "$(grep '^ARG BYCKR_VERSION=' "$dockerfile")"
  tool_lock_test_expect_equal "the Dockerfile names the pinned linux-arm64 checksum" "ARG BYCKR_SHA256_ARM64=$(tool_lock_field byckr linux-arm64 5)" "$(grep '^ARG BYCKR_SHA256_ARM64=' "$dockerfile")"
  tool_lock_test_expect_equal "the native run looks in the pinned byckr folder" 1 "$(grep -c "Tools/byckr-$version}" "$(tool_lock_test_repository_file scripts/native/run-all.sh)")"
  tool_lock_test_expect_equal "the devicebox test looks in the pinned byckr folder" 1 "$(grep -c "\"byckr-$version\"" "$(tool_lock_test_repository_file apps/devicebox/server/packages/devicebox/fyloStorage_test.go)")"
}

tool_lock_test_no_invented_byckr_platforms() {
  tool_lock_test_expect_failure "no byckr build for linux-x64" "tools.lock has no byckr for linux-x64" tool_lock_entry byckr linux-x64
  tool_lock_test_expect_failure "no byckr build for macos-x64" "tools.lock has no byckr for macos-x64" tool_lock_entry byckr macos-x64
}

tool_lock_test_old_name_is_gone() {
  tool_lock_test_expect_failure "no fylo entry is left" "tools.lock has no fylo for macos-arm64" tool_lock_entry fylo macos-arm64
  tool_lock_test_expect_equal "the platform's tools do not include fylo" 0 "$(tool_lock_tools macos-arm64 | grep -c -x fylo)"
  tool_lock_test_expect_equal "the platform's tools include byckr" 1 "$(tool_lock_tools macos-arm64 | grep -c -x byckr)"
}

tool_lock_test_byckr_pins_the_gated_commit() {
  local platform entry
  for platform in macos-arm64 linux-arm64; do
    entry="$(tool_lock_entry byckr "$platform")" || tool_lock_test_fail "an entry for $platform" "missing"
    tool_lock_test_expect_equal "the byckr $platform url names the gated build" 'file://${MESAIL_BYCKR_BUILDS}'"/$(tool_lock_test_byckr_commit)/$platform/byckr" "$(echo "$entry" | awk '{ print $4 }')"
    tool_lock_test_expect_equal "the byckr $platform entry installs the file as it is" "-" "$(echo "$entry" | awk '{ print $6 }')"
  done
}

tool_lock_test_ty_is_the_kwyckr_build() {
  local entry
  entry="$(tool_lock_entry ty macos-arm64)" || tool_lock_test_fail "a ty entry for macos-arm64" "missing"
  tool_lock_test_expect_equal "ty version is the string the build prints" "26.46.02" "$(tool_lock_version ty)"
  tool_lock_test_expect_equal "the ty macos-arm64 url names KWYCKR develop 0e31dd3a3" 'file://${MESAIL_KWYCKR_BUILDS}'"/$(tool_lock_test_kwyckr_commit)/macos-arm64/ty" "$(echo "$entry" | awk '{ print $4 }')"
  tool_lock_test_expect_equal "the ty macos-arm64 checksum" "dac86c2e800a6aad2b9bd9b131501e55376ee7962448fbf9a2c64c02b1b66944" "$(echo "$entry" | awk '{ print $5 }')"
  tool_lock_test_expect_equal "the ty entry installs the file as it is" "-" "$(echo "$entry" | awk '{ print $6 }')"
}

tool_lock_test_no_invented_ty_platforms() {
  tool_lock_test_expect_failure "no ty build for linux-x64" "tools.lock has no ty for linux-x64" tool_lock_entry ty linux-x64
  tool_lock_test_expect_failure "no ty build for linux-arm64" "tools.lock has no ty for linux-arm64" tool_lock_entry ty linux-arm64
  tool_lock_test_expect_failure "no ty build for macos-x64" "tools.lock has no ty for macos-x64" tool_lock_entry ty macos-x64
  tool_lock_test_expect_equal "only one ty entry" 1 "$(awk '$1 == "ty"' "$(tool_lock_file)" | wc -l | tr -d ' ')"
}

tool_lock_test_no_release_url_or_local_path() {
  tool_lock_test_expect_equal "no TACHYON release url is left" 0 "$(grep -c 'github.com/d31ma/' "$(tool_lock_file)")"
  tool_lock_test_expect_equal "tools.lock holds no local path" 0 "$(grep -c -E '/(Users|home|Volumes)/' "$(tool_lock_file)")"
}

tool_lock_test_resolves_the_builds_folders() {
  local work="$1"
  tool_lock_test_expect_equal "the byckr url uses MESAIL_BYCKR_BUILDS" "file://$work/builds/$(tool_lock_test_byckr_commit)/macos-arm64/byckr" "$(tool_lock_test_url_with MESAIL_BYCKR_BUILDS "$work/builds" byckr macos-arm64)"
  tool_lock_test_expect_equal "a trailing slash is not doubled" "file://$work/builds/$(tool_lock_test_byckr_commit)/linux-arm64/byckr" "$(tool_lock_test_url_with MESAIL_BYCKR_BUILDS "$work/builds/" byckr linux-arm64)"
  tool_lock_test_expect_equal "the ty url uses MESAIL_KWYCKR_BUILDS" "file://$work/kwyckr/$(tool_lock_test_kwyckr_commit)/macos-arm64/ty" "$(tool_lock_test_url_with MESAIL_KWYCKR_BUILDS "$work/kwyckr" ty macos-arm64)"
  tool_lock_test_expect_equal "a released tool url is not changed" "https://go.dev/dl/go1.27.3.linux-arm64.tar.gz" "$(tool_lock_test_url_with MESAIL_KWYCKR_BUILDS unset go linux-arm64)"
}

tool_lock_test_asks_for_the_right_folder() {
  tool_lock_test_expect_failure "an unset byckr folder is named" "$(tool_lock_test_byckr_message)" tool_lock_test_url_with MESAIL_BYCKR_BUILDS unset byckr macos-arm64
  tool_lock_test_expect_failure "an empty byckr folder is named" "$(tool_lock_test_byckr_message)" tool_lock_test_url_with MESAIL_BYCKR_BUILDS "" byckr macos-arm64
  tool_lock_test_expect_failure "an unset ty folder is named" "$(tool_lock_test_kwyckr_message)" tool_lock_test_url_with MESAIL_KWYCKR_BUILDS unset ty macos-arm64
  tool_lock_test_expect_failure "an empty ty folder is named" "$(tool_lock_test_kwyckr_message)" tool_lock_test_url_with MESAIL_KWYCKR_BUILDS "" ty macos-arm64
  tool_lock_test_expect_failure "a relative ty folder is refused" "MESAIL_KWYCKR_BUILDS must be an absolute path" tool_lock_test_url_with MESAIL_KWYCKR_BUILDS relative/folder ty macos-arm64
  tool_lock_test_expect_failure "the byckr folder does not stand in for the ty folder" "$(tool_lock_test_kwyckr_message)" tool_lock_test_url_with MESAIL_BYCKR_BUILDS /some/folder ty macos-arm64
}

tool_lock_test_install_needs_the_builds_folders() {
  local work="$1"
  tool_lock_test_expect_failure "byckr install says which folder is missing" "$(tool_lock_test_byckr_message)" tool_lock_test_install_with MESAIL_BYCKR_BUILDS unset "$work/install-byckr-unset" byckr
  if ! tool_lock_test_has_entry ty; then echo "skip the ty install checks: no ty entry for $(tool_lock_platform)"; return 0; fi
  tool_lock_test_expect_failure "ty install says which folder is missing" "$(tool_lock_test_kwyckr_message)" tool_lock_test_install_with MESAIL_KWYCKR_BUILDS unset "$work/install-ty-unset" ty
}

tool_lock_test_install_checks_the_checksums() {
  local work="$1" platform
  platform="$(tool_lock_platform)"
  if tool_lock_test_has_entry byckr; then
    mkdir -p "$work/fake-byckr/$(tool_lock_test_byckr_commit)/$platform"
    printf 'not the gated build\n' > "$work/fake-byckr/$(tool_lock_test_byckr_commit)/$platform/byckr"
    tool_lock_test_expect_failure "a byckr file with another checksum is refused" "checksum mismatch" tool_lock_test_install_with MESAIL_BYCKR_BUILDS "$work/fake-byckr" "$work/install-fake-byckr" byckr
  fi
  if tool_lock_test_has_entry ty; then
    mkdir -p "$work/fake-ty/$(tool_lock_test_kwyckr_commit)/$platform"
    printf 'not the KWYCKR build\n' > "$work/fake-ty/$(tool_lock_test_kwyckr_commit)/$platform/ty"
    tool_lock_test_expect_failure "a ty file with another checksum is refused" "checksum mismatch" tool_lock_test_install_with MESAIL_KWYCKR_BUILDS "$work/fake-ty" "$work/install-fake-ty" ty
  fi
}

tool_lock_test_names_the_fix_for_a_released_binary() {
  local work="$1" output
  if ! tool_lock_test_has_entry ty; then echo "skip the pinned-binary check: no ty entry for $(tool_lock_platform)"; return 0; fi
  printf 'a released ty\n' > "$work/released-ty"
  output="$(tool_lock_verify_binary ty "$work/released-ty" 2>&1)"
  tool_lock_test_expect_equal "a binary with another checksum is refused" 1 "$(echo "$output" | grep -c 'checksum mismatch for')"
  tool_lock_test_expect_equal "the refusal names the installer and MESAIL_TY" 1 "$(echo "$output" | grep -c 'scripts/ci/install-tools.sh <folder> ty, or set MESAIL_TY')"
}

tool_lock_test_installs_from_a_temp_folder() {
  local work="$1" tool="$2" variable="$3" commit="$4" source_folder="$5" platform file
  platform="$(tool_lock_platform)"
  file="$source_folder/$commit/$platform/$tool"
  if [ -z "$source_folder" ] || [ ! -f "$file" ] || ! tool_lock_test_has_entry "$tool"; then echo "skip the $tool install check: $variable does not hold the build for $platform"; return 0; fi
  mkdir -p "$work/real-$tool/$commit/$platform"
  ln -s "$file" "$work/real-$tool/$commit/$platform/$tool"
  tool_lock_test_install_with "$variable" "$work/real-$tool" "$work/install-$tool" "$tool" > "$work/install-$tool.out" 2>&1 || tool_lock_test_fail "install $tool" "$(cat "$work/install-$tool.out")"
  tool_lock_test_expect_equal "the installed $tool prints the locked version" "$(tool_lock_version "$tool")" "$("$work/install-$tool/bin/$tool" --version)"
}

tool_lock_test_main() {
  local work byckr_builds="${MESAIL_BYCKR_BUILDS:-}" kwyckr_builds="${MESAIL_KWYCKR_BUILDS:-}"
  work="$(mktemp -d)"
  tool_lock_test_byckr_version_and_checksums
  tool_lock_test_defaults_follow_the_lock
  tool_lock_test_no_invented_byckr_platforms
  tool_lock_test_old_name_is_gone
  tool_lock_test_byckr_pins_the_gated_commit
  tool_lock_test_ty_is_the_kwyckr_build
  tool_lock_test_no_invented_ty_platforms
  tool_lock_test_no_release_url_or_local_path
  tool_lock_test_resolves_the_builds_folders "$work"
  tool_lock_test_asks_for_the_right_folder
  tool_lock_test_install_needs_the_builds_folders "$work"
  tool_lock_test_install_checks_the_checksums "$work"
  tool_lock_test_names_the_fix_for_a_released_binary "$work"
  tool_lock_test_installs_from_a_temp_folder "$work" byckr MESAIL_BYCKR_BUILDS "$(tool_lock_test_byckr_commit)" "$byckr_builds"
  tool_lock_test_installs_from_a_temp_folder "$work" ty MESAIL_KWYCKR_BUILDS "$(tool_lock_test_kwyckr_commit)" "$kwyckr_builds"
  rm -rf "$work"
  echo "tool-lock: all checks passed"
}

tool_lock_test_main
