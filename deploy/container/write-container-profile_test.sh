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
  echo "ok   a BYCKR app gets its data root"
  sh "$(script_path)" "$folder" identity ""
  jq -e 'has("datasource") | not' "$folder/server/application.container.json" > /dev/null || fail "no data root profile"
  echo "ok   an app without a root has no datasource"
  jq -e 'has("outgoing") | not' "$folder/server/application.container.json" > /dev/null || fail "floci profile has no outgoing"
  echo "ok   a profile without cluster hosts has no outgoing block"
  sh "$(script_path)" "$folder" identity "" http://mesail-keycloak.develop.svc.cluster.local:8080/idp http://mesail-router.develop.svc.cluster.local:8080
  jq -e '.outgoing.private == [{"host":"mesail-keycloak.develop.svc.cluster.local","networks":["10.43.0.0/16"]},{"host":"mesail-router.develop.svc.cluster.local","networks":["10.43.0.0/16"]}]' "$folder/server/application.container.json" > /dev/null || fail "cluster hosts named"
  echo "ok   cluster hosts are named with the service network only"
  sh "$(script_path)" "$folder" identity "" http://keycloak.localhost:8180/idp http://127.0.0.1:8100
  jq -e 'has("outgoing") | not' "$folder/server/application.container.json" > /dev/null || fail "local hosts not named"
  echo "ok   local hosts are not named"
  sh "$(script_path)" "$folder" identity "" http://evil.example.com/idp http://10.1.2.3:8080
  jq -e 'has("outgoing") | not' "$folder/server/application.container.json" > /dev/null || fail "other hosts not named"
  echo "ok   unnamed private and public hosts stay refused"
  sh "$(script_path)" "$folder" identity "" http://mesail-keycloak.develop.svc.cluster.local:8080/idp http://mesail-keycloak.develop.svc.cluster.local:8080
  jq -e '.outgoing.private | length == 1' "$folder/server/application.container.json" > /dev/null || fail "no duplicates"
  echo "ok   a host named twice is listed once"
}

main "$@"
