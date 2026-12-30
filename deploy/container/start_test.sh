#!/bin/sh
set -eu

fail() {
  echo "FAIL $1" >&2
  exit 1
}

repository() {
  echo "$(cd "$(dirname "$0")/../.." && pwd)"
}

write_fake() {
  printf '#!/bin/sh\nexit 0\n' > "$1"
  chmod 755 "$1"
}

make_folder() {
  mkdir -p "$folder/lib" "$folder/cache" "$folder/app/server"
  for name in write-machine-settings write-container-profile byckr-start-snapshot forwards start-pair; do
    write_fake "$folder/lib/$name.sh"
  done
  cp "$(repository)/deploy/lambda/rewrite-config.sh" "$folder/lib/rewrite-config.sh"
  chmod 755 "$folder/lib/rewrite-config.sh"
  printf '{ "directory": { "dnsresolver": "" } }\n' > "$folder/app/server/application.json"
  sed "s#/usr/local/lib/mesail#$folder/lib#g" "$(repository)/deploy/container/start.sh" > "$folder/start.sh"
}

start_container() {
  env "$@" MESAIL_KEYCLOAK_URL=http://keycloak.localhost:8180/idp MESAIL_SERVICE_BASE=http://router.localhost:8080 \
    MESAIL_STORED_APP="$folder/app" MESAIL_STORED_CACHE="$folder/cache" \
    MESAIL_APP_ROOT="$folder/run/app" MESAIL_CACHE_DIR="$folder/run/cache" \
    MESAIL_SERVICE=directory MESAIL_DATA_ROOT= MESAIL_PORT=8080 \
    sh "$folder/start.sh" > "$folder/output" 2>&1 || fail "the start script failed: $(cat "$folder/output")"
}

resolver() {
  jq -r '.directory.dnsresolver' "$folder/run/app/server/application.json"
}

main() {
  folder="$(mktemp -d)"
  trap 'rm -rf "$folder"' EXIT
  make_folder
  start_container -u MESAIL_DNS_RESOLVER
  [ "$(resolver)" = "" ] || fail "unset resolver: got '$(resolver)'"
  echo "ok   an unset resolver leaves the setting empty"
  start_container MESAIL_DNS_RESOLVER=
  [ "$(resolver)" = "" ] || fail "empty resolver: got '$(resolver)'"
  echo "ok   an empty resolver leaves the setting empty"
  start_container MESAIL_DNS_RESOLVER=http://router.localhost:8080/_dev/dns-query
  [ "$(resolver)" = "http://router.localhost:8080/_dev/dns-query" ] || fail "set resolver: got '$(resolver)'"
  echo "ok   a set resolver reaches the app settings"
}

main "$@"
