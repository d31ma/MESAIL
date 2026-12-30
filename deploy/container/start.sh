#!/bin/sh
set -eu

require_setting() {
  if [ -n "$(printenv "$1" || true)" ]; then return 0; fi
  echo "mesail: $1 is not set" >&2
  exit 1
}

copy_stored() {
  rm -rf "$2"
  mkdir -p "$2"
  cp -R "$1/." "$2/"
}

write_container_profile() {
  /usr/local/lib/mesail/write-container-profile.sh "$MESAIL_APP_ROOT" "$MESAIL_SERVICE" "$MESAIL_DATA_ROOT" "$MESAIL_KEYCLOAK_URL" "$MESAIL_SERVICE_BASE"
}

base_profiles() {
  if [ -f "$MESAIL_APP_ROOT/server/application.secrets.json" ]; then echo container,deploy,secrets; return; fi
  echo container,deploy
}

previous_profile() {
  if [ -n "$1" ] && [ -f "$MESAIL_APP_ROOT/server/application.$2.json" ]; then echo ",$2"; fi
}

signing_profile() {
  previous_profile "${IDENTITY_SIGNING_PREVIOUS:-}" rotation
}

service_secret_profile() {
  previous_profile "${SERVICE_CLIENT_PREVIOUS:-}" secretrotation
}

profiles() {
  echo "$(base_profiles)$(signing_profile)$(service_secret_profile)"
}

prepare_data_root() {
  if [ -z "$MESAIL_DATA_ROOT" ]; then return 0; fi
  mkdir -p "$MESAIL_DATA_ROOT"
}

start_server() {
  require_setting MESAIL_KEYCLOAK_URL
  require_setting MESAIL_SERVICE_BASE
  copy_stored "$MESAIL_STORED_CACHE" "$MESAIL_CACHE_DIR"
  /usr/local/lib/mesail/write-machine-settings.sh "$MESAIL_CACHE_DIR"
  copy_stored "$MESAIL_STORED_APP" "$MESAIL_APP_ROOT"
  /usr/local/lib/mesail/rewrite-config.sh "$MESAIL_APP_ROOT/server/application.json" "$MESAIL_KEYCLOAK_URL" "$MESAIL_SERVICE_BASE" "${MESAIL_DNS_RESOLVER:-}"
  write_container_profile
  prepare_data_root
  /usr/local/lib/mesail/byckr-start-snapshot.sh "$MESAIL_DATA_ROOT"
  echo "mesail: starting $MESAIL_SERVICE (data root: ${MESAIL_DATA_ROOT:-none})"
  /usr/local/lib/mesail/forwards.sh
  exec /usr/local/lib/mesail/start-pair.sh "$MESAIL_APP_ROOT" --host 0.0.0.0 --allow-non-loopback --port "$MESAIL_PORT" --profile "$(profiles)"
}

main() {
  start_server
}

main "$@"
