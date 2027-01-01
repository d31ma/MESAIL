#!/usr/bin/env bash
# shellcheck shell=bash
set -uo pipefail
# shellcheck source-path=SCRIPTDIR
source "$(cd "$(dirname "$0")/ci" && pwd)/work-folder.sh"

start_pair_test_script() {
  echo "$(cd "$(dirname "$0")" && pwd)/start-pair.sh"
}

start_pair_test_fail() {
  echo "FAIL $1: $2" >&2
  exit 1
}

start_pair_test_pass() {
  echo "ok   $1"
}

start_pair_test_expect_equal() {
  local name="$1" expected="$2" actual="$3"
  if [ "$expected" != "$actual" ]; then start_pair_test_fail "$name" "expected '$expected', got '$actual'"; fi
  start_pair_test_pass "$name"
}

start_pair_test_expect_contains() {
  local name="$1" text="$2" actual="$3"
  if [[ "$actual" != *"$text"* ]]; then start_pair_test_fail "$name" "'$text' not in '$actual'"; fi
  start_pair_test_pass "$name"
}

start_pair_test_expect_missing() {
  local name="$1" text="$2" actual="$3"
  if [[ "$actual" == *"$text"* ]]; then start_pair_test_fail "$name" "'$text' is in '$actual'"; fi
  start_pair_test_pass "$name"
}

start_pair_test_write_backend() {
  cat > "$1/bin/kyckr" <<'EOF'
#!/bin/sh
echo "$@" > "$FAKE_STATE/kyckr.args"
echo $$ > "$FAKE_STATE/kyckr.pid"
cp "$5" "$FAKE_STATE/key.seen"
ls -l "$5" | cut -c1-10 > "$FAKE_STATE/key.mode"
trap 'if [ "${FAKE_BACKEND:-normal}" = last-words ]; then echo "backend last words"; fi; exit 0' TERM
case "${FAKE_BACKEND:-normal}" in
  leaves-child) (trap '' TERM; exec sleep 30) & echo $! > "$FAKE_STATE/child.pid" ;;
  die-early) exit 3 ;;
  no-ready) while :; do sleep 0.1; done ;;
esac
echo "yckr: kyckr 26.46.02 ready at 127.0.0.1:41001, waiting for a frontend"
if [ "${FAKE_BACKEND:-normal}" = die-later ]; then sleep 1; exit 4; fi
if [ "${FAKE_BACKEND:-normal}" = chatty ]; then awk 'BEGIN { for (i = 1; i <= 2000; i++) print "backend line " i }'; fi
while :; do sleep 0.1; done
EOF
}

start_pair_test_write_frontend() {
  cat > "$1/bin/kwyckr" <<'EOF'
#!/bin/sh
echo "$@" > "$FAKE_STATE/kwyckr.args"
echo $$ > "$FAKE_STATE/kwyckr.pid"
echo $$ >> "$FAKE_STATE/kwyckr.starts"
trap 'exit 0' TERM
unlinked() {
  echo "yckr: kwyckr 26.46.02 ready at http://127.0.0.1:41003/, no backend: start it with yckr --k serve $2" >&2
  while :; do sleep 0.1; done
}
case "${FAKE_FRONTEND:-normal}" in
  unlinked) unlinked "$@" ;;
  unlinked-once) [ "$(wc -l < "$FAKE_STATE/kwyckr.starts")" -gt 1 ] || unlinked "$@" ;;
esac
echo "yckr: kwyckr 26.46.02 ready at http://127.0.0.1:41002/, linked to kyckr 26.46.02 at 127.0.0.1:41001" >&2
if [ "${FAKE_FRONTEND:-normal}" = die ]; then sleep 1; exit 5; fi
if [ "${FAKE_FRONTEND:-normal}" = complains ]; then echo "frontend warning" >&2; fi
if [ "${FAKE_FRONTEND:-normal}" = chatty ]; then sleep 1; awk 'BEGIN { for (i = 1; i <= 2000; i++) print "frontend line " i }'; awk 'BEGIN { for (i = 1; i <= 2000; i++) print "frontend error " i }' >&2; fi
while :; do sleep 0.1; done
EOF
}

