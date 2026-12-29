#!/bin/sh

release_address_folder() {
  echo "https://github.com/d31ma/$(echo "$1" | tr '[:lower:]' '[:upper:]')/releases/download/"
}

release_address_in_folder() {
  case "$2" in "$(release_address_folder "$1")"*) return 0 ;; esac
  return 1
}

release_address_names_build() {
  release_address_in_folder "$1" "$3" || return 1
  printf '%s\n' "${3#"$(release_address_folder "$1")"}" | grep -q -E "^[^/?#]+/$1-$2\$"
}

release_address_allowed() {
  case "$3" in file://*) return 0 ;; esac
  release_address_names_build "$1" "$2" "$3"
}
