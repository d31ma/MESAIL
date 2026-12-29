#!/usr/bin/env bash
set -euo pipefail

settings_file() {
  echo application.json
}

on_github_machine() {
  [ "${GITHUB_ACTIONS:-}" = true ] && [ "${RUNNER_ENVIRONMENT:-}" = github-hosted ] && [ -z "${ACT:-}" ]
}

require_github_machine() {
  on_github_machine && return 0
  echo "byckr-root: this is not one of GitHub's temporary machines, so byckr keeps refusing a root on the system disk. Set MESAIL_BYCKR_ROOT to the mount point of another disk." >&2
  return 1
}

require_no_settings_file() {
  [ ! -e "$(settings_file)" ] && return 0
  echo "byckr-root: $(settings_file) is already here and is not replaced" >&2
  return 1
}

allow_system_disk() {
  printf '{ "byckr": { "allowSystemDisk": true } }\n' > "$(settings_file)"
}

main() {
  local root="$1"
  require_github_machine
  require_no_settings_file
  allow_system_disk
  echo "MESAIL_BYCKR_ROOT=$root"
}

main "$@"
