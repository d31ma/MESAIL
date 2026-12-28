#!/usr/bin/env bash
# shellcheck shell=bash
set -uo pipefail
# shellcheck source-path=SCRIPTDIR
source "$(cd "$(dirname "$0")/../../scripts/ci" && pwd)/work-folder.sh"

warm_up_test_script() {
  echo "$(cd "$(dirname "$0")" && pwd)/warm-up.sh"
}

warm_up_test_fail() {
  echo "FAIL $1: $2" >&2
  exit 1
}

warm_up_test_pass() {
  echo "ok   $1"
}

warm_up_test_expect_equal() {
  local name="$1" expected="$2" actual="$3"
  if [ "$expected" != "$actual" ]; then warm_up_test_fail "$name" "expected '$expected', got '$actual'"; fi
  warm_up_test_pass "$name"
}

warm_up_test_write_start_pair() {
  cat > "$1/lib/start-pair.sh" <<'FAKE'
#!/bin/sh
echo "$@" > "$FAKE_STATE/arguments"
echo "$YON_EGRESS_ENFORCEMENT" > "$FAKE_STATE/environment"
if [ -d "$FAKE_DATA_ROOT" ]; then echo present > "$FAKE_STATE/root-during"; else echo missing > "$FAKE_STATE/root-during"; fi
if [ -d "$MESAIL_CACHE_DIR/runtime/handlers-v1" ]; then echo present > "$FAKE_STATE/handlers-during"; else echo missing > "$FAKE_STATE/handlers-during"; fi
exit "${FAKE_EXIT:-0}"
FAKE
  chmod 755 "$1/lib/start-pair.sh"
}

warm_up_test_make_folder() {
  local folder
  folder="$(mktemp -d "$WORK_FOLDER/XXXXXX")"
  mkdir -p "$folder/lib" "$folder/state" "$folder/app" "$folder/cache/runtime/handlers-v1" "$folder/cache/runtime/precompression-v1"
  cp "$(warm_up_test_script)" "$folder/lib/warm-up.sh"
  warm_up_test_write_start_pair "$folder"
  echo "$folder"
}

warm_up_test_run() {
  local folder="$1" data_root_file="$2" exit_code="${3:-0}"
  FAKE_STATE="$folder/state" FAKE_DATA_ROOT="$folder/data/directory" FAKE_EXIT="$exit_code" MESAIL_CACHE_DIR="$folder/cache" \
    sh "$folder/lib/warm-up.sh" "$folder/app" "$data_root_file" > "$folder/state/output" 2>&1
}

warm_up_test_data_service() {
  local folder
  folder="$(warm_up_test_make_folder)"
  echo "$folder/data/directory" > "$folder/data-root"
  warm_up_test_run "$folder" "$folder/data-root"
  warm_up_test_expect_equal "data service: warm up ends well" 0 "$?"
  warm_up_test_expect_equal "data service: start pair gets the app folder and --warm" "$folder/app --warm --profile lambda,deploy" "$(cat "$folder/state/arguments")"
  warm_up_test_expect_equal "data service: the proxy egress mode" "proxy" "$(cat "$folder/state/environment")"
  warm_up_test_expect_equal "data service: the data folder exists while handlers are built" present "$(cat "$folder/state/root-during")"
  warm_up_test_expect_equal "data service: the data folder is gone after" "" "$(ls -d "$folder/data/directory" 2> /dev/null)"
  warm_up_test_expect_equal "data service: the second handler copy is gone after" "" "$(ls -d "$folder/cache/runtime/handlers-v1" 2> /dev/null)"
  warm_up_test_expect_equal "data service: the other cache folders stay" "$folder/cache/runtime/precompression-v1" "$(ls -d "$folder/cache/runtime/precompression-v1")"
  warm_up_test_expect_equal "data service: the handler copy was still there while building" present "$(cat "$folder/state/handlers-during")"
  rm -rf "$folder"
}

warm_up_test_service_without_data() {
  local folder
  folder="$(warm_up_test_make_folder)"
  : > "$folder/data-root"
  warm_up_test_run "$folder" "$folder/data-root"
  warm_up_test_expect_equal "no data service: warm up ends well" 0 "$?"
  warm_up_test_expect_equal "no data service: start pair still runs" "$folder/app --warm --profile lambda,deploy" "$(cat "$folder/state/arguments")"
  warm_up_test_expect_equal "no data service: no data folder is made" "" "$(ls -d "$folder/data" 2> /dev/null)"
  rm -rf "$folder"
}

warm_up_test_failing_start_pair() {
  local folder
  folder="$(warm_up_test_make_folder)"
  : > "$folder/data-root"
  warm_up_test_run "$folder" "$folder/data-root" 7
  warm_up_test_expect_equal "failing start pair: warm up fails too" 7 "$?"
  warm_up_test_expect_equal "failing start pair: the cache is not touched" "$folder/cache/runtime/handlers-v1" "$(ls -d "$folder/cache/runtime/handlers-v1")"
  rm -rf "$folder"
}

warm_up_test_main() {
  work_folder_remove_on_exit "$(mktemp -d)"
  warm_up_test_data_service
  warm_up_test_service_without_data
  warm_up_test_failing_start_pair
  echo "all warm-up tests passed"
}

warm_up_test_main
