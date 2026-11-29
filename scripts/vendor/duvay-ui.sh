#!/usr/bin/env bash
set -euo pipefail

fail() {
  echo "duvay-ui: $1" >&2
  exit 1
}

usage() {
  echo "usage: scripts/vendor/duvay-ui.sh source | check | sdk <command> [arguments]" >&2
  echo "  Mesail's own components are in ui/ (see ui/README.md)." >&2
  echo "  source  put the pinned DuVay source into ui/vendor/duvay (not kept in git)" >&2
  echo "  check   source, then install ui's test tools and run 'duvay-sdk check'" >&2
  echo "  sdk     source, then run a duvay-sdk command in ui/ (copy, new, note, pin, update)" >&2
  echo "  MESAIL_DUVAY_COMMIT=<40-character sha> uses that DuVay commit instead of the one in ui/duvay.project.json" >&2
  exit 2
}

repository_root() {
  cd "$(dirname "$0")/../.." && pwd
}

ui_root() {
  echo "$(repository_root)/ui"
}

source_folder() {
  echo "$(ui_root)/vendor/duvay"
}

project_file() {
  echo "$(ui_root)/duvay.project.json"
}

project_commit() {
  [ -f "$(project_file)" ] || return 0
  jq -r '.duvay.commit // empty' "$(project_file)"
}

wanted_commit() {
  local commit="${MESAIL_DUVAY_COMMIT:-$(project_commit)}"
  [ -n "$commit" ] || fail "no DuVay commit: set MESAIL_DUVAY_COMMIT or create ui/duvay.project.json"
  echo "$commit"
}

source_matches() {
  local folder="$1" commit="$2"
  [ -d "$folder/.git" ] || return 1
  [ "$(git -C "$folder" rev-parse HEAD 2>/dev/null)" = "$commit" ] || return 1
  [ -z "$(git -C "$folder" status --porcelain --untracked-files=all)" ]
}

cached_source() {
  local commit="$1"
  MESAIL_DUVAY_COMMIT="$commit" "$(repository_root)/scripts/vendor/duvay.sh" --source | tail -1
}

replace_source() {
  local folder="$1" cache="$2"
  case "$folder" in
    */ui/vendor/duvay) rm -rf "$folder" ;;
    *) fail "refusing to replace unexpected source folder $folder" ;;
  esac
  mkdir -p "$(dirname "$folder")"
  cp -R "$cache" "$folder"
}

ensure_source() {
  local commit folder cache
  commit="$(wanted_commit)"
  folder="$(source_folder)"
  source_matches "$folder" "$commit" && return 0
  cache="$(cached_source "$commit")"
  replace_source "$folder" "$cache"
  source_matches "$folder" "$commit" || fail "$folder is not DuVay $commit"
  echo "duvay-ui: ui/vendor/duvay is DuVay $commit"
}

install_tools() {
  (cd "$(ui_root)" && bun install --frozen-lockfile)
}

run_sdk() {
  (cd "$(ui_root)" && bun vendor/duvay/sdk/duvay-sdk.js "$@")
}

check() {
  ensure_source
  install_tools
  run_sdk check
}

main() {
  [ "$#" -ge 1 ] || usage
  case "$1" in
    source) ensure_source ;;
    check) check ;;
    sdk) shift; [ "$#" -ge 1 ] || usage; ensure_source; run_sdk "$@" ;;
    *) usage ;;
  esac
}

main "$@"
