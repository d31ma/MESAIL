#!/usr/bin/env bash
set -euo pipefail

style_marks() { echo 'tachyon-generated-tailwind|@apply|@tailwind|"tailwindcss'; }
utility_names() {
  echo '^(flex|grid|block|hidden|contents|inline-flex|truncate|sr-only|relative|whitespace-nowrap|flex-col|flex-1|flex-none|items-.*|gap-[0-9].*|min-w-.*|min-h-.*|max-w-.*|grid-cols-.*|col-span-.*|w-full|h-full|p-[0-9]+|pl-[0-9]+|ml-auto) |^[^ ]*[]:()@/[]'
}

repository_root() {
  cd "$(dirname "$0")/../.." && pwd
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

client_hits() {
  marked_styles "$1"
  utility_classes "$1"
}

client_folders() {
  find "$1/apps" -mindepth 2 -maxdepth 2 -type d -name client | sort
}

skipped_folders() {
  find "$1" \( -name node_modules -o -name .tachyon -o -name dist -o -name .git \) -prune -o "${@:2}" -print
}

banned_files() {
  skipped_folders "$1" \( -name 'tailwind.config.*' -o -name 'postcss.config.*' -o -name duvay-layout-temporary.css \) -type f
}

package_lines() {
  local file
  skipped_folders "$1" -name package.json -type f | while IFS= read -r file; do
    grep -HnE '"(@tailwindcss/|tailwindcss)' "$file" || true
  done
}

repository_hits() {
  local client
  banned_files "$1"
  package_lines "$1"
  client_folders "$1" | while IFS= read -r client; do
    client_hits "$client"
  done
}

found_in() {
  if [ -d "$1/apps" ]; then repository_hits "$1"; return; fi
  client_hits "$1"
}

main() {
  local folder="${1:-$(repository_root)}" found
  [ -d "$folder" ] || { echo "no-tailwind: no folder $folder" >&2; exit 2; }
  found="$(found_in "$folder")"
  [ -z "$found" ] || { echo "no-tailwind: Tailwind is back in $folder:"; echo "$found"; exit 1; }
  echo "no-tailwind: $folder is clean"
}

main "$@"
