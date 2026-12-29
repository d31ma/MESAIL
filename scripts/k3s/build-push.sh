#!/usr/bin/env bash
# shellcheck shell=bash
# shellcheck source-path=SCRIPTDIR/../floci
set -euo pipefail
. "$(cd "$(dirname "${BASH_SOURCE[0]}")/../floci" && pwd)/common.sh"

BUILD_PUSH_MIRROR=registry.mesail.local
BUILD_PUSH_REPOSITORY=mesail
BUILD_PUSH_SHA_LENGTH=12
BUILD_PUSH_SINGLE_IMAGES="router:router-web scheduler:scheduler keycloak:mesail-keycloak smtp:smtp calls:calls realtime:realtime"
BUILD_PUSH_RELAY_SINK=relay-sink

build_push_usage() {
  echo "usage: build-push.sh [--list] [--no-push] [name ...]" >&2
  echo "  names: the Mesail apps and router, scheduler, keycloak, smtp, calls, realtime, relay-sink (default: all)" >&2
  echo "  MESAIL_ZOT_PUSH=127.0.0.1:15000  MESAIL_ZOT_AUTH=~/.config/mesail/k3s/zot-auth.json" >&2
  echo "  MESAIL_DIGESTS_FILE=<where digests.yaml is written>  MESAIL_DOCKER=docker  MESAIL_SKOPEO=skopeo" >&2
  echo "  MESAIL_ZOT_WAIT_SECONDS=60  a push first waits this long for the registry to answer" >&2
  exit 64
}

build_push_docker() {
  "${MESAIL_DOCKER:-docker}" "$@"
}

build_push_skopeo() {
  "${MESAIL_SKOPEO:-skopeo}" "$@"
}

build_push_commit() {
  git -C "$(mesail_root)" rev-parse "--short=$BUILD_PUSH_SHA_LENGTH" HEAD
}

build_push_endpoint() {
  echo "${MESAIL_ZOT_PUSH:-127.0.0.1:15000}"
}

build_push_registry_answers() {
  "${MESAIL_CURL:-curl}" --silent --output /dev/null --max-time 3 "http://$(build_push_endpoint)/v2/" ||
    "${MESAIL_CURL:-curl}" --silent --output /dev/null --max-time 3 --insecure "https://$(build_push_endpoint)/v2/"
}

build_push_wait_registry() {
  if [ "$1" != 1 ]; then return 0; fi
  mesail_step k3s-registry mesail_wait_for "the registry at $(build_push_endpoint) (MESAIL_ZOT_PUSH; is its port forward up?)" \
    "${MESAIL_ZOT_WAIT_SECONDS:-60}" build_push_registry_answers
}

build_push_auth_file() {
  echo "${MESAIL_ZOT_AUTH:-$HOME/.config/mesail/k3s/zot-auth.json}"
}

build_push_digests_file() {
  echo "${MESAIL_DIGESTS_FILE:-$(mesail_log_dir)/digests.yaml}"
}

build_push_names() {
  local entry
  mesail_lambda_services
  for entry in $BUILD_PUSH_SINGLE_IMAGES; do echo "${entry%%:*}"; done
  echo "$BUILD_PUSH_RELAY_SINK"
}

build_push_single_target() {
  local entry
  for entry in $BUILD_PUSH_SINGLE_IMAGES; do
    if [ "${entry%%:*}" = "$1" ]; then echo "${entry#*:}"; return; fi
  done
}

build_push_local_tag() {
  echo "mesail-k3s-$1:$2"
}

build_push_int_arguments() {
  if [ -z "${MESAIL_INT_TOOLS:-}" ]; then return 0; fi
  echo "--build-context=int-tools=$MESAIL_INT_TOOLS"
  echo "--build-arg=INT_BUILD=${MESAIL_INT_BUILD:-}"
  echo "--build-arg=INT_KWYCKR_SHA256=${MESAIL_INT_KWYCKR_SHA256:-}"
  echo "--build-arg=INT_KYCKR_SHA256=${MESAIL_INT_KYCKR_SHA256:-}"
  echo "--build-arg=INT_BYCKR_SHA256=${MESAIL_INT_BYCKR_SHA256:-}"
}

build_push_settings_file() {
  echo "$(mesail_root)/deploy/k3s/settings.json"
}

build_push_image_settings() {
  jq -n -c --arg app "$1" --slurpfile stack "$(mesail_stack_file)" --slurpfile k3s "$(build_push_settings_file)" \
    '($stack[0].appSettings[$app] // {}) * ($k3s[0][$app] // {})'
}

build_push_relay_sink_arguments() {
  echo "--file"
  echo "$(mesail_root)/tests/relaysink/Dockerfile"
  echo "--build-arg=$(sed -n 's/^ARG \(GOLANG_IMAGE=\)/\1/p' "$(mesail_root)/Dockerfile")"
}

build_push_app_arguments() {
  echo "--target=container"
  echo "--build-arg=APP=$1"
  echo "--build-arg=BYCKR=$(mesail_service_field "$1" byckr)"
  echo "--build-arg=SETTINGS=$(build_push_image_settings "$1")"
}

