#!/bin/sh
set -eu

data_root() {
  cat /opt/mesail/data-root
}

running_as_root() {
  test "$(id -u)" = 0
}

prepare_data_root() {
  if [ -z "$MESAIL_DATA_ROOT" ]; then return 0; fi
  mkdir -p "$MESAIL_DATA_ROOT"
}

hand_data_root_to_service_user() {
  if [ -z "$MESAIL_DATA_ROOT" ]; then return 0; fi
  chown "$MESAIL_USER_ID:$MESAIL_USER_ID" "$MESAIL_DATA_ROOT" "$(dirname "$MESAIL_DATA_ROOT")"
}

copy_stored() {
  rm -rf "$2"
  mkdir -p "$2"
  cp -R "$1/." "$2/"
}

write_machine_settings() {
  /usr/local/lib/mesail/write-machine-settings.sh "$MESAIL_CACHE_DIR"
}

base_profiles() {
  if [ -f "$MESAIL_APP_ROOT/server/application.secrets.json" ]; then echo lambda,deploy,secrets; return; fi
  echo lambda,deploy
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

start_server() {
  copy_stored "$MESAIL_STORED_CACHE" "$MESAIL_CACHE_DIR"
  write_machine_settings
  copy_stored "$MESAIL_STORED_APP" "$MESAIL_APP_ROOT"
  /usr/local/lib/mesail/byckr-start-snapshot.sh "$MESAIL_DATA_ROOT"
  echo "mesail: starting $MESAIL_SERVICE (data root: ${MESAIL_DATA_ROOT:-none})"
  /usr/local/lib/mesail/forwards.sh
  exec /usr/local/lib/mesail/start-pair.sh "$MESAIL_APP_ROOT" --port "$AWS_LWA_PORT" --profile "$(profiles)"
}

start_as_service_user() {
  hand_data_root_to_service_user
  exec setpriv --reuid="$MESAIL_USER_ID" --regid="$MESAIL_USER_ID" --clear-groups "$0" serve
}

main() {
  MESAIL_DATA_ROOT="$(data_root)"
  prepare_data_root
  if [ "${1:-}" = serve ]; then start_server; fi
  if running_as_root; then start_as_service_user; fi
  start_server
}

main "$@"
