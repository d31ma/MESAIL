#!/usr/bin/env bash
set -euo pipefail

repository_root() {
  cd "$(dirname "$0")/../.." && pwd
}

block_selector() {
  echo '\.(block|span)-[a-z]|\.image-card|\.image-link|\.quoted-block|\[data-(bold|italic|strike)\]'
}

shared_sheet() {
  echo 'components/message/blocks/view.css'
}

repeated_styles() {
  find "$1" -name view.css ! -path "*/$(shared_sheet)" -exec grep -HnE "$(block_selector)" {} + || true
}

main() {
  local folder="${1:-$(repository_root)/apps/web/client}" found
  [ -d "$folder" ] || { echo "message-styles: no folder $folder" >&2; exit 2; }
  found="$(repeated_styles "$folder")"
  [ -z "$found" ] || { echo "message-styles: a message block style is outside $(shared_sheet):"; echo "$found"; exit 1; }
  echo "message-styles: $folder is clean"
}

main "$@"
