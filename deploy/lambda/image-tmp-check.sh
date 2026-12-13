#!/usr/bin/env bash
set -euo pipefail

readonly RUN_USER_ID="${MESAIL_USER_ID:-10001}"

foreign_entries() {
  docker run --rm --network none --user 0:0 --entrypoint /bin/sh "$1" \
    -c "find /tmp -mindepth 1 ! -user $RUN_USER_ID"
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
