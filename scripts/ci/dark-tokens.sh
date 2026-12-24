#!/usr/bin/env bash
set -euo pipefail

folder="$(cd "$(dirname "$0")" && pwd)"
colour='(#|rgba?\(|hsla?\()'

duvay_block() {
  awk -v RS='}' -v selector="$2" 'index($0, selector "{") { sub(/.*\{/, ""); print; exit }' "$1" |
    tr ';' '\n' | grep -E "^--[a-z0-9-]+:$colour" | sort
}

duvay_dark_colours() {
  comm -13 <(duvay_block "$1" ':root,[w-theme=light]') <(duvay_block "$1" '[w-theme=dark]') | cut -d: -f1
}

app_light_colours() {
  awk '/^:root \{/ { inside = 1; next } /^\}/ { inside = 0 } inside' "$1" |
    sed -nE "s/^[[:space:]]*(--[a-z0-9-]+):[[:space:]]*$colour.*/\1/p"
}

missing_colours() {
  awk -v RS='}' -v tokens="$2" '
    /color-scheme: dark;/ {
      blocks++
      count = split(tokens, names, " ")
      for (i = 1; i <= count; i++) {
        if (index($0, names[i] ":")) continue
        printf "dark block %d does not set %s\n", blocks, names[i]
        missing++
      }
    }
    END {
      if (!blocks) print "no dark block found"
      exit (missing || !blocks)
    }
  ' "$1"
}

check_sheet() {
  local needed
  needed="$( (app_light_colours "$1"; duvay_dark_colours "$2") | sort -u | tr "\n" " ")"
  missing_colours "$1" "$needed" | sed "s|^|dark-tokens: $1: |"
}

check_apps() {
  local status=0 app
  for app in "$folder"/../../apps/web*/client/shared; do
    check_sheet "$app/styles/app.css" "$app/vendor/duvay/duvay-mesail.css" || status=1
  done
  return "$status"
}

if [ "$#" -eq 0 ]; then check_apps; else check_sheet "$1" "$2"; fi
