#!/usr/bin/env bash
# shellcheck shell=bash
# shellcheck disable=SC2016
set -uo pipefail
# shellcheck source-path=SCRIPTDIR
source "$(cd "$(dirname "$0")" && pwd)/work-folder.sh"

temp_files_test_root() {
  cd "$(dirname "$0")/../.." && pwd
}

temp_files_test_fail() {
  echo "FAIL $1: $2" >&2
  echo "$1" >> "$WORK_FOLDER/failures"
}

temp_files_test_without_trap() {
  local root file
  root="$(temp_files_test_root)"
  for file in $(git -C "$root" grep -l -w mktemp -- '*.sh' ':!*_test.sh'); do
    grep -q -E "^[[:space:]]*trap [\"'].*[\"'] EXIT" "$root/$file" || echo "$file"
  done
}

temp_files_test_every_script_has_a_trap() {
  local missing
  missing="$(temp_files_test_without_trap)"
  if [ -n "$missing" ]; then
    temp_files_test_fail "every script that calls mktemp has an EXIT trap" "$(echo "$missing" | tr '\n' ' ')"
    return
  fi
  echo "ok   every script that calls mktemp has an EXIT trap"
}

temp_files_test_fake_mktemp() {
  cat > "$1/mktemp" << 'FAKE'
#!/bin/sh
echo "$*" >> "$MADE_LOG"
case "$#:${1:-}" in
  0:) exec /usr/bin/mktemp "$TMPDIR/XXXXXX" ;;
  1:-d) exec /usr/bin/mktemp -d "$TMPDIR/XXXXXX" ;;
  *) exec /usr/bin/mktemp "$@" ;;
esac
FAKE
  chmod 755 "$1/mktemp"
}

temp_files_test_fake_engine() {
  printf '#!/bin/sh\nexit 0\n' > "$1"
  chmod 755 "$1"
}

temp_files_test_copy() {
  local work="$1" root file
  root="$(temp_files_test_root)"
  mkdir -p "$work/bin" "$work/app" "$work/copy/docs/mesail/ux"
  cp -R "$root/scripts" "$root/deploy" "$work/copy/"
  cp -R "$root/docs/mesail/ux/mockups" "$work/copy/docs/mesail/ux/"
  for file in $(git -C "$root" grep -l -w mktemp -- '*.sh' ':!*_test.sh'); do
    sed -e '/^main "\$@"$/d' -e '/^main$/d' "$root/$file" > "$work/copy/$file"
  done
  cp "$root/scripts/start-pair.sh" "$work/copy/scripts/start-pair-whole.sh"
  : > "$work/copy/nothing.sh"
  temp_files_test_fake_mktemp "$work/bin"
  temp_files_test_fake_engine "$work/bin/kyckr"
  temp_files_test_fake_engine "$work/bin/kwyckr"
}

temp_files_test_run() {
  local work="$1" shell="$2" script="$3" stubs="$4" call="$5"
  rm -rf "${work:?}/temp" "$work/made"
  mkdir -p "$work/temp"
  : > "$work/made"
  PATH="$work/bin:$PATH" TMPDIR="$work/temp" MADE_LOG="$work/made" WORK="$work" \
    "$shell" -c 'set -eu; . "$1"; eval "$2"; eval "$3"' \
    "$work/copy/$(dirname "$script")/runner" "$work/copy/$script" "$stubs" "$call" > "$work/out" 2>&1
}

temp_files_test_expect_clean() {
  local work="$1" name="$2" left
  if [ ! -s "$work/made" ]; then temp_files_test_fail "$name" "no temp file was made: $(cat "$work/out")"; return; fi
  left="$(find "$work/temp" -mindepth 1 | wc -l | tr -d ' ')"
  if [ "$left" != 0 ]; then temp_files_test_fail "$name" "$left temp files left"; return; fi
  echo "ok   $name"
}

temp_files_test_stopped() {
  local work="$1" name="$2" shell="$3" script="$4" stubs="$5" call="$6"
  if temp_files_test_run "$work" "$shell" "$script" "$stubs" "$call"; then
    temp_files_test_fail "$name" "expected the run to stop, got: $(cat "$work/out")"
  fi
  temp_files_test_expect_clean "$work" "$name, stopped half-way"
}

