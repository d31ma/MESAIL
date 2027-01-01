#!/usr/bin/env bash
# shellcheck shell=bash
set -uo pipefail
# shellcheck source-path=SCRIPTDIR
source "$(cd "$(dirname "$0")" && pwd)/byckr-image.sh"

byckr_image_test_fail() {
  echo "FAIL $1: $2" >&2
  exit 1
}

byckr_image_test_expect_status() {
  local name="$1" expected="$2" actual="$3"
  if [ "$expected" != "$actual" ]; then byckr_image_test_fail "$name" "expected status $expected, got $actual"; fi
  echo "ok   $name"
}

byckr_image_test_expect_contains() {
  local name="$1" text="$2" file="$3"
  if ! grep -q -F -- "$text" "$file"; then byckr_image_test_fail "$name" "'$text' not in $(cat "$file")"; fi
  echo "ok   $name"
}

byckr_image_test_expect_equal() {
  local name="$1" expected="$2" actual="$3"
  if [ "$expected" != "$actual" ]; then byckr_image_test_fail "$name" "expected '$expected', got '$actual'"; fi
  echo "ok   $name"
}

byckr_image_test_expect_at_most() {
  local name="$1" limit="$2" actual="$3"
  if [ "$actual" -gt "$limit" ]; then byckr_image_test_fail "$name" "took $actual s, limit $limit s"; fi
  echo "ok   $name"
}

byckr_image_test_expect_no_lock() {
  local name="$1"
  if [ -e "$(mesail_byckr_image_lock)" ]; then byckr_image_test_fail "$name" "the lock $(mesail_byckr_image_lock) was left behind"; fi
  echo "ok   $name"
}

byckr_image_test_make_image() {
  hdiutil create -quiet -size 20m -type SPARSEBUNDLE -fs APFS -volname mesail-k18-test "$1"
}

byckr_image_test_detach() {
  if mesail_byckr_image_mounted; then hdiutil detach -quiet "$(mesail_byckr_image_mount_point)"; fi
}

byckr_image_test_attaches_when_missing() {
  local work="$1" status
  mesail_byckr_image_ready 2> "$work/attach.err"
  status=$?
  byckr_image_test_expect_status "a missing mount is attached" 0 "$status"
  byckr_image_test_expect_status "the image is mounted after the attach" 0 "$(mesail_byckr_image_mounted; echo $?)"
  byckr_image_test_expect_contains "the attach is reported" "=== byckr image: attaching" "$work/attach.err"
  byckr_image_test_expect_no_lock "the lock is released after the attach"
}

byckr_image_test_keeps_a_mounted_image() {
  local work="$1" status
  mesail_byckr_image_ready 2> "$work/mounted.err"
  status=$?
  byckr_image_test_expect_status "a mounted image is kept" 0 "$status"
  byckr_image_test_expect_status "a mounted image prints nothing" 1 "$([ -s "$work/mounted.err" ]; echo $?)"
}

byckr_image_test_two_gates_at_once() {
  local work="$1" first second
  byckr_image_test_detach
  mesail_byckr_image_ready 2> "$work/first.err" &
  first=$!
  mesail_byckr_image_ready 2> "$work/second.err" &
  second=$!
  wait "$first"
  byckr_image_test_expect_status "the first of two gates succeeds" 0 "$?"
  wait "$second"
  byckr_image_test_expect_status "the second of two gates succeeds" 0 "$?"
  byckr_image_test_expect_status "only one of two gates attaches" 1 "$(cat "$work/first.err" "$work/second.err" | grep -c -F '=== byckr image: attaching')"
  byckr_image_test_expect_no_lock "the lock is released after two gates"
}

byckr_image_test_dead_hangar() {
  local work="$1" started finished status
  byckr_image_test_detach
  started="$(date +%s)"
  ( export MESAIL_BYCKR_IMAGE_CHECK_SECONDS=1
    mesail_byckr_image_present() { sleep 5; }
    mesail_byckr_image_ready 2> "$work/dead.err" )
  status=$?
  finished="$(date +%s)"
  byckr_image_test_expect_status "a dead HANGAR fails" 1 "$status"
  byckr_image_test_expect_contains "a dead HANGAR is reported" "did not answer within 1 s" "$work/dead.err"
  byckr_image_test_expect_contains "a dead HANGAR names the fix" "is the HANGAR SSD plugged in?" "$work/dead.err"
  byckr_image_test_expect_at_most "a dead HANGAR does not hold the run" 3 "$((finished - started))"
  byckr_image_test_expect_no_lock "the lock is released after a dead HANGAR"
}

