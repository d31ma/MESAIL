#!/usr/bin/env bash
# shellcheck shell=bash
set -uo pipefail

# shellcheck source=../../scripts/ci/redirect-server.sh
source "$(cd "$(dirname "${BASH_SOURCE[0]}")/../../scripts/ci" && pwd)/redirect-server.sh"

install_tools_test_root() {
  cd "$(dirname "${BASH_SOURCE[0]}")/../.." && pwd
}

install_tools_test_fail() {
  echo "FAIL $1: $2" >&2
  exit 1
}

install_tools_test_run() {
  local work="$1" lock="$2"
  shift 2
  sh -c 'set -eu
    eval "$(sed "/^main \"\\\$@\"\$/d" "$1")"
    work="$2" lock="$3"
    rule="${1%/deploy/lambda/*}/scripts/ci/release-address.sh"
    shift 3
    release_address_rule_file() { echo "$rule"; }
    load_release_address_rule
    tools_lock_file() { echo "$lock"; }
    int_tools_folder() { echo "$work/int-tools"; }
    tools_bin_folder() { echo "$work/bin"; }
    "$@"' sh "$(install_tools_test_root)/deploy/lambda/install-tools.sh" "$work" "$lock" "$@"
}

install_tools_test_passes() {
  local name="$1" text="$2" output
  shift 2
  output="$(install_tools_test_run "$@" 2>&1)" || install_tools_test_fail "$name" "$output"
  [[ "$output" == *"$text"* ]] || install_tools_test_fail "$name" "'$text' not in '$output'"
  echo "ok   $name"
}

install_tools_test_refuses() {
  local name="$1" text="$2" output
  shift 2
  if output="$(install_tools_test_run "$@" 2>&1)"; then install_tools_test_fail "$name" "expected a failure, got '$output'"; fi
  [[ "$output" == *"$text"* ]] || install_tools_test_fail "$name" "'$text' not in '$output'"
  echo "ok   $name"
}

install_tools_test_sha256() {
  shasum -a 256 "$1" | awk '{ print $1 }'
}

install_tools_test_commit() {
  echo 0123456789abcdef0123456789abcdef01234567
}

install_tools_test_fake_tool() {
  local file="$1" text="$2"
  printf '#!/bin/sh\necho "%s"\n' "$text" > "$file"
  chmod 755 "$file"
}

install_tools_test_work() {
  local work="$1"
  mkdir -p "$work/int-tools" "$work/bin"
  install_tools_test_fake_tool "$work/int-tools/kwyckr-linux-arm64" "26.46.02 (0123456789ab)"
  install_tools_test_fake_tool "$work/int-tools/kyckr-linux-arm64" "26.46.02 (0123456789ab)"
  install_tools_test_fake_tool "$work/int-tools/byckr-linux-arm64" "26.45.07"
}

install_tools_test_line() {
  local work="$1" tool="$2" version="$3" file="$4" checksum="$5"
  echo "$tool $version linux-arm64 file://\${BUILDS}/$(install_tools_test_commit)/linux-arm64/$file $checksum -"
}

install_tools_test_lock() {
  local work="$1" tool version
  for tool in kwyckr kyckr byckr; do
    version=26.46.02
    [ "$tool" = byckr ] && version=26.45.07
    install_tools_test_line "$work" "$tool" "$version" "$tool" "$(install_tools_test_sha256 "$work/int-tools/$tool-linux-arm64")"
  done
}

install_tools_test_accepts_the_locked_files() {
  local work="$1"
  install_tools_test_lock "$work" > "$work/tools.lock"
  install_tools_test_passes "the image takes the locked kwyckr and kyckr files" "pinned kyckr from tools.lock" "$work" "$work/tools.lock" install_engines arm64
  install_tools_test_passes "the image takes the locked byckr file" "pinned byckr from tools.lock" "$work" "$work/tools.lock" install_byckr arm64
  install_tools_test_passes "the installed tools print the locked commit and version" "kyckr 26.46.02 (0123456789ab)" "$work" "$work/tools.lock" check_engine_versions arm64
  install_tools_test_passes "the installed byckr prints the locked version" "byckr 26.45.07" "$work" "$work/tools.lock" check_byckr_version arm64
}