start_pair_test_make_case() {
  local folder
  folder="$(mktemp -d "$WORK_FOLDER/XXXXXX")"
  mkdir -p "$folder/bin" "$folder/state" "$folder/app"
  start_pair_test_write_backend "$folder"
  start_pair_test_write_frontend "$folder"
  chmod 755 "$folder/bin/kyckr" "$folder/bin/kwyckr"
  echo "$folder"
}

start_pair_test_run() {
  local settings="$1" shell="$2" folder="$3"
  shift 3
  # shellcheck disable=SC2086
  env PATH="$folder/bin:/usr/bin:/bin" FAKE_STATE="$folder/state" $settings "$shell" "$(start_pair_test_script)" "$@"
}

start_pair_test_start() {
  local settings="$1" shell="$2" folder="$3"
  shift 3
  # shellcheck disable=SC2086
  env PATH="$folder/bin:/usr/bin:/bin" FAKE_STATE="$folder/state" $settings "$shell" "$(start_pair_test_script)" "$@" > "$folder/out" 2>&1 &
  started_pid=$!
  echo "$started_pid" > "$folder/state/start-pair.pid"
}

start_pair_test_wait_for_text() {
  local file="$1" text="$2" tenths=0
  while ! grep -q -F -- "$text" "$file" 2> /dev/null; do
    if [ "$tenths" -ge 100 ]; then return 1; fi
    sleep 0.1
    tenths=$((tenths + 1))
  done
}

start_pair_test_wait_for_exit() {
  local pid="$1" tenths=0
  while kill -0 "$pid" 2> /dev/null; do
    if [ "$tenths" -ge 100 ]; then return 1; fi
    sleep 0.1
    tenths=$((tenths + 1))
  done
}

start_pair_test_gone() {
  local name="$1" file="$2" pid
  pid="$(cat "$file" 2> /dev/null)"
  [ -n "$pid" ] || start_pair_test_fail "$name" "no pid in $file"
  if kill -0 "$pid" 2> /dev/null; then start_pair_test_fail "$name" "process $pid still runs"; fi
  start_pair_test_pass "$name"
}

start_pair_test_stop() {
  local pid="$1"
  kill -TERM "$pid" 2> /dev/null
  start_pair_test_wait_for_exit "$pid" || start_pair_test_fail "the script stops on TERM" "still running"
  wait "$pid"
}

start_pair_test_finish() {
  local pid="$1"
  start_pair_test_wait_for_exit "$pid" || start_pair_test_fail "the script ends" "still running"
  wait "$pid"
  finished_code=$?
}

start_pair_test_arguments() {
  local shell="$1" folder pid key
  folder="$(start_pair_test_make_case)"
  start_pair_test_start FAKE_NONE=1 "$shell" "$folder" "$folder/app" --port 8080
  pid="$started_pid"
  start_pair_test_wait_for_text "$folder/out" "kwyckr 26.46.02 ready at" || start_pair_test_fail "the frontend started" "$(cat "$folder/out")"
  key="$(awk '{ print $5 }' "$folder/state/kyckr.args")"
  start_pair_test_expect_equal "kyckr serves the app in production on a free port" "serve $folder/app --production --key-file $key --port 0" "$(cat "$folder/state/kyckr.args")"
  start_pair_test_expect_equal "kwyckr starts the app against the backend address with the same key" "start $folder/app --backend http://127.0.0.1:41001 --key-file $key --port 8080" "$(cat "$folder/state/kwyckr.args")"
  start_pair_test_expect_contains "the frontend's ready line reaches the caller" "kwyckr 26.46.02 ready at http://127.0.0.1:41002/" "$(cat "$folder/out")"
  start_pair_test_expect_contains "the backend's ready line reaches the caller" "kyckr 26.46.02 ready at 127.0.0.1:41001" "$(cat "$folder/out")"
  start_pair_test_expect_equal "the key file is private" "-rw-------" "$(cat "$folder/state/key.mode")"
  start_pair_test_expect_equal "the key is 43 base64url characters" 1 "$(grep -c -E '^[A-Za-z0-9_-]{43}$' "$folder/state/key.seen")"
  start_pair_test_stop "$pid"
  start_pair_test_gone "the backend is stopped" "$folder/state/kyckr.pid"
  start_pair_test_gone "the frontend is stopped" "$folder/state/kwyckr.pid"
  if [ -e "$key" ]; then start_pair_test_fail "the key file is removed" "$key is left"; fi
  start_pair_test_pass "the key file is removed"
  rm -rf "$folder"
}

