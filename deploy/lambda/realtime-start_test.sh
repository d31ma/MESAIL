#!/bin/sh
# shellcheck disable=SC2016
set -eu

fail() {
  echo "FAIL $1" >&2
  exit 1
}

repository() {
  cd "$(dirname "$0")/../.." && pwd
}

write_fake() {
  printf '#!/bin/sh\n%s\n' "$2" > "$1"
  chmod 755 "$1"
}

make_fakes() {
  mkdir -p "$folder/lib" "$folder/bin"
  write_fake "$folder/lib/byckr-start-snapshot.sh" 'exit 0'
  write_fake "$folder/lib/forwards.sh" 'exit 0'
  write_fake "$folder/lib/write-machine-settings.sh" 'exit 0'
  write_fake "$folder/lib/start-pair.sh" "echo \"\$*\" > \"$folder/pair-arguments\"; exec sleep 30"
  write_fake "$folder/bin/mesail-realtime-gateway" 'exec sleep 1'
  cp "$(repository)/deploy/lambda/rewrite-config.sh" "$folder/lib/rewrite-config.sh"
  cp "$(repository)/deploy/container/write-container-profile.sh" "$folder/lib/write-container-profile.sh"
  chmod 755 "$folder/lib/rewrite-config.sh" "$folder/lib/write-container-profile.sh"
}

make_stored() {
  mkdir -p "$folder/stored/app/server" "$folder/stored/cache"
  cp "$(repository)/apps/realtime/server/application.json" "$folder/stored/source.json"
  cp "$folder/stored/source.json" "$folder/stored/app/server/application.json"
  "$folder/lib/rewrite-config.sh" "$folder/stored/app/server/application.json" \
    http://keycloak.localhost:18180/idp http://router.localhost:18080
  echo cached > "$folder/stored/cache/entry"
  cp -R "$folder/stored" "$folder/before"
}

start_realtime() {
  rm -rf "$folder/run"
  sed "s#/usr/local/lib/mesail#$folder/lib#g" "$(repository)/deploy/lambda/realtime-start.sh" > "$folder/start.sh"
  env -u MESAIL_KEYCLOAK_URL -u MESAIL_SERVICE_BASE -u REALTIME_CALLS_KEY -u REALTIME_CALLS_PREVIOUS "$@" PATH="$folder/bin:$PATH" \
    MESAIL_REALTIME_GATEWAY_SECRET=test-value MESAIL_REALTIME_LISTEN=127.0.0.1:1 \
    MESAIL_STORED_APP="$folder/stored/app" MESAIL_STORED_CACHE="$folder/stored/cache" \
    MESAIL_SOURCE_SETTINGS="$folder/stored/source.json" \
    MESAIL_APP_ROOT="$folder/run/app" MESAIL_CACHE_DIR="$folder/run/cache" MESAIL_DATA_ROOT="$folder/run/data" \
    sh "$folder/start.sh" > "$folder/output" 2>&1 || true
}

settings() {
  jq -c "$1" "$folder/run/app/server/$2"
}

stored_is_untouched() {
  diff -r "$folder/before" "$folder/stored" > /dev/null || fail "$1: the stored files changed"
}

check_built_start() {
  start_realtime
  grep -q "starting realtime" "$folder/output" || fail "built start: $(cat "$folder/output")"
  stored_is_untouched "built start"
  cmp -s "$folder/stored/app/server/application.json" "$folder/run/app/server/application.json" || fail "built start: addresses changed"
  [ "$(cat "$folder/run/cache/entry")" = cached ] || fail "built start: no cache copy"
  [ "$(settings . application.runtime.json)" = "{\"datasource\":{\"url\":\"$folder/run/data\"},\"realtime\":{\"gateway\":{\"url\":\"http://127.0.0.1:8117\"}}}" ] || fail "built start: runtime profile"
  [ "$(cat "$folder/pair-arguments")" = "$folder/run/app --host 0.0.0.0 --port 8106 --allow-non-loopback --profile container,runtime,secrets" ] || fail "built start: server arguments"
  echo "ok   without addresses the built settings start from a copy"
}

