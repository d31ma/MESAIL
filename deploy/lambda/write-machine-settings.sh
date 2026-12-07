#!/bin/sh
set -eu

main() {
  mkdir -p "$HOME/.yckr"
  printf '{ "cache": { "dir": "%s" } }\n' "$1" > "$HOME/.yckr/config.json"
}

main "$@"
