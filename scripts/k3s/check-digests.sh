#!/usr/bin/env bash
# shellcheck shell=bash
set -euo pipefail

DIGEST_PATTERN='^[^[:space:]:@]+(:[0-9]+)?(/[^[:space:]:@]+)*@sha256:[0-9a-f]{64}$'

manifest_files() {
  local path
  for path in "$@"; do
    if [ -d "$path" ]; then find "$path" -type f \( -name '*.yaml' -o -name '*.yml' \) | sort; continue; fi
    if [ -f "$path" ]; then echo "$path"; fi
  done
}

image_lines() {
  grep -nE '^[[:space:]-]*(image|newTag|newName):' "$1" || true
}

bad_reference() {
  local file="$1" line="$2" kind="$3" value="$4"
  if [ "$kind" = newTag ]; then echo "$file:$line: kustomize newTag names a tag: $value"; return; fi
  if [ "$kind" = newName ]; then return 0; fi
  if [[ "$value" =~ $DIGEST_PATTERN ]]; then return 0; fi
  echo "$file:$line: image is not name@sha256:<64 hex>: $value"
}

check_file() {
  local file="$1" entry line rest kind value
  while IFS= read -r entry; do
    line="${entry%%:*}"
    rest="${entry#*:}"
    rest="${rest#"${rest%%[![:space:]-]*}"}"
    kind="${rest%%:*}"
    value="${rest#*:}"
    value="$(echo "$value" | sed -E 's/^[[:space:]]+//;s/[[:space:]]+(#.*)?$//;s/^"(.*)"$/\1/;s/^'"'"'(.*)'"'"'$/\1/')"
    bad_reference "$file" "$line" "$kind" "$value"
  done < <(image_lines "$file")
}

main() {
  local files file problems=""
  files="$(manifest_files "$@")"
  if [ -z "$files" ]; then
    echo "usage: check-digests.sh <manifest file or folder>... (no manifest found)" >&2
    exit 2
  fi
  while IFS= read -r file; do
    problems+="$(check_file "$file")"$'\n'
  done <<< "$files"
  problems="$(echo "$problems" | sed '/^$/d')"
  if [ -n "$problems" ]; then
    echo "$problems" >&2
    exit 1
  fi
  echo "check-digests: every image is named by digest"
}

main "$@"