install_tools_test_refuses_a_changed_lock() {
  local work="$1" zero=0000000000000000000000000000000000000000000000000000000000000000
  install_tools_test_lock "$work" | sed "s/^\(kwyckr .*\) [0-9a-f]\{64\} -\$/\1 $zero -/" > "$work/checksum.lock"
  install_tools_test_refuses "a file that does not match the locked checksum is refused" "FAILED" "$work" "$work/checksum.lock" install_engines arm64
  install_tools_test_lock "$work" | sed 's|/0123456789abcdef|/fedcba9876543210|' > "$work/commit.lock"
  install_tools_test_refuses "a tool of another commit is refused" "must print 26.46.02 (fedcba987654)" "$work" "$work/commit.lock" check_engine_versions arm64
  install_tools_test_refuses "a platform the lock does not name is refused" "tools.lock has no kwyckr for linux-x64" "$work" "$work/tools.lock" install_engines amd64
}

install_tools_test_refuses_a_plain_tool_name() {
  local work="$1" name="$1/plain-name" checksum
  mkdir -p "$name/int-tools"
  cp "$work/int-tools/kwyckr-linux-arm64" "$name/int-tools/kwyckr"
  checksum="$(install_tools_test_sha256 "$name/int-tools/kwyckr")"
  install_tools_test_lock "$work" > "$name/tools.lock"
  install_tools_test_refuses "a file named only kwyckr is not taken" "no file kwyckr-linux-arm64" "$name" "$name/tools.lock" install_build kwyckr arm64 ""
  install_tools_test_refuses "an integration build takes the same file name" "no file kwyckr-linux-arm64" "$name" "$name/tools.lock" install_build kwyckr arm64 "$checksum"
}

install_tools_test_integration_build() {
  local work="$1" checksum
  install_tools_test_lock "$work" > "$work/tools.lock"
  checksum="$(install_tools_test_sha256 "$work/int-tools/kwyckr-linux-arm64")"
  install_tools_test_passes "a given checksum is an integration build" "local kwyckr for an integration run (not the pin)" "$work" "$work/tools.lock" install_build kwyckr arm64 "$checksum"
  install_tools_test_refuses "a wrong given checksum is refused" "FAILED" "$work" "$work/tools.lock" install_build kwyckr arm64 0000000000000000000000000000000000000000000000000000000000000000
}

install_tools_test_refuses_test_checksums() {
  local work="$1" tool name
  for tool in KWYCKR KYCKR BYCKR; do
    name="INT_${tool}_SHA256"
    export "$name=0000000000000000000000000000000000000000000000000000000000000000"
    install_tools_test_refuses "a release image build refuses $name" "$name is set in a release image build" "$work" "$work/tools.lock" main
    export INT_BUILD=1
    install_tools_test_passes "an integration build may set $name" "" "$work" "$work/tools.lock" refuse_test_checksums
    unset "$name" INT_BUILD
  done
  install_tools_test_passes "a release image build with no test checksum goes on" "" "$work" "$work/tools.lock" refuse_test_checksums
}

install_tools_test_release_line() {
  local work="$1" tool="$2" version="$3" repository
  repository="$(echo "$tool" | tr '[:lower:]' '[:upper:]')"
  echo "$tool $version linux-arm64 https://github.com/d31ma/$repository/releases/download/v$version/$tool-linux-arm64 $(install_tools_test_sha256 "$work/int-tools/$tool-linux-arm64") -"
}

install_tools_test_release_lock() {
  local work="$1"
  install_tools_test_release_line "$work" kwyckr 26.46.02
  install_tools_test_release_line "$work" kyckr 26.46.02
  install_tools_test_release_line "$work" byckr 26.45.07
}

