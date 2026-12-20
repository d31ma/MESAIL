#!/bin/sh
set -eu

CLUSTER_SUFFIX=".svc.cluster.local"
CLUSTER_NETWORK="10.43.0.0/16"

datasource_property() {
  if [ -z "$1" ]; then return 0; fi
  printf ', "datasource": { "url": "%s" }' "$1"
}

host_of() {
  echo "$1" | sed -E 's#^[a-z]+://([^/:]+).*#\1#'
}

cluster_hosts() {
  for url in "$@"; do
    if [ -z "$url" ]; then continue; fi
    host="$(host_of "$url")"
    case "$host" in
      *"$CLUSTER_SUFFIX") echo "$host" ;;
    esac
  done | awk '!seen[$0]++'
}

outgoing_property() {
  hosts="$(cluster_hosts "$@")"
  if [ -z "$hosts" ]; then return 0; fi
  names="$(echo "$hosts" | jq -R -s -c --arg network "$CLUSTER_NETWORK" 'split("\n") | map(select(. != "")) | map({host: ., networks: [$network]})')"
  printf ', "outgoing": { "private": %s }' "$names"
}

main() {
  app_root="$1" data_root="$3" keycloak_url="${4:-}" service_base="${5:-}"
  printf '{ "server": { "host": "0.0.0.0" }, "workers": { "enabled": false }%s%s }\n' "$(datasource_property "$data_root")" "$(outgoing_property "$keycloak_url" "$service_base")" > "$app_root/server/application.container.json"
}

main "$@"
