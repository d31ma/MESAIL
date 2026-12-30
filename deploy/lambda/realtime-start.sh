#!/bin/sh
set -eu

yon_port=8106
management_address=127.0.0.1:8117
stopping=0
yon_pid=
gateway_pid=

require_secret() {
  if [ -n "${MESAIL_REALTIME_GATEWAY_SECRET:-}" ]; then return 0; fi
  echo "mesail: MESAIL_REALTIME_GATEWAY_SECRET is not set" >&2
  exit 1
}

cluster_addresses_given() {
  [ -n "${MESAIL_KEYCLOAK_URL:-}${MESAIL_SERVICE_BASE:-}" ]
}

require_setting() {
  if [ -n "$(printenv "$1" || true)" ]; then return 0; fi
  echo "mesail: $1 is not set" >&2
  exit 1
}

require_addresses() {
  if ! cluster_addresses_given; then return 0; fi
  require_setting MESAIL_KEYCLOAK_URL
  require_setting MESAIL_SERVICE_BASE
}

copy_stored() {
  rm -rf "$2"
  mkdir -p "$2"
  cp -R "$1/." "$2/"
}

use_cluster_addresses() {
  if ! cluster_addresses_given; then return 0; fi
  cp "$MESAIL_SOURCE_SETTINGS" "$MESAIL_APP_ROOT/server/application.json"
  /usr/local/lib/mesail/rewrite-config.sh "$MESAIL_APP_ROOT/server/application.json" "$MESAIL_KEYCLOAK_URL" "$MESAIL_SERVICE_BASE"
}

name_private_hosts() (
  if ! cluster_addresses_given; then return 0; fi
  scratch="$(mktemp -d)"
  trap 'rm -rf "$scratch"' EXIT
  mkdir "$scratch/server"
  /usr/local/lib/mesail/write-container-profile.sh "$scratch" realtime "" "$MESAIL_KEYCLOAK_URL" "$MESAIL_SERVICE_BASE"
  jq -s '.[0] * (.[1] | del(.server, .workers))' "$1" "$scratch/server/application.container.json" > "$scratch/merged.json"
  cp "$scratch/merged.json" "$1"
)

runtime_profile() {
  printf '{ "datasource": { "url": "%s" }, "realtime": { "gateway": { "url": "http://%s" } } }\n' "$MESAIL_DATA_ROOT" "$management_address"
}

prepare_app() {
  mkdir -p "$MESAIL_DATA_ROOT"
  copy_stored "$MESAIL_STORED_CACHE" "$MESAIL_CACHE_DIR"
  /usr/local/lib/mesail/write-machine-settings.sh "$MESAIL_CACHE_DIR"
  copy_stored "$MESAIL_STORED_APP" "$MESAIL_APP_ROOT"
  use_cluster_addresses
  runtime_profile > "$MESAIL_APP_ROOT/server/application.runtime.json"
  name_private_hosts "$MESAIL_APP_ROOT/server/application.runtime.json"
}

yon_profiles() {
  if [ -z "${REALTIME_CALLS_KEY:-}" ]; then echo container,runtime,secrets; return; fi
  echo "container,runtime,secrets,$(call_profiles)"
}

call_profiles() {
  if [ -n "${REALTIME_CALLS_PREVIOUS:-}" ]; then echo calls,rotation; return; fi
  echo calls
}

start_yon() {
  REALTIME_GATEWAY_SECRET="$MESAIL_REALTIME_GATEWAY_SECRET" /usr/local/lib/mesail/start-pair.sh "$MESAIL_APP_ROOT" --host 0.0.0.0 --port "$yon_port" --allow-non-loopback --profile "$(yon_profiles)" &
  yon_pid=$!
}

start_gateway() {
  MESAIL_REALTIME_MANAGE_LISTEN="$management_address" MESAIL_REALTIME_BACKEND="http://127.0.0.1:$yon_port" \
    mesail-realtime-gateway &
  gateway_pid=$!
}

signal_children() {
  kill -TERM "$yon_pid" "$gateway_pid" 2> /dev/null || true
}

keep_watching() {
  [ "$stopping" = 0 ] && kill -0 "$yon_pid" 2> /dev/null && kill -0 "$gateway_pid" 2> /dev/null
}

watch_children() {
  while keep_watching; do sleep 1; done
}

finish() {
  if [ "$stopping" = 0 ]; then echo "mesail: a realtime process ended, so the container stops" >&2; fi
  signal_children
  wait || true
  if [ "$stopping" = 0 ]; then exit 1; fi
  exit 0
}

main() {
  require_secret
  require_addresses
  prepare_app
  /usr/local/lib/mesail/byckr-start-snapshot.sh "$MESAIL_DATA_ROOT"
  trap 'stopping=1; signal_children' TERM INT
  echo "mesail: starting realtime (data root: $MESAIL_DATA_ROOT, Yon on port $yon_port, gateway on $MESAIL_REALTIME_LISTEN)"
  /usr/local/lib/mesail/forwards.sh
  start_yon
  start_gateway
  watch_children
  finish
}

main "$@"