start_pair_test_host_options() {
  local shell="$1" folder pid
  folder="$(start_pair_test_make_case)"
  start_pair_test_start FAKE_NONE=1 "$shell" "$folder" "$folder/app" --host 0.0.0.0 --port 8106 --allow-non-loopback
  pid="$started_pid"
  start_pair_test_wait_for_text "$folder/out" "kwyckr 26.46.02 ready at" || start_pair_test_fail "the frontend started" "$(cat "$folder/out")"
  start_pair_test_expect_contains "the frontend gets the host and the non-loopback flag" "--port 8106 --host 0.0.0.0 --allow-non-loopback" "$(cat "$folder/state/kwyckr.args")"
  start_pair_test_expect_missing "the backend stays on loopback" "--host" "$(cat "$folder/state/kyckr.args")"
  start_pair_test_stop "$pid"
  rm -rf "$folder"
}

start_pair_test_profiles() {
  local shell="$1" folder pid
  folder="$(start_pair_test_make_case)"
  start_pair_test_start FAKE_NONE=1 "$shell" "$folder" "$folder/app" --profile lambda,secrets
  pid="$started_pid"
  start_pair_test_wait_for_text "$folder/out" "kwyckr 26.46.02 ready at" || start_pair_test_fail "the frontend started" "$(cat "$folder/out")"
  start_pair_test_expect_contains "kyckr gets the profiles in one list" "--port 0 --profile lambda,secrets" "$(cat "$folder/state/kyckr.args")"
  start_pair_test_expect_missing "kwyckr gets no profile" "--profile" "$(cat "$folder/state/kwyckr.args")"
  start_pair_test_stop "$pid"
  rm -rf "$folder"
}

start_pair_test_no_host_means_loopback() {
  local shell="$1" folder pid
  folder="$(start_pair_test_make_case)"
  start_pair_test_start FAKE_NONE=1 "$shell" "$folder" "$folder/app"
  pid="$started_pid"
  start_pair_test_wait_for_text "$folder/out" "kwyckr 26.46.02 ready at" || start_pair_test_fail "the frontend started" "$(cat "$folder/out")"
  start_pair_test_expect_missing "no host is passed by default" "--host" "$(cat "$folder/state/kwyckr.args")"
  start_pair_test_expect_contains "the default port is a free one" "--port 0" "$(cat "$folder/state/kwyckr.args")"
  start_pair_test_stop "$pid"
  rm -rf "$folder"
}

start_pair_test_backend_stops_first() {
  local shell="$1" folder
  folder="$(start_pair_test_make_case)"
  start_pair_test_start FAKE_BACKEND=die-early "$shell" "$folder" "$folder/app"
  start_pair_test_finish "$started_pid"
  start_pair_test_expect_equal "a backend that stops before it is ready ends the script with a failure" 1 "$finished_code"
  start_pair_test_expect_contains "the reason is named" "kyckr stopped before it was ready" "$(cat "$folder/out")"
  if [ -e "$folder/state/kwyckr.args" ]; then start_pair_test_fail "the frontend is not started" "kwyckr ran"; fi
  start_pair_test_pass "the frontend is not started"
  rm -rf "$folder"
}

start_pair_test_backend_never_ready() {
  local shell="$1" folder
  folder="$(start_pair_test_make_case)"
  start_pair_test_start "FAKE_BACKEND=no-ready MESAIL_START_TIMEOUT=1" "$shell" "$folder" "$folder/app"
  start_pair_test_finish "$started_pid"
  start_pair_test_expect_equal "a backend with no ready line ends the script with a failure" 1 "$finished_code"
  start_pair_test_expect_contains "the time limit is named" "did not report a ready address within 1 s" "$(cat "$folder/out")"
  start_pair_test_gone "the silent backend is stopped" "$folder/state/kyckr.pid"
  rm -rf "$folder"
}

