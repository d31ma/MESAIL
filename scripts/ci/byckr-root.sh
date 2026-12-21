#!/usr/bin/env bash
set -euo pipefail

mounted_disk() {
  mountpoint -q "$1" && return 0
  echo "byckr-root: $1 is not a mount point, so this machine has no second disk for the byckr roots. byckr refuses a root on the system disk, and that check stays on." >&2
  return 1
}

main() {
  local disk="$1"
  mounted_disk "$disk"
  sudo chown "$(id -u):$(id -g)" "$disk"
  echo "MESAIL_BYCKR_ROOT=$disk"
}

main "$@"
