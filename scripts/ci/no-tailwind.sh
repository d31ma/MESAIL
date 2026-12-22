#!/usr/bin/env bash
set -euo pipefail

style_marks() { echo 'tachyon-generated-tailwind|@apply|@tailwind|"tailwindcss'; }
utility_names() {
  echo '^(flex|grid|block|hidden|contents|inline-flex|truncate|sr-only|relative|whitespace-nowrap|flex-col|flex-1|flex-none|items-.*|gap-[0-9].*|min-w-.*|min-h-.*|max-w-.*|grid-cols-.*|col-span-.*|w-full|h-full|p-[0-9]+|pl-[0-9]+|ml-auto) |^[^ ]*[]:()@/[]'
}

marked_styles() {
  grep -rnE "$(style_marks)" "$1" --include='*.css' --exclude-dir=vendor || true
}

template_classes() {
  find "$1" -name '*.html' -exec perl -0ne 'print "$ARGV $_\n" for map { split } /(?<![:\w-])class="([^"]*)"/g' {} +
}

utility_classes() {
  template_classes "$1" | awk '{print $2 " " $1}' | grep -E "$(utility_names)" || true
}

main() {
  local client="$1" found
  [ -d "$client" ] || { echo "no-tailwind: no folder $client" >&2; exit 2; }
  found="$(marked_styles "$client"; utility_classes "$client")"
  [ -z "$found" ] || { echo "no-tailwind: Tailwind is back in $client:"; echo "$found"; exit 1; }
  echo "no-tailwind: $client is clean"
}

main "$@"
