#!/bin/sh
set -eu

data_root() {
  if [ "$1" != true ]; then return 0; fi
  printf '/mnt/data/%s' "$2"
}

datasource_property() {
  if [ "$1" != true ]; then return 0; fi
  printf ', "datasource": { "url": "/mnt/data/%s" }' "$2"
}

write_lambda_profile() {
  printf '{ "server": { "host": "127.0.0.1" }, "workers": { "enabled": false }%s }\n' "$(datasource_property "$3" "$2")" > "$1/server/application.lambda.json"
}

write_deploy_profile() {
  if [ -z "$2" ]; then echo '{}' > "$1/server/application.deploy.json"; return 0; fi
  printf '%s\n' "$2" > "$1/server/application.deploy.json"
}

main() {
  app_root="$1" service="$2" byckr="$3" settings="${4:-}"
  write_lambda_profile "$app_root" "$service" "$byckr"
  write_deploy_profile "$app_root" "$settings"
  data_root "$byckr" "$service"
}

main "$@"