build_push_target_arguments() {
  local target
  if [ "$1" = "$BUILD_PUSH_RELAY_SINK" ]; then build_push_relay_sink_arguments; return; fi
  target="$(build_push_single_target "$1")"
  if [ -n "$target" ]; then echo "--target=$target"; return; fi
  build_push_app_arguments "$1"
}

build_push_build() {
  local name="$1" tag="$2" arguments=() argument
  while IFS= read -r argument; do
    arguments+=("$argument")
  done < <(build_push_target_arguments "$name"; build_push_int_arguments)
  BUILDX_GIT_INFO=false build_push_docker --context default buildx build --builder default --load --progress plain \
    --platform "linux/$(mesail_stack .architecture)" --provenance=false --label org.mesail.stack=k3s \
    "${arguments[@]}" --tag "$tag" "$(mesail_root)"
}

build_push_int_mark() {
  build_push_docker --context default image inspect --format '{{index .Config.Labels "org.mesail.int-build"}}' "$1"
}

build_push_refuse_int_image() {
  local mark
  mark="$(build_push_int_mark "$1")" || return 1
  if [ "$mark" != 1 ]; then return 0; fi
  echo "$1 carries the integration mark org.mesail.int-build=1, so it is not pushed: build it without MESAIL_INT_BUILD" >&2
  return 1
}

build_push_save() {
  build_push_docker --context default save --output "$2" "$1"
}

build_push_destination() {
  echo "$(build_push_endpoint)/$BUILD_PUSH_REPOSITORY/$1:$2"
}

build_push_copy() {
  local archive="$1" destination="$2" digest_file="$3"
  build_push_skopeo copy --dest-tls-verify=false --dest-authfile "$(build_push_auth_file)" \
    --digestfile "$digest_file" "docker-archive:$archive" "docker://$destination"
}

build_push_remote_digest() {
  build_push_skopeo inspect --tls-verify=false --authfile "$(build_push_auth_file)" --format '{{.Digest}}' "docker://$1"
}

build_push_check_match() {
  local name="$1" pushed="$2" remote="$3"
  if [ "$pushed" = "$remote" ]; then return 0; fi
  echo "digest mismatch for $name: push said $pushed, the registry has $remote" >&2
  return 1
}

build_push_check_recorded() {
  local name="$1" digest="$2" recorded
  recorded="$(build_push_recorded_digest "$name")"
  if [ -z "$recorded" ] || [ "$recorded" = "$digest" ]; then return 0; fi
  echo "tag for $name was pushed before with $recorded, now $digest: tags never move" >&2
  return 1
}

build_push_recorded_digest() {
  local file
  file="$(build_push_digests_file)"
  if [ ! -f "$file" ]; then return 0; fi
  sed -n "s#^  $1: .*@\(sha256:[0-9a-f]*\)\$#\1#p" "$file"
}

build_push_record() {
  local name="$1" digest="$2" file
  file="$(build_push_digests_file)"
  if [ ! -f "$file" ]; then
    printf 'registry: %s\ncommit: %s\nimages:\n' "$BUILD_PUSH_MIRROR" "$(build_push_commit)" > "$file"
  fi
  printf '  %s: %s/%s/%s@%s\n' "$name" "$BUILD_PUSH_MIRROR" "$BUILD_PUSH_REPOSITORY" "$name" "$digest" >> "$file"
}

build_push_one() {
  local name="$1" push="$2" tag local_tag archive digest_file pushed remote
  tag="$(build_push_commit)-$name"
  local_tag="$(build_push_local_tag "$name" "$tag")"
  build_push_build "$name" "$local_tag"
  if [ "$push" != 1 ]; then echo "built $local_tag (no push)"; return 0; fi
  build_push_refuse_int_image "$local_tag"
  archive="$(mktemp "${TMPDIR:-/tmp}/mesail-image.XXXXXX")"
  digest_file="$archive.digest"
  build_push_save "$local_tag" "$archive"
  build_push_copy "$archive" "$(build_push_destination "$name" "$tag")" "$digest_file"
  pushed="$(cat "$digest_file")"
  rm -f "$archive" "$digest_file"
  remote="$(build_push_remote_digest "$(build_push_destination "$name" "$tag")")"
  build_push_check_match "$name" "$pushed" "$remote"
  build_push_check_recorded "$name" "$remote"
  build_push_record "$name" "$remote"
  echo "pushed $name $remote"
}

build_push_chosen() {
  if [ "$#" -gt 0 ]; then printf '%s\n' "$@"; return; fi
  build_push_names
}

build_push_main() {
  local push=1 name names=()
  mesail_load_settings
  while [ "$#" -gt 0 ]; do
    case "$1" in
      --list) build_push_names; return 0 ;;
      --no-push) push=0 ;;
      -h | --help) build_push_usage ;;
      *) names+=("$1") ;;
    esac
    shift
  done
  build_push_wait_registry "$push"
  for name in $(build_push_chosen "${names[@]+"${names[@]}"}"); do
    mesail_step "k3s-image-$name" build_push_one "$name" "$push"
  done
  echo "digests: $(build_push_digests_file)"
}

if [ "${BASH_SOURCE[0]}" = "$0" ]; then build_push_main "$@"; fi
