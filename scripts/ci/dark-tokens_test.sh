#!/usr/bin/env bash
set -euo pipefail

folder="$(cd "$(dirname "$0")" && pwd)"
scratch="$(mktemp -d)"
trap 'rm -r "$scratch"' EXIT

check_sheet() {
  printf '%s\n' "$1" >"$scratch/app.css"
  "$folder/dark-tokens.sh" "$scratch/app.css" >/dev/null 2>&1
}

full='html { color-scheme: dark; --w-secondary-container: #000000; --w-on-secondary-container: #ffffff; }'
check_sheet "$full" || { echo "FAIL: refused a full dark block"; exit 1; }
! check_sheet "$full html { color-scheme: dark; --w-secondary-container: #000000; }" || { echo "FAIL: accepted a dark block without a token"; exit 1; }
! check_sheet 'html { color-scheme: light; }' || { echo "FAIL: accepted a sheet without a dark block"; exit 1; }
"$folder/dark-tokens.sh" || exit 1
echo "dark-tokens_test: passed"
