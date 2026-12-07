#!/bin/sh
set -eu

make_data_root() {
  if [ -z "$1" ]; then return 0; fi
  mkdir -p "$1"
}

remove_data_root() {
  if [ -z "$1" ]; then return 0; fi
  rm -rf "$1"
}

drop_duplicate_handlers() {
  rm -rf "$MESAIL_CACHE_DIR/runtime/handlers-v1"
}

build_handlers() {
  YON_EGRESS_ENFORCEMENT=proxy "$(dirname "$0")/start-pair.sh" "$1" --warm --profile lambda,deploy
}

main() {
  app_root="$1"
  data_root="$(cat "$2")"
  make_data_root "$data_root"
  build_handlers "$app_root"
  drop_duplicate_handlers
  remove_data_root "$data_root"
}

main "$@"