start_pair_test_frontend_stops() {
  local shell="$1" folder
  folder="$(start_pair_test_make_case)"
  start_pair_test_start FAKE_FRONTEND=die "$shell" "$folder" "$folder/app"
  start_pair_test_finish "$started_pid"
  start_pair_test_expect_equal "the script ends with the frontend's exit code" 5 "$finished_code"
  start_pair_test_expect_contains "the message names the exit code" "a Yon process ended (exit 5)" "$(cat "$folder/out")"
  start_pair_test_gone "the backend is stopped with it" "$folder/state/kyckr.pid"
  rm -rf "$folder"
}

start_pair_test_frontend_links_on_the_second_start() {
  local shell="$1" folder pid first
  folder="$(start_pair_test_make_case)"
  start_pair_test_start FAKE_FRONTEND=unlinked-once "$shell" "$folder" "$folder/app"
  pid="$started_pid"
  start_pair_test_wait_for_text "$folder/out" "linked to kyckr" || start_pair_test_fail "a frontend with no backend is started again" "$(cat "$folder/out")"
  start_pair_test_expect_equal "the frontend is started twice" 2 "$(($(wc -l < "$folder/state/kwyckr.starts")))"
  first="$(head -1 "$folder/state/kwyckr.starts")"
  if kill -0 "$first" 2> /dev/null; then start_pair_test_fail "the unlinked frontend is stopped" "process $first still runs"; fi
  start_pair_test_pass "the unlinked frontend is stopped"
  start_pair_test_expect_missing "the unlinked ready line does not reach the caller" "41003" "$(cat "$folder/out")"
  start_pair_test_stop "$pid"
  start_pair_test_gone "the linked frontend is stopped" "$folder/state/kwyckr.pid"
  rm -rf "$folder"
}

start_pair_test_frontend_never_links() {
  local shell="$1" folder
  folder="$(start_pair_test_make_case)"
  start_pair_test_start "FAKE_FRONTEND=unlinked MESAIL_START_TIMEOUT=1" "$shell" "$folder" "$folder/app"
  start_pair_test_finish "$started_pid"
  start_pair_test_expect_equal "a frontend that never links ends the script with a failure" 1 "$finished_code"
  start_pair_test_expect_contains "the link time limit is named" "kwyckr did not link to kyckr within 1 s" "$(cat "$folder/out")"
  start_pair_test_gone "the unlinked frontend is stopped at the end" "$folder/state/kwyckr.pid"
  start_pair_test_gone "the backend is stopped at the end" "$folder/state/kyckr.pid"
  rm -rf "$folder"
}

start_pair_test_write_temp_maker() {
  cat > "$1/bin/mktemp" <<'EOF'
#!/bin/sh
case "$#" in
  0) exec /usr/bin/mktemp "$TMPDIR/XXXXXX" ;;
esac
exec /usr/bin/mktemp "$@"
EOF
  chmod 755 "$1/bin/mktemp"
}

start_pair_test_output_does_not_pile_up() {
  local shell="$1" folder pid bytes
  folder="$(start_pair_test_make_case)"
  mkdir "$folder/temp"
  start_pair_test_write_temp_maker "$folder"
  start_pair_test_start "FAKE_BACKEND=chatty FAKE_FRONTEND=chatty TMPDIR=$folder/temp" "$shell" "$folder" "$folder/app"
  pid="$started_pid"
  start_pair_test_wait_for_text "$folder/out" "frontend error 2000" || start_pair_test_fail "the frontend's lines reach the caller" "$(tail -3 "$folder/out")"
  start_pair_test_expect_equal "every backend line reaches the caller" 2000 "$(($(grep -c '^backend line ' "$folder/out")))"
  start_pair_test_expect_equal "every frontend line reaches the caller" 2000 "$(($(grep -c '^frontend line ' "$folder/out")))"
  start_pair_test_expect_equal "every frontend error line reaches the caller" 2000 "$(($(grep -c '^frontend error ' "$folder/out")))"
  start_pair_test_expect_equal "the key file is in the measured temp folder" 1 "$(($(find "$folder/temp" -type f -exec grep -l -E '^[A-Za-z0-9_-]{43}$' {} + | wc -l)))"
  bytes="$(($(find "$folder/temp" -type f -exec cat {} + | wc -c)))"
  if [ "$bytes" -ge 1000 ]; then start_pair_test_fail "the output does not pile up in the temp folder" "$bytes bytes"; fi
  start_pair_test_pass "the output does not pile up in the temp folder"
  start_pair_test_stop "$pid"
  start_pair_test_expect_equal "nothing is left in the temp folder" 0 "$(($(find "$folder/temp" -mindepth 1 | wc -l)))"
  rm -rf "$folder"
}

