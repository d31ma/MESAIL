#!/usr/bin/env bash
set -euo pipefail

repository_root() {
  cd "$(dirname "$0")/../.." && pwd
}

old_name() {
  echo '(?<![A-Za-z0-9_./\$])(?:(?<!-)|(?<=real-))(?<!under `)(?:TACHYON(?! ADR)|Tachyon(?! ADR)|tachyon|DYCKR|dyckr|FYLO|Fylo|fylo|Tac|tac|Yon|yon|ty)(?![A-Za-z0-9_])(?!-[A-Z0-9])(?!-build)(?!-[a-z0-9-]+\.md)(?![./][A-Za-z0-9])'
}

kept_quotes() {
  cat "$(repository_root)/scripts/ci/old-names-quotes.txt"
}

without_kept_quotes() {
  QUOTES="$(kept_quotes)" perl -0777 -pe '
    for my $quote (split /\n/, $ENV{QUOTES}) {
      my $words = join q{\s+}, map { quotemeta } split q{ }, $quote;
      s/$words/(my $kept = $&) =~ tr{ \n}{.}c; $kept/ge;
    }' "$1"
}

old_name_lines() {
  without_kept_quotes "$1" | NAME="$(old_name)" FILE="$1" perl -ne 'print "$ENV{FILE}:$.: $_" if /$ENV{NAME}/'
}

main() {
  local file="${1:-$(repository_root)/docs/mesail/SLICES.md}" found
  [ -f "$file" ] || { echo "old-names: no file $file" >&2; exit 2; }
  found="$(old_name_lines "$file")"
  [ -z "$found" ] || { echo "old-names: an old tool name is back:"; echo "$found"; exit 1; }
  echo "old-names: $file is clean"
}

main "$@"
