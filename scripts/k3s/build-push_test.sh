#!/usr/bin/env bash
# shellcheck shell=bash
set -uo pipefail

build_push_test_fail() {
  echo "FAIL $1: $2" >&2
  exit 1
}

build_push_test_expect_equal() {
  local name="$1" expected="$2" actual="$3"
  if [ "$expected" != "$actual" ]; then build_push_test_fail "$name" "expected '$expected', got '$actual'"; fi
  echo "ok   $name"
}

build_push_test_script() {
  echo "$(cd "$(dirname "$0")" && pwd)/build-push.sh"
}

build_push_test_hex() {
  printf "$1%.0s" $(seq 1 64)
}

build_push_test_fakes() {
  local folder="$1"
  mkdir -p "$folder/bin"
  cat > "$folder/bin/docker" << 'FAKE'
#!/bin/sh
if [ -n "${FAKE_DOCKER_ARGUMENTS:-}" ]; then printf '%s\n' "$@" >> "$FAKE_DOCKER_ARGUMENTS"; fi
case "$*" in *" save "*) while [ "$#" -gt 0 ]; do if [ "$1" = --output ]; then echo image > "$2"; fi; shift; done ;; esac
case "$*" in *" image inspect "*) [ "${FAKE_INT_MARK:-0}" != unreadable ] || exit 1; echo "${FAKE_INT_MARK:-0}" ;; esac
exit 0
FAKE
  cat > "$folder/bin/skopeo" << 'FAKE'
#!/bin/sh
echo "$1" >> "${FAKE_SKOPEO_LOG:-/dev/null}"
case "$1" in
  copy) while [ "$#" -gt 0 ]; do if [ "$1" = --digestfile ]; then echo "sha256:$FAKE_PUSH_DIGEST" > "$2"; fi; shift; done ;;
  inspect) echo "sha256:$FAKE_REMOTE_DIGEST" ;;
esac
FAKE
  cat > "$folder/bin/curl" << 'FAKE'
#!/bin/sh
echo "curl $*" >> "$FAKE_CURL_LOG"
case "$FAKE_REGISTRY" in
  up) exit 0 ;;
  late) [ "$(grep -c . "$FAKE_CURL_LOG")" -gt 3 ] && exit 0 ;;
esac
exit 7
FAKE
  chmod +x "$folder/bin/docker" "$folder/bin/skopeo" "$folder/bin/curl"
}

build_push_test_run() {
  local folder="$1" pushed="$2" remote="$3"
  : > "$folder/curls"
  : > "$folder/skopeo-calls"
  FAKE_INT_MARK="${INT_MARK:-0}" FAKE_SKOPEO_LOG="$folder/skopeo-calls" \
    MESAIL_CURL="$folder/bin/curl" FAKE_CURL_LOG="$folder/curls" FAKE_REGISTRY="${REGISTRY:-up}" MESAIL_ZOT_WAIT_SECONDS=3 MESAIL_LOG_DIR="$folder/logs" MESAIL_DIGESTS_FILE="$folder/digests.yaml" MESAIL_DOCKER="$folder/bin/docker" MESAIL_SKOPEO="$folder/bin/skopeo" \
    MESAIL_ZOT_AUTH="$folder/auth.json" FAKE_PUSH_DIGEST="$pushed" FAKE_REMOTE_DIGEST="$remote" \
    bash "$(build_push_test_script)" directory > "$folder/out.log" 2>&1
  echo "$?"
}

build_push_test_lines() {
  if [ ! -f "$1/digests.yaml" ]; then echo 0; return; fi
  grep -c '@sha256:' "$1/digests.yaml"
}

build_push_test_build() {
  local folder="$1" name="$2"
  rm -f "$folder/arguments"
  MESAIL_LOG_DIR="$folder/logs" MESAIL_DOCKER="$folder/bin/docker" MESAIL_INT_TOOLS="" FAKE_DOCKER_ARGUMENTS="$folder/arguments" \
    bash "$(build_push_test_script)" --no-push "$name" > "$folder/out.log" 2>&1
  echo "$?"
}

build_push_test_settings() {
  build_push_test_build "$1" "$2" > /dev/null
  sed -n 's/^--build-arg=SETTINGS=//p' "$1/arguments" | jq -cS .
}

build_push_test_after() {
  grep -A1 -x -e "$2" "$1/arguments" | tail -1
}

build_push_test_image_settings() {
  local folder="$1"
  build_push_test_expect_equal "attachments gets the K3s blob folder, link base and messaging address" \
    '{"attachments":{"adapter":"local","folder":"/mnt/data/blobs","link":{"base":"http://127.0.0.1:28080/blobs"},"messaging":"http://mesail-router.develop.svc.cluster.local:8080"}}' \
    "$(build_push_test_settings "$folder" attachments)"
  build_push_test_expect_equal "mail-in gets the K3s blob folder and link base" \
    '{"mailin":{"blobs":{"adapter":"local","folder":"/mnt/data/blobs","link":{"base":"http://127.0.0.1:28080/blobs"}}}}' \
    "$(build_push_test_settings "$folder" mail-in)"
  build_push_test_expect_equal "mail-out gets the K3s blob folder and relay address" \
    '{"mailout":{"blobfolder":"/mnt/data/blobs","relayaddress":"127.0.0.1:12526","relayrequiretls":"false"}}' \
    "$(build_push_test_settings "$folder" mail-out)"
  build_push_test_expect_equal "an app without K3s settings keeps its app settings" \
    '{"directory":{"developmentseed":"true"}}' "$(build_push_test_settings "$folder" directory)"
}