temp_files_test_both() {
  local work="$1" name="$2" script="$3" stubs="$4" stop="$5" call="$6"
  temp_files_test_run "$work" bash "$script" "$stubs" "$call" || temp_files_test_fail "$name" "$(cat "$work/out")"
  temp_files_test_expect_clean "$work" "$name, to the end"
  temp_files_test_stopped "$work" "$name" bash "$script" "$stubs; $stop" "$call"
}

temp_files_test_deploy_scripts() {
  local work="$1" shell
  shell="$(command -v dash || command -v sh)"
  temp_files_test_stopped "$work" "the realtime private hosts folder" "$shell" deploy/lambda/realtime-start.sh \
    'cluster_addresses_given() { true; }; mkdir() { return 1; }' 'name_private_hosts "$WORK/none.json"'
  temp_files_test_stopped "$work" "the scheduler tick folder" "$shell" deploy/lambda/scheduler.sh \
    'service_token() { echo t; }; repeat_seconds() { echo 1; }; now_seconds() { echo 0; }; call_until_done() { exit 3; }' 'run_tick'
}

temp_files_test_mockup_build() {
  local work="$1"
  printf '#!/bin/sh\nexit 3\n' > "$work/bin/bun"
  chmod 755 "$work/bin/bun"
  temp_files_test_stopped "$work" "the mockup build folder" sh nothing.sh \
    'true' 'sh "$WORK/copy/docs/mesail/ux/mockups/build/build.sh" "$WORK"'
}

temp_files_test_tool_download() {
  local work="$1"
  temp_files_test_both "$work" "the partial tool download" scripts/ci/install-tools.sh \
    'curl() { echo x > "$6"; }; tool_lock_verify() { true; }' 'curl() { return 7; }' \
    'fetch_verified u abc "$TMPDIR"; rm "$TMPDIR/abc"'
}

temp_files_test_capture() {
  local work="$1" stubs
  stubs='prepare_scratch_volume() { :; }; app_containers() { echo c; }; app_image() { echo i; }; scratch_volume() { echo v; }
    jq() { :; }; docker() { if [ "$1" = inspect ]; then echo YCKR_X=1; fi; }'
  temp_files_test_both "$work" "the capture environment file" scripts/floci/capture.sh "$stubs" \
    'docker() { if [ "$1" = run ]; then exit 3; fi; echo YCKR_X=1; }' 'time_byckr app /dev/null'
  temp_files_test_stopped "$work" "the capture environment file while it is written" bash scripts/floci/capture.sh \
    "$stubs; chmod() { exit 3; }" 'file="$(byckr_environment_file app)"'
}

temp_files_test_floci_common() {
  local work="$1"
  temp_files_test_both "$work" "the generated secrets file" scripts/floci/common.sh \
    'mesail_stack() { :; }' 'chmod() { return 1; }' 'mesail_generate_secrets > "$WORK/path"; test -f "$(cat "$WORK/path")"; rm "$(cat "$WORK/path")"'
  temp_files_test_both "$work" "the directory answer file" scripts/floci/common.sh \
    'curl() { echo "200 time=0"; }; mesail_error_summary() { :; }' 'curl() { return 7; }' 'mesail_directory_call base t GET /x'
}

temp_files_test_deploy_keys() {
  local work="$1"
  temp_files_test_both "$work" "the DKIM key file" scripts/floci/deploy.sh \
    'dkim_records_dir() { echo "$WORK"; }; dkim_selector() { echo s; }; dkim_public_record() { cat > /dev/null; }; dkim_variable() { echo V; }
    openssl() { :; }; jq() { :; }' 'openssl() { return 1; }' 'dkim_key example.test'
  temp_files_test_both "$work" "the function environment file" scripts/floci/deploy.sh \
    'environment_lines() { :; }; dkim_keys() { :; }; jq() { cat > /dev/null; }' 'chmod() { return 1; }' \
    'environment_file app > "$WORK/path"; test -f "$(cat "$WORK/path")"; rm "$(cat "$WORK/path")"'
}

temp_files_test_deploy_functions() {
  local work="$1" stubs function
  stubs='environment_file() { mktemp "$TMPDIR/e.XXXXXX"; }; mesail_aws() { :; }; function_name() { echo f; }; image_uri() { echo i; }
    role_arn() { echo r; }; mesail_stack() { echo a; }; mesail_service_field() { echo 1; }; storage_arguments() { :; }'
  for function in create_function update_function; do
    temp_files_test_both "$work" "the environment file of $function" scripts/floci/deploy.sh "$stubs" \
      'mesail_aws() { return 1; }' "$function app"
  done
}