byckr_image_test_attach_read_only() {
  mkdir -p "$(mesail_byckr_image_mount_point)"
  hdiutil attach -quiet -readonly -nobrowse -noautoopen -mountpoint "$(mesail_byckr_image_mount_point)" "$(mesail_byckr_image_file)"
}

byckr_image_test_writable() {
  [ "$(mesail_byckr_image_write_problem)" = none ]
}

byckr_image_test_stops_when_read_only() {
  local work="$1" status
  byckr_image_test_detach
  byckr_image_test_attach_read_only || byckr_image_test_fail "read-only setup" "hdiutil could not attach the test image read-only"
  mesail_byckr_image_ready 2> "$work/read-only.err"
  status=$?
  byckr_image_test_expect_status "a read-only mount stops the gate" 1 "$status"
  byckr_image_test_expect_contains "a read-only mount is reported" "is mounted but cannot be written" "$work/read-only.err"
  byckr_image_test_expect_contains "a read-only mount is not re-attached" "does not re-attach a read-only image" "$work/read-only.err"
  byckr_image_test_expect_status "a read-only mount stays mounted" 0 "$(mesail_byckr_image_mounted; echo $?)"
  byckr_image_test_expect_no_lock "the lock is released after a read-only mount"
}

byckr_image_test_reattaches_after_io_error() {
  local work="$1" status
  byckr_image_test_detach
  mesail_byckr_image_ready 2> /dev/null || byckr_image_test_fail "io-error setup" "the test image could not be attached"
  ( byckr_image_test_real_detach() { hdiutil detach -quiet "$1"; }
    mesail_byckr_image_write_probe() {
      if [ -e "$work/detached" ]; then : > "$1/.probe" && rm -f "$1/.probe"; return; fi
      echo "touch: $1/.probe: Input/output error" > "$2"
      return 1
    }
    mesail_byckr_image_run_detach() { touch "$work/detached" && byckr_image_test_real_detach "$1"; }
    mesail_byckr_image_ready 2> "$work/io-error.err" )
  status=$?
  byckr_image_test_expect_status "an unused image with I/O errors is fixed" 0 "$status"
  byckr_image_test_expect_contains "the re-attach is reported" "gives I/O errors (old file handles) and nothing uses it" "$work/io-error.err"
  byckr_image_test_expect_contains "the image is attached again" "=== byckr image: attaching" "$work/io-error.err"
  byckr_image_test_expect_status "the image is writable after the re-attach" 0 "$(byckr_image_test_writable; echo $?)"
  byckr_image_test_expect_no_lock "the lock is released after the re-attach"
}

byckr_image_test_time_the_user_list() {
  local seconds_file="$1"
  eval "$(declare -f mesail_byckr_image_list_users | sed '1s/^mesail_byckr_image_list_users/byckr_image_test_real_list_users/')"
  mesail_byckr_image_list_users() {
    local began status
    began="$(date +%s)"
    byckr_image_test_real_list_users "$@"
    status=$?
    echo "$(($(date +%s) - began))" > "$byckr_image_test_list_seconds_file"
    return "$status"
  }
  byckr_image_test_list_seconds_file="$seconds_file"
}

byckr_image_test_stops_after_io_error_when_busy() {
  local work="$1" holder status started finished mounted alive listing
  mesail_byckr_image_ready 2> /dev/null || byckr_image_test_fail "busy setup" "the test image could not be attached"
  (cd "$(mesail_byckr_image_mount_point)" && exec sleep 120) &
  holder=$!
  sleep 1
  started="$(date +%s)"
  ( byckr_image_test_time_the_user_list "$work/list-seconds"
    mesail_byckr_image_write_probe() { echo "touch: $1/.probe: Input/output error" > "$2"; return 1; }
    mesail_byckr_image_ready 2> "$work/busy.err" )
  status=$?
  finished="$(date +%s)"
  mounted="$(mesail_byckr_image_mounted; echo $?)"
  alive="$(kill -0 "$holder" 2> /dev/null; echo $?)"
  listing="$(cat "$work/list-seconds" 2> /dev/null || echo 0)"
  kill "$holder" 2> /dev/null
  wait "$holder" 2> /dev/null
  byckr_image_test_expect_status "a busy image with I/O errors stops the gate" 1 "$status"
  byckr_image_test_expect_contains "a busy image with I/O errors is reported" "but is in use" "$work/busy.err"
  byckr_image_test_expect_contains "the process that uses it is listed" "sleep" "$work/busy.err"
  byckr_image_test_expect_status "a busy image is not detached" 0 "$mounted"
  byckr_image_test_expect_status "the gate stops while the image is still in use" 0 "$alive"
  byckr_image_test_expect_at_most "a busy image stops at once (without the $listing s list of open files)" 10 "$((finished - started - listing))"
  byckr_image_test_expect_no_lock "the lock is released after a busy image"
}

