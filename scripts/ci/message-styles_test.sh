#!/usr/bin/env bash
set -euo pipefail

folder="$(cd "$(dirname "$0")" && pwd)"
scratch="$(mktemp -d)"
trap 'rm -r "$scratch"' EXIT

check_sheet() {
  mkdir -p "$scratch/$1/components/$2"
  printf '%s\n' "$3" >"$scratch/$1/components/$2/view.css"
  "$folder/message-styles.sh" "$scratch/$1" >/dev/null 2>&1
}

check_sheet shared message/blocks '.block-code { margin: 0; }' || { echo "FAIL: refused the shared sheet"; exit 1; }
check_sheet other thread/pane '.thread-rule { height: 1px; }' || { echo "FAIL: refused another style"; exit 1; }
! check_sheet block thread/pane '.block-code { margin: 0; }' || { echo "FAIL: accepted a repeated block style"; exit 1; }
! check_sheet span conversation/view '[data-bold] { font-weight: 700; }' || { echo "FAIL: accepted a repeated span style"; exit 1; }
"$folder/message-styles.sh" || exit 1
echo "message-styles_test: passed"