temp_files_test_tokens() {
  local work="$1" tokens
  tokens="$work/copy/scripts/floci/tokens.sh"
  temp_files_test_both "$work" "the test token file" scripts/floci/test.sh \
    "printf '#!/bin/sh\necho MESAIL_TOKEN_A=1\n' > '$tokens'" "printf '#!/bin/sh\nexit 3\n' > '$tokens'" 'load_tokens'
}

temp_files_test_image() {
  local work="$1" stubs function
  stubs='mesail_byckr_image_mount_point() { echo /x; }; mesail_finishes_within() { :; }; mesail_byckr_image_name_problem() { echo none; }
    mesail_byckr_image_explain_users() { :; }'
  for function in mesail_byckr_image_write_problem mesail_byckr_image_unused; do
    temp_files_test_both "$work" "the file of $function" scripts/byckr-image.sh "$stubs" \
      'mesail_finishes_within() { exit 3; }' "$function"
  done
}

temp_files_test_image_push() {
  local work="$1"
  temp_files_test_both "$work" "the saved image archive" scripts/k3s/build-push.sh \
    'build_push_commit() { echo abc; }; build_push_build() { :; }; build_push_refuse_int_image() { :; }; build_push_save() { echo i > "$2"; }
    build_push_copy() { echo sha256:1 > "$3"; }; build_push_remote_digest() { echo sha256:1; }; build_push_record() { :; }
    build_push_check_recorded() { :; }' 'build_push_copy() { echo partial > "$3"; return 1; }' 'build_push_one directory 1'
  temp_files_test_both "$work" "the probe digest file" scripts/k3s/node-check.sh \
    'pin() { echo 1; }; zot_auth_file() { echo a; }; skopeo() { :; }; DOCKER_HOST=x' 'skopeo() { return 1; }' 'push_probe image'
}

temp_files_test_kit() {
  local work="$1"
  temp_files_test_both "$work" "the kit check folder" scripts/kit-sync.sh \
    'write_app() { :; }' 'write_app() { return 1; }' 'check_app "$WORK" "$WORK/app"'
  temp_files_test_both "$work" "the vendor check folder" scripts/kit-sync.sh \
    'vendored_copy_matches() { :; }' 'vendored_copy_matches() { exit 3; }' 'check_vendored_module "$WORK" "$WORK/app"'
}

temp_files_test_start_pair() {
  local work="$1"
  mkdir -p "$work/fail"
  printf '#!/bin/sh\nexit 1\n' > "$work/fail/chmod"
  chmod 755 "$work/fail/chmod"
  temp_files_test_stopped "$work" "the start-pair key file" sh nothing.sh \
    'true' 'PATH="$WORK/fail:$PATH" sh "$WORK/copy/scripts/start-pair-whole.sh" "$WORK/app"'
}

temp_files_test_app_start() {
  local work="$1" stubs
  stubs='address_when_ready() { echo a; }; health_answers() { :; }; start_profile_arguments() { :; }'
  temp_files_test_both "$work" "the app start log" scripts/gates.sh "$stubs" 'health_answers() { exit 3; }' 'app_starts "$WORK/app"'
}

temp_files_test_main() {
  local work
  work="$(mktemp -d "${TMPDIR:-/tmp}/temp-files-test.XXXXXX")" || exit 1
  work_folder_remove_on_exit "$work"
  temp_files_test_every_script_has_a_trap
  temp_files_test_copy "$work"
  temp_files_test_deploy_scripts "$work"
  temp_files_test_mockup_build "$work"
  temp_files_test_tool_download "$work"
  temp_files_test_capture "$work"
  temp_files_test_floci_common "$work"
  temp_files_test_deploy_keys "$work"
  temp_files_test_deploy_functions "$work"
  temp_files_test_tokens "$work"
  temp_files_test_image "$work"
  temp_files_test_image_push "$work"
  temp_files_test_kit "$work"
  temp_files_test_start_pair "$work"
  temp_files_test_app_start "$work"
  [ ! -s "$work/failures" ] || exit 1
  echo "temp-files: all checks passed"
}

temp_files_test_main
