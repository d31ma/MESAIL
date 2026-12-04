#!/bin/sh
set -eu

data_root() {
  if [ "$1" != true ]; then return 0; fi
  printf '/mnt/data/%s' "$2"
}

declares_datasource() {
  grep -q '"datasource"' "$1/server/application.json"
}

datasource_env() {
  if [ "$1" != true ]; then return 0; fi
  if declares_datasource "$app_root"; then return 0; fi
  printf 'YON_DATASOURCE_DRIVER=byckr\nYON_DATASOURCE_URL=/mnt/data/%s\n' "$2"
}

main() {
  app_root="$1" service="$2" byckr="$3"
  printf '{ "server": { "host": "127.0.0.1" }, "workers": { "enabled": false } }\n' > "$app_root/server/application-lambda.json"
  datasource_env "$byckr" "$service" > "$app_root/.env"
  cat "$app_root/server/application-lambda.json" "$app_root/.env" >&2
  data_root "$byckr" "$service"
}

main "$@"
