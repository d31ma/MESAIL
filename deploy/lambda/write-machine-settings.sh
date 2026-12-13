#!/bin/sh
set -eu

main() {
  mkdir -p "$HOME/.yckr"
  printf '{ "format": 1, "cache": { "dir": "%s" } }\n' "$1" > "$HOME/.yckr/config.json"
}

main "$@"