start_pair_test_frontend_errors_stay_errors() {
  local shell="$1" folder pid
  folder="$(start_pair_test_make_case)"
  env PATH="$folder/bin:/usr/bin:/bin" FAKE_STATE="$folder/state" FAKE_FRONTEND=complains "$shell" "$(start_pair_test_script)" "$folder/app" > "$folder/out" 2> "$folder/err" &
  pid=$!
  echo "$pid" > "$folder/state/start-pair.pid"
  start_pair_test_wait_for_text "$folder/err" "frontend warning" || start_pair_test_wait_for_text "$folder/out" "frontend warning" || start_pair_test_fail "the frontend's warning reaches the caller" "$(cat "$folder/out" "$folder/err")"
  start_pair_test_expect_contains "the frontend's warning is on stderr" "frontend warning" "$(cat "$folder/err")"
  start_pair_test_expect_missing "the frontend's warning is not on stdout" "frontend warning" "$(cat "$folder/out")"
  start_pair_test_stop "$pid"
  rm -rf "$folder"
}

start_pair_test_leftover_child_does_not_hold_the_script() {
  local shell="$1" folder pid
  folder="$(start_pair_test_make_case)"
  start_pair_test_start FAKE_BACKEND=leaves-child "$shell" "$folder" "$folder/app"
  pid="$started_pid"
  start_pair_test_wait_for_text "$folder/out" "kwyckr 26.46.02 ready at" || start_pair_test_fail "the frontend started" "$(cat "$folder/out")"
  start_pair_test_stop "$pid"
  start_pair_test_pass "a child that keeps the backend's output open does not keep the script running"
  kill -KILL "$(cat "$folder/state/child.pid")" 2> /dev/null
  rm -rf "$folder"
}

start_pair_test_write_sleeping_follower() {
  cat > "$1/bin/tail" <<'EOF'
#!/bin/sh
case " $* " in
  *" -f "*) exec sleep 30 ;;
esac
exec /usr/bin/tail "$@"
EOF
  chmod 755 "$1/bin/tail"
}

start_pair_test_backend_lines_without_a_follower() {
  local shell="$1" folder pid
  folder="$(start_pair_test_make_case)"
  start_pair_test_write_sleeping_follower "$folder"
  start_pair_test_start FAKE_BACKEND=last-words "$shell" "$folder" "$folder/app"
  pid="$started_pid"
  start_pair_test_wait_for_text "$folder/out" "kwyckr 26.46.02 ready at" || start_pair_test_fail "the frontend started" "$(cat "$folder/out")"
  start_pair_test_stop "$pid"
  start_pair_test_expect_contains "the backend's ready line needs no follower" "kyckr 26.46.02 ready at 127.0.0.1:41001" "$(cat "$folder/out")"
  start_pair_test_expect_contains "the backend's last line reaches the caller" "backend last words" "$(cat "$folder/out")"
  rm -rf "$folder"
}

start_pair_test_backend_stops_later() {
  local shell="$1" folder
  folder="$(start_pair_test_make_case)"
  start_pair_test_start FAKE_BACKEND=die-later "$shell" "$folder" "$folder/app"
  start_pair_test_finish "$started_pid"
  start_pair_test_expect_equal "the script ends with the backend's exit code" 4 "$finished_code"
  start_pair_test_gone "the frontend is stopped with it" "$folder/state/kwyckr.pid"
  rm -rf "$folder"
}