build_push_test_link_bases() {
  local settings
  settings="$(dirname "$(build_push_test_script)")/../../deploy/k3s/settings.json"
  build_push_test_expect_equal "every file link of K3s is signed for the one address a person can open" \
    "http://127.0.0.1:28080/blobs" "$(jq -r '[.. | objects | .link? | .base? // empty] | unique | join(" ")' "$settings")"
}

build_push_test_floci_settings() {
  local common
  common="$(dirname "$(build_push_test_script)")/../floci/common.sh"
  build_push_test_expect_equal "the Floci link base is unchanged" "http://127.0.0.1:18080/blobs" \
    "$(bash -c '. "$1"; mesail_image_settings attachments' _ "$common" | jq -r .attachments.link.base)"
  build_push_test_expect_equal "the Floci attachments app asks messaging through its router" "http://router.localhost:18080" \
    "$(bash -c '. "$1"; mesail_image_settings attachments' _ "$common" | jq -r .attachments.messaging)"
}

build_push_test_relay_sink() {
  local folder="$1" root
  root="$(cd "$(dirname "$(build_push_test_script)")/../.." && pwd)"
  build_push_test_expect_equal "relay-sink is a build name" 1 "$(bash "$(build_push_test_script)" --list | grep -c -x relay-sink)"
  build_push_test_expect_equal "relay-sink builds" 0 "$(build_push_test_build "$folder" relay-sink)"
  build_push_test_expect_equal "relay-sink uses its own Dockerfile" "$root/tests/relaysink/Dockerfile" \
    "$(build_push_test_after "$folder" --file)"
  build_push_test_expect_equal "relay-sink uses the pinned Go image" \
    "--build-arg=$(grep '^ARG GOLANG_IMAGE=' "$root/Dockerfile" | sed 's/^ARG //')" \
    "$(grep '^--build-arg=GOLANG_IMAGE=' "$folder/arguments")"
  build_push_test_expect_equal "relay-sink has no target" 0 "$(grep -c '^--target' "$folder/arguments")"
}

build_push_test_registry_wait() {
  local folder="$1" digest="$2"
  rm -f "$folder/digests.yaml"
  build_push_test_expect_equal "a registry that answers late is waited for" "0:1" \
    "$(REGISTRY=late build_push_test_run "$folder" "$digest" "$digest"):$(build_push_test_lines "$folder")"
  build_push_test_expect_equal "the probe asks the registry API" 1 "$(grep -c -m1 'http://127.0.0.1:15000/v2/' "$folder/curls")"
  rm -f "$folder/digests.yaml"
  build_push_test_expect_equal "a registry that never answers is refused" "1:0" \
    "$(REGISTRY=down build_push_test_run "$folder" "$digest" "$digest"):$(build_push_test_lines "$folder")"
  build_push_test_expect_equal "the refusal names the registry and the limit" 1 \
    "$(grep -c 'timed out after 3 s waiting for the registry at 127.0.0.1:15000' "$folder/out.log")"
}

build_push_test_int_mark() {
  local folder="$1" digest="$2"
  rm -f "$folder/digests.yaml"
  build_push_test_expect_equal "an image with the integration mark is refused" "1:0" \
    "$(INT_MARK=1 build_push_test_run "$folder" "$digest" "$digest"):$(build_push_test_lines "$folder")"
  build_push_test_expect_equal "nothing of it reaches the registry" 0 "$(grep -c . "$folder/skopeo-calls")"
  build_push_test_expect_equal "the refusal names the mark" 1 \
    "$(grep -c 'carries the integration mark org.mesail.int-build=1' "$folder/out.log")"
  build_push_test_expect_equal "an image whose mark cannot be read is refused" "1:0" \
    "$(INT_MARK=unreadable build_push_test_run "$folder" "$digest" "$digest"):$(grep -c . "$folder/skopeo-calls")"
  build_push_test_expect_equal "a marked image still builds without a push" 0 "$(FAKE_INT_MARK=1 build_push_test_build "$folder" directory)"
}

build_push_test_main() {
  local folder a b
  folder="$(mktemp -d)"
  # shellcheck disable=SC2064
  trap "rm -rf '$folder'" EXIT
  mkdir -p "$folder/logs"
  build_push_test_fakes "$folder"
  a="$(build_push_test_hex a)"
  b="$(build_push_test_hex b)"

  build_push_test_expect_equal "a matching digest is recorded" "0:1" "$(build_push_test_run "$folder" "$a" "$a"):$(build_push_test_lines "$folder")"
  build_push_test_expect_equal "the record names the mirror and the digest" 1 "$(grep -c "^  directory: registry.mesail.local/mesail/directory@sha256:$a\$" "$folder/digests.yaml")"
  bash "$(dirname "$(build_push_test_script)")/check-digests.sh" "$folder/digests.yaml" > /dev/null 2>&1
  build_push_test_expect_equal "digests.yaml is itself digest only" 0 "$?"

  rm -f "$folder/digests.yaml"
  build_push_test_expect_equal "a mismatch is refused and records nothing" "1:0" "$(build_push_test_run "$folder" "$a" "$b"):$(build_push_test_lines "$folder")"

  build_push_test_run "$folder" "$a" "$a" > /dev/null
  build_push_test_expect_equal "a moved tag is refused" "1:1" "$(build_push_test_run "$folder" "$b" "$b"):$(build_push_test_lines "$folder")"
  build_push_test_registry_wait "$folder" "$a"
  build_push_test_int_mark "$folder" "$a"
  build_push_test_link_bases
  build_push_test_image_settings "$folder"
  build_push_test_floci_settings
  build_push_test_relay_sink "$folder"
  echo "all passed"
}

build_push_test_main "$@"
