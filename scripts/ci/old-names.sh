#!/usr/bin/env bash
set -euo pipefail

repository_root() {
  cd "$(dirname "$0")/../.." && pwd
}

# A name joined to a path, a setting name or a ticket id is an identifier and stays.
old_name() {
  echo '(?<![A-Za-z0-9_./\$])(?:(?<!-)|(?<=real-))(?<!under `)(?:TACHYON(?! ADR)|Tachyon(?! ADR)|tachyon|DYCKR|dyckr|FYLO|Fylo|fylo|Tac|tac|Yon|yon|ty)(?![A-Za-z0-9_])(?!-[A-Z0-9])(?!-build)(?!-[a-z-]+\.md)(?![./][A-Za-z0-9])'
}

old_name_lines() {
  NAME="$(old_name)" perl -ne 'print "$ARGV:$.: $_" if /$ENV{NAME}/' "$1"
}

main() {
  local file="${1:-$(repository_root)/docs/mesail/SLICES.md}" found
  [ -f "$file" ] || { echo "old-names: no file $file" >&2; exit 2; }
  found="$(old_name_lines "$file")"
  [ -z "$found" ] || { echo "old-names: an old tool name is back:"; echo "$found"; exit 1; }
  echo "old-names: $file is clean"
}

main "$@"
