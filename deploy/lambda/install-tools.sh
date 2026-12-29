#!/bin/sh
set -eu

checksum_for() {
  case "$1" in
    arm64) echo "$2" ;;
    amd64) echo "$3" ;;
    *) echo "unsupported architecture: $1" >&2; return 1 ;;
  esac
}

download_checked() {
  url="$1" expected="$2" target="$3"
  echo "=== download $url"
  curl --fail --silent --show-error --location --retry 3 "$url" --output "$target"
  echo "$expected  $target" | sha256sum --check --strict
}

install_go() {
  architecture="$1"
  expected="$(checksum_for "$architecture" "$GO_SHA256_ARM64" "$GO_SHA256_AMD64")"
  download_checked "https://go.dev/dl/go${GO_VERSION}.linux-${architecture}.tar.gz" "$expected" /tmp/go.tar.gz
  tar -C /usr/local -xzf /tmp/go.tar.gz
  rm /tmp/go.tar.gz
}

tools_lock_file() { echo /usr/local/lib/mesail/tools.lock; }
int_tools_folder() { echo /tmp/int-tools; }
tools_bin_folder() { echo /usr/local/bin; }

lock_platform() {
  case "$1" in
    arm64) echo linux-arm64 ;;
    amd64) echo linux-x64 ;;
    *) echo "unsupported architecture: $1" >&2; return 1 ;;
  esac
}

lock_field() {
  platform="$(lock_platform "$2")" || return 1
  value="$(awk -v tool="$1" -v platform="$platform" -v column="$3" '$1 == tool && $3 == platform { print $column }' "$(tools_lock_file)")"
  [ -n "$value" ] || { echo "tools.lock has no $1 for $platform" >&2; return 1; }
  echo "$value"
}

lock_file_name() {
  url="$(lock_field "$1" "$2" 4)" || return 1
  echo "${url##*/}"
}

lock_commit() {
  url="$(lock_field "$1" "$2" 4)" || return 1
  folder="${url%/*/*}"
  echo "${folder##*/}"
}

release_folder() {
  repository="$(echo "$1" | tr '[:lower:]' '[:upper:]')"
  echo "https://github.com/d31ma/$repository/releases/download/"
}

is_release_address() {
  case "$2" in "$(release_folder "$1")"*) return 0 ;; esac
  return 1
}

require_checksum() {
  echo "$2" | grep -q -E '^[0-9a-f]{64}$' || { echo "tools.lock has no sha256 for $1" >&2; return 1; }
}

is_release_file() {
  is_release_address "$1" "$2" || return 1
  echo "${2#"$(release_folder "$1")"}" | grep -q -E "^[^/?#]+/$1-$3\$"
}

require_address() {
  case "$2" in file://*) return 0 ;; esac
  is_release_file "$1" "$2" "$3" && return 0
  echo "tools.lock address is not allowed for $1: $2" >&2
  return 1
}

require_lock_line() {
  checksum="$(lock_field "$1" "$2" 5)" || return 1
  address="$(lock_field "$1" "$2" 4)" || return 1
  platform="$(lock_platform "$2")" || return 1
  require_checksum "$1" "$checksum" && require_address "$1" "$address" "$platform"
}

install_file() {
  file="$(int_tools_folder)/$1"
  [ -f "$file" ] || { echo "no file $1 in the int-tools context (MESAIL_INT_TOOLS must be a folder that holds it)" >&2; return 1; }
  echo "$2  $file" | sha256sum -c -
  install -m 755 "$file" "$(tools_bin_folder)/$3"
}

install_pinned_build() {
  require_lock_line "$1" "$2" || return 1
  pinned_file="$(lock_file_name "$1" "$2")" || return 1
  pinned_checksum="$(lock_field "$1" "$2" 5)" || return 1
  echo "=== pinned $1 from tools.lock"
  install_file "$pinned_file" "$pinned_checksum" "$1"
}

install_build() {
  if [ -z "$3" ]; then install_pinned_build "$1" "$2"; return; fi
  echo "=== local $1 for an integration run (not the pin)"
  install_file "$1" "$3" "$1"
}

install_engines() {
  install_build kwyckr "$1" "${INT_KWYCKR_SHA256:-}"
  install_build kyckr "$1" "${INT_KYCKR_SHA256:-}"
}

install_byckr() {
  install_build byckr "$1" "${INT_BYCKR_SHA256:-}"
}

require_printed() {
  [ "$3" = "$2" ] || { echo "$1 must print $2 as tools.lock says, found $4" >&2; return 1; }
  echo "$1 $4"
}

require_build_version() {
  version="$(lock_field "$1" "$2" 2)" || return 1
  commit="$(lock_commit "$1" "$2")" || return 1
  require_printed "$1" "$version ($(printf '%.12s' "$commit"))" "$3" "$3"
}

require_release_version() {
  version="$(lock_field "$1" "$2" 2)" || return 1
  require_printed "$1" "$version" "${3%% *}" "$3"
}

require_pinned_version() {
  address="$(lock_field "$1" "$2" 4)" || return 1
  if is_release_address "$1" "$address"; then require_release_version "$1" "$2" "$3"; return; fi
  require_build_version "$1" "$2" "$3"
}

check_engine_version() {
  printed="$("$(tools_bin_folder)/$1" --version)" || return 1
  if [ -n "$3" ]; then echo "$1 $printed (integration build)"; return; fi
  require_pinned_version "$1" "$2" "$printed"
}

check_engine_versions() {
  check_engine_version kwyckr "$1" "${INT_KWYCKR_SHA256:-}"
  check_engine_version kyckr "$1" "${INT_KYCKR_SHA256:-}"
}

check_byckr_version() {
  printed="$("$(tools_bin_folder)/byckr" --version)" || return 1
  if [ -n "${INT_BYCKR_SHA256:-}" ]; then echo "byckr $printed (integration build)"; return; fi
  version="$(lock_field byckr "$1" 2)" || return 1
  require_printed byckr "$version" "$printed" "$printed"
}

check_versions() {
  /usr/local/go/bin/go version | grep -F "go${GO_VERSION} "
  check_engine_versions "$1"
  check_byckr_version "$1"
  rm -rf "$(int_tools_folder)"
}

refuse_test_checksum() {
  [ -z "$2" ] || { echo "$1 is set in a release image build: the image must take tools.lock (only an integration build, INT_BUILD=1, may set it)" >&2; return 1; }
}

refuse_test_checksums() {
  if [ "${INT_BUILD:-}" = 1 ]; then return 0; fi
  refuse_test_checksum INT_KWYCKR_SHA256 "${INT_KWYCKR_SHA256:-}"
  refuse_test_checksum INT_KYCKR_SHA256 "${INT_KYCKR_SHA256:-}"
  refuse_test_checksum INT_BYCKR_SHA256 "${INT_BYCKR_SHA256:-}"
}

main() {
  refuse_test_checksums
  architecture="$(dpkg --print-architecture)"
  install_go "$architecture"
  install_engines "$architecture"
  install_byckr "$architecture"
  check_versions "$architecture"
}

main "$@"
