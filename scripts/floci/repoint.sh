#!/usr/bin/env bash
set -euo pipefail
# shellcheck source-path=SCRIPTDIR
. "$(dirname "$0")/common.sh"

function_names() {
  mesail_aws lambda list-functions --output text --query 'Functions[].FunctionName' | tr '\t' '\n'
}

current_image() {
  mesail_aws lambda get-function --function-name "$1" --output text --query 'Code.ImageUri'
}

image_present() {
  docker image inspect "$1" > /dev/null 2>&1
}

run_image() {
  local service="${1#"$(mesail_stack .functionPrefix)"}"
  echo "$(mesail_stack .imagePrefix)$service:$MESAIL_IMAGE_TAG"
}

point_function() {
  local name="$1" wanted="$2"
  mesail_aws lambda update-function-code --function-name "$name" --image-uri "$wanted" --query '{name: FunctionName, state: State}'
  mesail_aws lambda wait function-updated-v2 --function-name "$name"
}

repoint_function() {
  local name="$1" current wanted
  current="$(current_image "$name")"
  if [ -z "$current" ] || [ "$current" = None ]; then echo "$name has no image; left alone"; return 0; fi
  if image_present "$current"; then echo "$name: image $current exists; left alone"; return 0; fi
  wanted="$(run_image "$name")"
  if ! image_present "$wanted"; then echo "warning: $name points at $current, which is gone, and $wanted does not exist; left alone"; return 0; fi
  point_function "$name" "$wanted"
  echo "$name: repointed from $current to $wanted"
}

main() {
  local name
  for name in $(function_names); do
    if [ "$name" = None ]; then continue; fi
    repoint_function "$name"
  done
}

main "$@"
