#!/usr/bin/env bash
set -euo pipefail

folder="$(cd "$(dirname "$0")" && pwd)"
scratch="$(mktemp -d)"
trap 'rm -r "$scratch"' EXIT

vendor=':root,[w-theme=light]{--w-info:#000001;--w-same:#000002;--w-alias:var(--w-text);color-scheme:light}[w-theme=dark]{--w-info:#000003;--w-same:#000002;--w-alias:var(--w-text);color-scheme:dark}'
light=':root {
  --w-surface: #ffffff;
  --ms-space: 1rem;
}'
full='html { color-scheme: dark; --w-surface: #000000; --w-info: #000003; }'

check_sheet() {
  printf '%s\n' "$light" "$1" >"$scratch/app.css"
  printf '%s\n' "$vendor" >"$scratch/duvay.css"
  "$folder/dark-tokens.sh" "$scratch/app.css" "$scratch/duvay.css" >/dev/null 2>&1
}

refuse() {
  ! check_sheet "$1" || { echo "FAIL: accepted $2"; exit 1; }
}

check_sheet "$full" || { echo "FAIL: refused a full dark block"; exit 1; }
refuse 'html { color-scheme: dark; --w-surface: #000000; }' "a dark block without a DuVay colour"
refuse 'html { color-scheme: dark; --w-info: #000003; }' "a dark block without an app colour"
refuse "$full html { color-scheme: dark; --w-surface: #000000; }" "a second dark block without a colour"
refuse 'html { color-scheme: light; }' "a sheet without a dark block"
"$folder/dark-tokens.sh" || exit 1
echo "dark-tokens_test: passed"