start_pair_test_warm_up() {
  local shell="$1" folder
  folder="$(start_pair_test_make_case)"
  start_pair_test_start FAKE_NONE=1 "$shell" "$folder" "$folder/app" --warm
  start_pair_test_finish "$started_pid"
  start_pair_test_expect_equal "a warm-up ends with success once the backend is ready" 0 "$finished_code"
  start_pair_test_expect_contains "the warm-up says the handlers are built" "the handlers of $folder/app are built" "$(cat "$folder/out")"
  start_pair_test_gone "the backend is stopped after the warm-up" "$folder/state/kyckr.pid"
  if [ -e "$folder/state/kwyckr.args" ]; then start_pair_test_fail "the frontend is not started by a warm-up" "kwyckr ran"; fi
  start_pair_test_pass "the frontend is not started by a warm-up"
  rm -rf "$folder"
}

start_pair_test_warm_up_backend_stops() {
  local shell="$1" folder
  folder="$(start_pair_test_make_case)"
  start_pair_test_start FAKE_BACKEND=die-early "$shell" "$folder" "$folder/app" --warm
  start_pair_test_finish "$started_pid"
  start_pair_test_expect_equal "a warm-up of a backend that stops fails" 1 "$finished_code"
  rm -rf "$folder"
}

start_pair_test_bad_calls() {
  local shell="$1" folder output code
  folder="$(start_pair_test_make_case)"
  output="$(start_pair_test_run FAKE_NONE=1 "$shell" "$folder" 2>&1)"
  code=$?
  start_pair_test_expect_equal "no argument is a usage error" 2 "$code"
  start_pair_test_expect_contains "the usage names the app folder" "usage: start-pair.sh <app folder>" "$output"
  output="$(start_pair_test_run FAKE_NONE=1 "$shell" "$folder" "$folder/no-such-app" 2>&1)"
  start_pair_test_expect_contains "a missing app is named" "no app at $folder/no-such-app" "$output"
  rm "$folder/bin/kyckr"
  output="$(start_pair_test_run FAKE_NONE=1 "$shell" "$folder" "$folder/app" 2>&1)"
  start_pair_test_expect_contains "a missing kyckr is named" "kyckr is not on the PATH" "$output"
  rm -rf "$folder"
}

start_pair_test_with_shell() {
  local shell="$1"
  echo "=== start-pair under $shell"
  start_pair_test_arguments "$shell"
  start_pair_test_host_options "$shell"
  start_pair_test_profiles "$shell"
  start_pair_test_no_host_means_loopback "$shell"
  start_pair_test_backend_stops_first "$shell"
  start_pair_test_backend_never_ready "$shell"
  start_pair_test_frontend_stops "$shell"
  start_pair_test_frontend_links_on_the_second_start "$shell"
  start_pair_test_frontend_never_links "$shell"
  start_pair_test_output_does_not_pile_up "$shell"
  start_pair_test_frontend_errors_stay_errors "$shell"
  start_pair_test_leftover_child_does_not_hold_the_script "$shell"
  start_pair_test_backend_lines_without_a_follower "$shell"
  start_pair_test_backend_stops_later "$shell"
  start_pair_test_warm_up "$shell"
  start_pair_test_warm_up_backend_stops "$shell"
  start_pair_test_bad_calls "$shell"
}

start_pair_test_shells() {
  local shell
  for shell in /bin/sh /bin/dash; do
    if [ -x "$shell" ]; then echo "$shell"; fi
  done
}

start_pair_test_stop_left_behind() {
  local file pid
  for file in "$WORK_FOLDER"/*/state/start-pair.pid "$WORK_FOLDER"/*/state/k*.pid; do
    pid="$(cat "$file" 2> /dev/null)" || continue
    kill -TERM "$pid" 2> /dev/null || continue
    start_pair_test_wait_for_exit "$pid" || kill -KILL "$pid" 2> /dev/null
  done
}

start_pair_test_clean_up() {
  start_pair_test_stop_left_behind
  rm -rf "$WORK_FOLDER"
}

start_pair_test_main() {
  local shell
  work_folder_remove_on_exit "$(mktemp -d)"
  trap start_pair_test_clean_up EXIT
  for shell in $(start_pair_test_shells); do
    start_pair_test_with_shell "$shell"
  done
  echo "start-pair: all checks passed"
}

start_pair_test_main
