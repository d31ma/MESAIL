#!/usr/bin/env bash

tool_lock_file() {
  echo "$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)/tools.lock"
}

tool_lock_system() {
  local system
  system="$(uname -s | tr '[:upper:]' '[:lower:]')"
  [ "$system" = darwin ] && { echo macos; return; }
  echo "$system"
}

tool_lock_machine() {
  case "$(uname -m)" in
    x86_64 | amd64) echo x64 ;;
    aarch64 | arm64) echo arm64 ;;
    *) uname -m ;;
  esac
}

tool_lock_platform() {
  echo "$(tool_lock_system)-$(tool_lock_machine)"
}

tool_lock_entry() {
  local tool="$1" platform="$2" entry
  entry="$(awk -v tool="$tool" -v platform="$platform" '$1 == tool && $3 == platform' "$(tool_lock_file)")"
  [ -n "$entry" ] || { echo "tools.lock has no $tool for $platform" >&2; return 1; }
  echo "$entry"
}

tool_lock_field() {
  local tool="$1" platform="$2" column="$3" entry
  entry="$(tool_lock_entry "$tool" "$platform")" || return 1
  echo "$entry" | awk -v column="$column" '{ print $column }'
}

tool_lock_builds_variable() {
  sed -n 's/.*\${\(MESAIL_[A-Z0-9]*_BUILDS\)}.*/\1/p' <<< "$1"
}

tool_lock_builds_help() {
  case "$1" in
    MESAIL_BYCKR_BUILDS) echo "set MESAIL_BYCKR_BUILDS to the folder that holds the gated BYCKR builds, for example <folder>/fylo-builds" ;;
    MESAIL_KWYCKR_BUILDS) echo "set MESAIL_KWYCKR_BUILDS to the folder that holds the KWYCKR builds, for example <folder>/kwyckr-builds" ;;
    MESAIL_KYCKR_BUILDS) echo "set MESAIL_KYCKR_BUILDS to the folder that holds the KYCKR builds, for example <folder>/kyckr-builds" ;;
    *) echo "set $1 to the folder that holds the builds" ;;
  esac
}

tool_lock_builds_folder() {
  local name="$1" folder="${!1:-}"
  [ -n "$folder" ] || { tool_lock_builds_help "$name" >&2; return 1; }
  [[ "$folder" == /* ]] || { echo "$name must be an absolute path, found $folder" >&2; return 1; }
  echo "${folder%/}"
}

tool_lock_is_engine() {
  [[ "$1" =~ ^(kwyckr|kyckr|byckr)$ ]]
}

tool_lock_release_folder() {
  local repository
  repository="$(echo "$1" | tr '[:lower:]' '[:upper:]')"
  echo "https://github.com/d31ma/$repository/releases/download/"
}

tool_lock_address_allowed() {
  local tool="$1" platform="$2" url="$3" folder rest
  [[ "$url" == file://* ]] && return 0
  folder="$(tool_lock_release_folder "$tool")"
  rest="${url#"$folder"}"
  [ "$rest" != "$url" ] && [[ "$rest" =~ ^[^/?#]+/$tool-$platform$ ]]
}

tool_lock_require_checksum() {
  [[ "$2" =~ ^[0-9a-f]{64}$ ]] || { echo "tools.lock has no sha256 for $1" >&2; return 1; }
}

tool_lock_require_address() {
  tool_lock_address_allowed "$1" "$2" "$3" || { echo "tools.lock address is not allowed for $1: $3" >&2; return 1; }
}

tool_lock_check_address() {
  local tool="$1" platform="$2" url="$3" checksum="$4"
  tool_lock_is_engine "$tool" || return 0
  tool_lock_require_checksum "$tool" "$checksum" && tool_lock_require_address "$tool" "$platform" "$url"
}

tool_lock_url() {
  local tool="$1" platform="$2" url name folder placeholder
  url="$(tool_lock_field "$tool" "$platform" 4)" || return 1
  name="$(tool_lock_builds_variable "$url")"
  [ -n "$name" ] || { echo "$url"; return; }
  folder="$(tool_lock_builds_folder "$name")" || return 1
  placeholder='${'"$name"'}'
  echo "${url//"$placeholder"/$folder}"
}

tool_lock_version() {
  awk -v tool="$1" '$1 == tool { print $2; exit }' "$(tool_lock_file)"
}

tool_lock_binary_version() {
  "$1" --version | awk 'NR == 1 { print $1 }'
}

tool_lock_tools() {
  awk -v platform="$1" '$3 == platform && !seen[$1]++ { print $1 }' "$(tool_lock_file)"
}

tool_lock_sha256() {
  if command -v sha256sum > /dev/null; then
    sha256sum "$1" | awk '{ print $1 }'
    return
  fi
  shasum -a 256 "$1" | awk '{ print $1 }'
}

tool_lock_verify() {
  local file="$1" expected="$2" actual
  actual="$(tool_lock_sha256 "$file")"
  [ "$actual" = "$expected" ] || { echo "checksum mismatch for $file: expected $expected, found $actual" >&2; return 1; }
}

tool_lock_pin_hint() {
  local tool="$1" override
  override="MESAIL_$(echo "$tool" | tr '[:lower:]' '[:upper:]')"
  echo "this $tool is not the pinned one: install the pin with scripts/ci/install-tools.sh <folder> $tool, or set $override to your own build (with ${override}_SHA256 for a build other than the pin)" >&2
}

tool_lock_verify_binary() {
  local tool="$1" binary="$2" expected
  expected="$(tool_lock_field "$tool" "$(tool_lock_platform)" 5)" || return 1
  tool_lock_verify "$binary" "$expected" || { tool_lock_pin_hint "$tool"; return 1; }
}