install_tools_test_accepts_release_lines() {
  local work="$1"
  install_tools_test_release_lock "$work" > "$work/release.lock"
  install_tools_test_passes "the image takes the released kwyckr and kyckr files" "pinned kyckr from tools.lock" "$work" "$work/release.lock" install_engines arm64
  install_tools_test_passes "the image takes the released byckr file" "pinned byckr from tools.lock" "$work" "$work/release.lock" install_byckr arm64
  install_tools_test_passes "a released tool is checked by its version" "kyckr 26.46.02 (0123456789ab)" "$work" "$work/release.lock" check_engine_versions arm64
  sed 's/ 26\.46\.02 / 26.46.03 /' "$work/release.lock" > "$work/version.lock"
  install_tools_test_refuses "a released tool of another version is refused" "must print 26.46.03" "$work" "$work/version.lock" check_engine_versions arm64
}

install_tools_test_refuses_a_release_change() {
  local work="$1" name="$2" change="$3" text="$4"
  install_tools_test_release_lock "$work" | sed "$change" > "$work/changed.lock"
  install_tools_test_refuses "$name is refused" "$text" "$work" "$work/changed.lock" install_engines arm64
}

install_tools_test_refuses_release_lines() {
  local work="$1" address="tools.lock address is not allowed for kwyckr"
  install_tools_test_refuses_a_release_change "$work" "a bad checksum" 's/ [0-9a-f]\{64\} -$/ 0000000000000000000000000000000000000000000000000000000000000000 -/' "FAILED"
  install_tools_test_refuses_a_release_change "$work" "a missing checksum" 's/ [0-9a-f]\{64\} -$/  -/' "tools.lock has no sha256 for kwyckr"
  install_tools_test_refuses_a_release_change "$work" "another host" 's|//github\.com/|//example.com/|' "$address"
  install_tools_test_refuses_a_release_change "$work" "plain http" 's|https:|http:|' "$address"
  install_tools_test_refuses_a_release_change "$work" "another owner" 's|/d31ma/|/someone/|' "$address"
  install_tools_test_refuses_a_release_change "$work" "a file of another tool" 's|/kwyckr-linux-arm64 |/kyckr-linux-arm64 |' "$address"
}

install_tools_test_reads_the_repository_lock() {
  local work="$1" tool lock
  lock="$(install_tools_test_root)/scripts/ci/tools.lock"
  for tool in kwyckr kyckr byckr; do
    install_tools_test_refuses "another $tool file does not pass the repository lock" "FAILED" "$work" "$lock" install_build "$tool" arm64 ""
  done
}