byckr_image_test_stops_when_attached_read_only() {
  local work="$1" status
  byckr_image_test_detach
  ( mesail_byckr_image_run_attach() { mkdir -p "$1" && hdiutil attach -quiet -readonly -nobrowse -noautoopen -mountpoint "$1" "$2"; }
    mesail_byckr_image_ready 2> "$work/forced.err" )
  status=$?
  byckr_image_test_expect_status "an attach that stays read-only stops the gate" 1 "$status"
  byckr_image_test_expect_contains "an attach that stays read-only is reported" "is mounted but cannot be written" "$work/forced.err"
  byckr_image_test_expect_no_lock "the lock is released after a read-only attach"
}

byckr_image_test_missing_image_file() {
  local work="$1" status
  ( export MESAIL_BYCKR_IMAGE="$work/no-such.sparsebundle"
    mesail_byckr_image_ready 2> "$work/missing.err" )
  status=$?
  byckr_image_test_expect_status "a missing image file fails" 1 "$status"
  byckr_image_test_expect_contains "a missing image file is named" "no-such.sparsebundle cannot be read" "$work/missing.err"
}

byckr_image_test_cleanup() {
  byckr_image_test_detach
  rm -rf "$1"
}

byckr_image_test_reads_the_byckr_names() {
  ( export MESAIL_BYCKR_IMAGE=/test/image.sparsebundle MESAIL_BYCKR_IMAGE_MOUNT=/test/mount MESAIL_BYCKR_IMAGE_LOCK=/test/lock
    export MESAIL_BYCKR_IMAGE_CHECK_SECONDS=11 MESAIL_BYCKR_IMAGE_ATTACH_SECONDS=22 MESAIL_BYCKR_IMAGE_LOCK_WAIT_SECONDS=33 MESAIL_BYCKR_IMAGE_BUSY_SECONDS=44
    byckr_image_test_expect_equal "the image file comes from MESAIL_BYCKR_IMAGE" /test/image.sparsebundle "$(mesail_byckr_image_file)"
    byckr_image_test_expect_equal "the mount point comes from MESAIL_BYCKR_IMAGE_MOUNT" /test/mount "$(mesail_byckr_image_mount_point)"
    byckr_image_test_expect_equal "the lock comes from MESAIL_BYCKR_IMAGE_LOCK" /test/lock "$(mesail_byckr_image_lock)"
    byckr_image_test_expect_equal "the check time comes from MESAIL_BYCKR_IMAGE_CHECK_SECONDS" 11 "$(mesail_byckr_image_check_seconds)"
    byckr_image_test_expect_equal "the attach time comes from MESAIL_BYCKR_IMAGE_ATTACH_SECONDS" 22 "$(mesail_byckr_image_attach_seconds)"
    byckr_image_test_expect_equal "the lock wait comes from MESAIL_BYCKR_IMAGE_LOCK_WAIT_SECONDS" 33 "$(mesail_byckr_image_lock_wait_seconds)"
    byckr_image_test_expect_equal "the busy time comes from MESAIL_BYCKR_IMAGE_BUSY_SECONDS" 44 "$(mesail_byckr_image_busy_seconds)" )
}

byckr_image_test_main() {
  local work
  byckr_image_test_reads_the_byckr_names || exit 1
  if [ "$(uname -s)" != Darwin ]; then
    echo "skip byckr-image: the disk image checks need hdiutil (macOS only)"
    return 0
  fi
  work="$(mktemp -d)"
  # shellcheck disable=SC2064
  trap "byckr_image_test_cleanup '$work'" EXIT
  export MESAIL_BYCKR_IMAGE="$work/test.sparsebundle" MESAIL_BYCKR_IMAGE_MOUNT="$work/mount" MESAIL_BYCKR_IMAGE_LOCK="$work/locks/byckr-image.lock"
  byckr_image_test_make_image "$MESAIL_BYCKR_IMAGE" || byckr_image_test_fail "setup" "hdiutil could not make $MESAIL_BYCKR_IMAGE"
  byckr_image_test_attaches_when_missing "$work"
  byckr_image_test_keeps_a_mounted_image "$work"
  byckr_image_test_two_gates_at_once "$work"
  byckr_image_test_stops_when_read_only "$work"
  byckr_image_test_reattaches_after_io_error "$work"
  byckr_image_test_stops_after_io_error_when_busy "$work"
  byckr_image_test_stops_when_attached_read_only "$work"
  byckr_image_test_dead_hangar "$work"
  byckr_image_test_missing_image_file "$work"
  echo "byckr-image: all checks passed"
}

byckr_image_test_main
