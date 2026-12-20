#!/usr/bin/env bash
# shellcheck shell=bash
# shellcheck source-path=SCRIPTDIR
set -uo pipefail

repoint_test_folder() {
  cd "$(dirname "$0")" && pwd
}

repoint_test_fail() {
  echo "FAIL $1: $2" >&2
  exit 1
}

repoint_test_expect_status() {
  local name="$1" expected="$2" actual="$3"
  if [ "$expected" != "$actual" ]; then repoint_test_fail "$name" "expected status $expected, got $actual"; fi
  echo "ok   $name"
}

repoint_test_expect_contains() {
  local name="$1" text="$2" file="$3"
  if ! grep -q -F -- "$text" "$file"; then repoint_test_fail "$name" "'$text' not in $(cat "$file")"; fi
  echo "ok   $name"
}

repoint_test_expect_lacks() {
  local name="$1" text="$2" file="$3"
  if grep -q -F -- "$text" "$file"; then repoint_test_fail "$name" "'$text' is in $(cat "$file")"; fi
  echo "ok   $name"
}

repoint_test_line() {
  grep -n -F -- "$1" "$2" | head -1 | cut -d: -f1
}

repoint_test_expect_before() {
  local name="$1" first="$2" second="$3" file="$4" one two
  one="$(repoint_test_line "$first" "$file")"
  two="$(repoint_test_line "$second" "$file")"
  if [ -z "$one" ] || [ -z "$two" ] || [ "$one" -ge "$two" ]; then
    repoint_test_fail "$name" "'$first' (line ${one:-none}) must come before '$second' (line ${two:-none})"
  fi
  echo "ok   $name"
}

repoint_test_write_aws() {
  cat > "$1/bin/aws" << 'FAKE'
#!/usr/bin/env bash
name=""
previous=""
for argument in "$@"; do
  if [ "$previous" = --function-name ]; then name="$argument"; fi
  previous="$argument"
done
case "$*" in
  *list-functions*) cut -f1 "$FAKE_STATE/functions.tsv" | paste -sd '\t' - ;;
  *get-function*) awk -F '\t' -v name="$name" '$1 == name { print $2 }' "$FAKE_STATE/functions.tsv" ;;
  *update-function-code*) echo "update $name $*" >> "$FAKE_STATE/calls.log" ;;
  *wait*) echo "wait $name" >> "$FAKE_STATE/calls.log" ;;
esac
FAKE
  chmod +x "$1/bin/aws"
}

repoint_test_write_docker() {
  cat > "$1/bin/docker" << 'FAKE'
#!/usr/bin/env bash
if [ "$1 $2" = "image inspect" ]; then grep -q -x -F -- "$3" "$FAKE_STATE/images.txt"; exit $?; fi
exit 1
FAKE
  chmod +x "$1/bin/docker"
}

repoint_test_run() {
  local work="$1"
  : > "$work/calls.log"
  FAKE_STATE="$work" PATH="$work/bin:$PATH" MESAIL_IMAGE_TAG=int-new MESAIL_FLOCI_URL=http://127.0.0.1:1 \
    AWS_REGION=us-east-1 MESAIL_LOG_DIR="$work/logs" "$(repoint_test_folder)/repoint.sh" > "$work/out" 2>&1
  echo $? > "$work/status"
}

repoint_test_case_missing_image() {
  local work="$1"
  printf 'mesail-identity\tmesail-lambda-identity:int-old\n' > "$work/functions.tsv"
  printf 'mesail-lambda-identity:int-new\n' > "$work/images.txt"
  repoint_test_run "$work"
  repoint_test_expect_status "a stale function: the run succeeds" 0 "$(cat "$work/status")"
  repoint_test_expect_contains "a stale function is repointed to the new image" "update mesail-identity" "$work/calls.log"
  repoint_test_expect_contains "the new image is the run's image" "--image-uri mesail-lambda-identity:int-new" "$work/calls.log"
  repoint_test_expect_contains "the update is awaited" "wait mesail-identity" "$work/calls.log"
}

repoint_test_case_existing_image() {
  local work="$1"
  printf 'mesail-identity\tmesail-lambda-identity:int-old\n' > "$work/functions.tsv"
  printf 'mesail-lambda-identity:int-old\nmesail-lambda-identity:int-new\n' > "$work/images.txt"
  repoint_test_run "$work"
  repoint_test_expect_status "a function with its image: the run succeeds" 0 "$(cat "$work/status")"
  repoint_test_expect_lacks "a function whose image exists is left alone" "update" "$work/calls.log"
}

repoint_test_case_no_functions() {
  local work="$1"
  : > "$work/functions.tsv"
  printf 'mesail-lambda-identity:int-new\n' > "$work/images.txt"
  repoint_test_run "$work"
  repoint_test_expect_status "no function yet: the run succeeds" 0 "$(cat "$work/status")"
  repoint_test_expect_lacks "no function yet: nothing is updated" "update" "$work/calls.log"
}

repoint_test_case_no_new_image() {
  local work="$1"
  printf 'mesail-notify\tmesail-lambda-notify:int-old\n' > "$work/functions.tsv"
  : > "$work/images.txt"
  repoint_test_run "$work"
  repoint_test_expect_status "no new image: the run succeeds" 0 "$(cat "$work/status")"
  repoint_test_expect_lacks "no new image: the function is left alone" "update" "$work/calls.log"
  repoint_test_expect_contains "no new image: the output says so" "warning: mesail-notify" "$work/out"
}

repoint_test_case_no_image_function() {
  local work="$1"
  printf 'mesail-devhost-probe\tNone\n' > "$work/functions.tsv"
  printf 'mesail-lambda-devhost-probe:int-new\n' > "$work/images.txt"
  repoint_test_run "$work"
  repoint_test_expect_status "a function without an image: the run succeeds" 0 "$(cat "$work/status")"
  repoint_test_expect_lacks "a function without an image is left alone" "update" "$work/calls.log"
}

repoint_test_case_order() {
  local file
  file="$(repoint_test_folder)/../int/floci.sh"
  repoint_test_expect_before "stale functions are repointed before the router is awaited" "repoint.sh" "up.sh" "$file"
}

main() {
  local work
  work="$(mktemp -d "${TMPDIR:-/tmp}/repoint-test.XXXXXX")"
  mkdir -p "$work/bin"
  repoint_test_write_aws "$work"
  repoint_test_write_docker "$work"
  repoint_test_case_missing_image "$work"
  repoint_test_case_existing_image "$work"
  repoint_test_case_no_functions "$work"
  repoint_test_case_no_new_image "$work"
  repoint_test_case_no_image_function "$work"
  repoint_test_case_order
  rm -rf "$work"
  echo "repoint: all checks passed"
}

main "$@"