install_tools_test_saved_build() {
  local work="$1" tool="$2" builds="$3" lock url
  lock="$(install_tools_test_root)/scripts/ci/tools.lock"
  if [ -z "$builds" ]; then echo "skip the saved $tool build: its builds folder is not set"; return 0; fi
  url="$(awk -v tool="$tool" '$1 == tool && $3 == "linux-arm64" { print $4 }' "$lock")"
  if [[ "$url" != file://* ]]; then echo "skip the saved $tool build: tools.lock names a release"; return 0; fi
  cp "$builds/${url#*\}/}" "$work/int-tools/$tool-linux-arm64" || install_tools_test_fail "the saved $tool build" "not found below $builds"
  install_tools_test_passes "the saved linux-arm64 $tool build matches the lock" "$tool-linux-arm64: OK" "$work" "$lock" install_build "$tool" arm64 ""
}

install_tools_test_image_holds_the_lock() {
  local root
  root="$(install_tools_test_root)"
  grep -q -x 'COPY scripts/ci/tools.lock /usr/local/lib/mesail/tools.lock' "$root/Dockerfile" || install_tools_test_fail "the image copies the lock" "no COPY line"
  echo "ok   the image copies the lock"
  grep -q -x '!scripts/ci/tools.lock' "$root/.dockerignore" || install_tools_test_fail "the build context holds the lock" "not in .dockerignore"
  echo "ok   the build context holds the lock"
  grep -q -x 'COPY scripts/ci/release-address.sh /usr/local/lib/mesail/release-address.sh' "$root/Dockerfile" || install_tools_test_fail "the image copies the release address rule" "no COPY line"
  grep -q -x '!scripts/ci/release-address.sh' "$root/.dockerignore" || install_tools_test_fail "the build context holds the release address rule" "not in .dockerignore"
  echo "ok   the image holds the release address rule"
  if grep -qE '^ARG (INT_)?(KWYCKR|KYCKR|BYCKR)_[A-Z0-9_]*=.+' "$root/Dockerfile"; then install_tools_test_fail "the Dockerfile holds no second pin" "an ARG has a value"; fi
  echo "ok   the Dockerfile holds no second pin"
}

install_tools_test_byckr_version_is_exact() {
  local work="$1" printed
  install_tools_test_lock "$work" > "$work/tools.lock"
  mkdir -p "$work/bin"
  for printed in 26.45.070 126.45.07 26.45.07-develop.8acdfe5; do
    install_tools_test_fake_tool "$work/bin/byckr" "$printed"
    install_tools_test_refuses "a byckr that prints $printed is refused" "byckr must print 26.45.07 as tools.lock says, found $printed" "$work" "$work/tools.lock" check_byckr_version arm64
  done
}

install_tools_test_main_loads_the_rule() {
  local work="$1"
  install_tools_test_passes "the image build loads the release address rule" "https://github.com/d31ma/KYCKR/releases/download/" "$work" "$work/tools.lock" \
    eval 'unset -f release_address_folder; dpkg() { echo arm64; }; install_go() { :; }; install_engines() { :; }; install_byckr() { :; }; check_versions() { release_address_folder kyckr; }; main'
}

install_tools_test_redirect_cases() {
  local work="$1" base="$2" checksum download
  printf 'a released kyckr\n' > "$work/redirect/expected"
  checksum="$(install_tools_test_sha256 "$work/redirect/expected")"
  download="sha256sum() { cat > /dev/null; }; download_checked"
  NO_PROXY=127.0.0.1 install_tools_test_passes "the test server answers" "=== download" "$work" "$work/tools.lock" \
    eval "$download '$base/released' '$checksum' '$work/redirect/direct'"
  NO_PROXY=127.0.0.1 install_tools_test_refuses "the image build refuses a redirect to plain http" "curl: (1)" "$work" "$work/tools.lock" \
    eval "$download '$base/redirect' '$checksum' '$work/redirect/redirected'"
}

install_tools_test_refuses_a_plain_http_redirect() {
  local work="$1"
  mkdir -p "$work/redirect"
  redirect_server_run "$work/redirect" install_tools_test_redirect_cases "$work" || exit 1
}

install_tools_test_main() {
  local work
  work="$(mktemp -d "${TMPDIR:-/tmp}/install-tools-test.XXXXXX")"
  INSTALL_TOOLS_TEST_WORK="$work"
  trap 'rm -rf "$INSTALL_TOOLS_TEST_WORK"' EXIT
  install_tools_test_work "$work"
  install_tools_test_reads_the_repository_lock "$work"
  install_tools_test_accepts_the_locked_files "$work"
  install_tools_test_refuses_a_changed_lock "$work"
  install_tools_test_accepts_release_lines "$work"
  install_tools_test_refuses_release_lines "$work"
  install_tools_test_refuses_a_plain_tool_name "$work"
  install_tools_test_integration_build "$work"
  install_tools_test_refuses_test_checksums "$work"
  install_tools_test_byckr_version_is_exact "$work"
  install_tools_test_saved_build "$work" kwyckr "${MESAIL_KWYCKR_BUILDS:-}"
  install_tools_test_saved_build "$work" kyckr "${MESAIL_KYCKR_BUILDS:-}"
  install_tools_test_image_holds_the_lock
  install_tools_test_main_loads_the_rule "$work"
  install_tools_test_refuses_a_plain_http_redirect "$work"
  echo "install-tools: all checks passed"
}

install_tools_test_main
