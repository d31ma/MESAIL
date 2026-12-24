#!/usr/bin/env bash
set -euo pipefail

folder="$(cd "$(dirname "$0")" && pwd)"
sheet="${1:-$folder/../../apps/web/client/shared/styles/app.css}"

awk -v RS='}' -v tokens='--w-secondary-container: --w-on-secondary-container:' '
  /color-scheme: dark;/ {
    blocks++
    count = split(tokens, names, " ")
    for (i = 1; i <= count; i++) {
      if (index($0, names[i])) continue
      printf "dark-tokens: dark block %d does not set %s\n", blocks, names[i]
      missing++
    }
  }
  END {
    if (!blocks) print "dark-tokens: no dark block found"
    exit (missing || !blocks)
  }
' "$sheet"
