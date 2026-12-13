#!/usr/bin/env bash
set -euo pipefail

readonly RUN_USER_ID="${MESAIL_USER_ID:-10001}"

folder() {
  dirname "$0"
}

foreign_entries() {
  local container
  container="$(docker create "$1")"
  docker export "$container" | python3 -I "$(folder)/image-tmp-owners.py" "$RUN_USER_ID"
  docker rm -f "$container" > /dev/null
}

main() {
  local image="$1" found
  found="$(foreign_entries "$image")"
  if [ -n "$found" ]; then
    echo "image $image leaves entries in /tmp that user $RUN_USER_ID does not own:" >&2
    echo "$found" >&2
    return 1
  fi
  echo "image $image: /tmp holds nothing the run user cannot write"
}

main "$@"