check_cluster_start() {
  start_realtime MESAIL_KEYCLOAK_URL=http://mesail-keycloak.develop.svc.cluster.local:8080/idp \
    MESAIL_SERVICE_BASE=http://mesail-router.develop.svc.cluster.local:8080
  stored_is_untouched "cluster start"
  [ "$(settings .oidc.issuer application.json)" = '"http://mesail-router.develop.svc.cluster.local:8080/api/v1/identity"' ] || fail "cluster start: issuer is $(settings .oidc.issuer application.json)"
  [ "$(settings .realtime.notifyurl application.json)" = '"http://mesail-router.develop.svc.cluster.local:8080"' ] || fail "cluster start: notify address"
  [ "$(settings .outgoing.hosts application.json)" = '["127.0.0.1","mesail-keycloak.develop.svc.cluster.local","mesail-router.develop.svc.cluster.local"]' ] || fail "cluster start: allowed hosts are $(settings .outgoing.hosts application.json)"
  [ "$(settings '.outgoing.private | map(.host)' application.runtime.json)" = '["mesail-keycloak.develop.svc.cluster.local","mesail-router.develop.svc.cluster.local"]' ] || fail "cluster start: private hosts"
  [ "$(settings .datasource.url application.runtime.json)" = "\"$folder/run/data\"" ] || fail "cluster start: data root lost"
  [ "$(settings 'has("server")' application.runtime.json)" = false ] || fail "cluster start: server settings replaced"
  echo "ok   addresses come from the environment and cluster hosts are private"
}

check_one_address() {
  start_realtime MESAIL_SERVICE_BASE=http://mesail-router.develop.svc.cluster.local:8080
  grep -q "MESAIL_KEYCLOAK_URL is not set" "$folder/output" || fail "one address: $(cat "$folder/output")"
  [ ! -d "$folder/run/data" ] || fail "one address: it started"
  echo "ok   one address without the other stops the start"
}

realtime_stage() {
  sed -n '/ AS realtime$/,/^FROM .* AS container$/p' "$(repository)/Dockerfile"
}

pair_profiles() {
  sed 's/.* --profile //' "$folder/pair-arguments"
}

check_call_key_start() {
  start_realtime REALTIME_CALLS_KEY=test-call-value
  [ "$(pair_profiles)" = container,runtime,secrets,calls ] || fail "call key: profiles are $(pair_profiles)"
  if grep -r -q -F test-call-value "$folder/output" "$folder/pair-arguments" "$folder/run"; then fail "call key: the value was written or printed"; fi
  start_realtime REALTIME_CALLS_KEY=
  [ "$(pair_profiles)" = container,runtime,secrets ] || fail "empty call key: profiles are $(pair_profiles)"
  [ "$(jq -c . "$(repository)/apps/realtime/server/application.calls.json")" = '{"realtime":{"calls":{"key":"${REALTIME_CALLS_KEY}"}}}' ] || fail "call key: the calls profile"
  echo "ok   a set call key adds the calls profile, an empty one does not"
}

check_rotation_start() {
  start_realtime REALTIME_CALLS_KEY=test-call-value REALTIME_CALLS_PREVIOUS=test-old-value
  [ "$(pair_profiles)" = container,runtime,secrets,calls,rotation ] || fail "rotation: profiles are $(pair_profiles)"
  if grep -r -q -F test-old-value "$folder/output" "$folder/pair-arguments" "$folder/run"; then fail "rotation: the value was written or printed"; fi
  start_realtime REALTIME_CALLS_PREVIOUS=test-old-value
  [ "$(pair_profiles)" = container,runtime,secrets ] || fail "previous key alone: profiles are $(pair_profiles)"
  [ "$(jq -c . "$(repository)/apps/realtime/server/application.rotation.json")" = '{"realtime":{"calls":{"previous":"${REALTIME_CALLS_PREVIOUS}"}}}' ] || fail "rotation: the profile"
  echo "ok   the key that signed before is read during a rotation"
}

check_image() {
  for part in MESAIL_APP_ROOT=/tmp/mesail-app MESAIL_STORED_APP=/opt/mesail/app MESAIL_STORED_CACHE=/opt/mesail/cache \
    MESAIL_SOURCE_SETTINGS=/opt/mesail/application.source.json /usr/local/lib/mesail/write-container-profile.sh; do
    realtime_stage | grep -qF "$part" || fail "image: the realtime stage has no $part"
  done
  echo "ok   the image keeps a stored copy and starts from /tmp"
}

main() {
  folder="$(mktemp -d)"
  trap 'rm -rf "$folder"' EXIT
  make_fakes
  make_stored
  check_built_start
  check_cluster_start
  check_one_address
  check_call_key_start
  check_rotation_start
  check_image
}

main "$@"
