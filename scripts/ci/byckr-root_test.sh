#!/usr/bin/env bash
set -uo pipefail
# shellcheck source-path=SCRIPTDIR
source "$(cd "$(dirname "$0")" && pwd)/work-folder.sh"

byckr_root_test_folder() {
  cd "$(dirname "$0")" && pwd
}

byckr_root_test_fail() {
  echo "FAIL $1: $2" >&2
  exit 1
}

byckr_root_test_expect_equal() {
  local name="$1" expected="$2" actual="$3"
  if [ "$expected" != "$actual" ]; then byckr_root_test_fail "$name" "expected '$expected', got '$actual'"; fi
  echo "ok   $name"
}

byckr_root_test_expect_contains() {
  local name="$1" text="$2" actual="$3"
  if [[ "$actual" != *"$text"* ]]; then byckr_root_test_fail "$name" "'$text' not in '$actual'"; fi
  echo "ok   $name"
}

byckr_root_test_fake() {
  printf '#!/bin/sh\n%s\n' "$2" > "$1"
  chmod 755 "$1"
}

byckr_root_test_run() {
  local fakes="$1" disk="$2"
  PATH="$fakes:$PATH" "$(byckr_root_test_folder)/byckr-root.sh" "$disk"
}

byckr_root_test_second_disk() {
  local work="$1" answer
  byckr_root_test_fake "$work/mountpoint" 'exit 0'
  answer="$(byckr_root_test_run "$work" /mnt)"
  byckr_root_test_expect_equal "a second disk is accepted" 0 "$?"
  byckr_root_test_expect_equal "the root base is the mount point itself" "MESAIL_BYCKR_ROOT=/mnt" "$answer"
  byckr_root_test_expect_equal "the disk is given to the runner's user" "chown $(id -u):$(id -g) /mnt" "$(cat "$work/sudo.args")"
}

byckr_root_test_no_second_disk() {
  local work="$1" answer
  rm -f "$work/sudo.args"
  byckr_root_test_fake "$work/mountpoint" 'exit 32'
  answer="$(byckr_root_test_run "$work" /mnt 2> "$work/errors")"
  byckr_root_test_expect_equal "no second disk is a failure" 1 "$?"
  byckr_root_test_expect_equal "no root is offered" "" "$answer"
  byckr_root_test_expect_contains "the reason is named" "/mnt is not a mount point" "$(cat "$work/errors")"
  byckr_root_test_expect_equal "nothing is changed" no "$([ -e "$work/sudo.args" ] && echo yes || echo no)"
}

byckr_root_test_workflows_keep_the_check() {
  local workflows
  workflows="$(byckr_root_test_folder)/../../.github/workflows"
  byckr_root_test_expect_equal "no workflow turns off the system-disk check" "" "$(grep -rlE 'allowSystemDisk|allow-system-disk|ALLOW_SYSTEM_DISK' "$workflows")"
  byckr_root_test_expect_contains "the app gates take their byckr root from a second disk" 'scripts/ci/byckr-root.sh /mnt >> "$GITHUB_ENV"' "$(cat "$workflows/ci.yml")"
}

byckr_root_test_main() {
  local work
  work="$(mktemp -d)"
  work_folder_remove_on_exit "$work"
  byckr_root_test_fake "$work/sudo" "echo \"\$@\" > '$work/sudo.args'"
  byckr_root_test_second_disk "$work"
  byckr_root_test_no_second_disk "$work"
  byckr_root_test_workflows_keep_the_check
  echo "byckr-root: all checks passed"
}

byckr_root_test_main
