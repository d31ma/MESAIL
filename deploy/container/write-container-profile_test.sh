#!/bin/sh
set -eu

fail() {
  echo "FAIL $1" >&2
  exit 1
}

script_path() {
  echo "$(cd "$(dirname "$0")" && pwd)/write-container-profile.sh"
}

main() {
  folder="$(mktemp -d)"
  trap 'rm -rf "$folder"' EXIT
  mkdir -p "$folder/server"
  sh "$(script_path)" "$folder" directory /mnt/data/directory
  jq -e '.datasource.url == "/mnt/data/directory" and .server.host == "0.0.0.0" and .workers.enabled == false' "$folder/server/application.container.json" > /dev/null || fail "data root profile"
  echo "ok   a FYLO app gets its data root"
  sh "$(script_path)" "$folder" identity ""
  jq -e 'has("datasource") | not' "$folder/server/application.container.json" > /dev/null || fail "no data root profile"
  echo "ok   an app without a root has no datasource"
}

main "$@"
