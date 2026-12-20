#!/bin/sh
set -eu

datasource_property() {
  if [ -z "$1" ]; then return 0; fi
  printf ', "datasource": { "url": "%s" }' "$1"
}

main() {
  app_root="$1" data_root="$3"
  printf '{ "server": { "host": "0.0.0.0" }, "workers": { "enabled": false }%s }\n' "$(datasource_property "$data_root")" > "$app_root/server/application.container.json"
}

main "$@"
