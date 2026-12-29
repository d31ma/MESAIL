#!/usr/bin/env bash
# shellcheck shell=bash
set -uo pipefail
# shellcheck source-path=SCRIPTDIR
source "$(cd "$(dirname "$0")" && pwd)/work-folder.sh"

pictures_test_git() {
  git -C "$WORK_FOLDER/repo" -c user.name=test -c user.email=test@example.test -c commit.gpgsign=false "$@"
}

pictures_test_fake_tools() {
  mkdir -p "$WORK_FOLDER/bin"
  cat > "$WORK_FOLDER/bin/kwyckr" << 'FAKE'
#!/bin/sh
mkdir -p "$2/dist/web" && cp "$2/client/look" "$2/dist/web/look"
FAKE
  cat > "$WORK_FOLDER/bin/go" << 'FAKE'
#!/bin/sh
look="$(cat "$MESAIL_DIST/look")"
[ "$look" = broken ] && exit 1
[ "$look" = nothing ] && exit 0
echo "$look" > "$MESAIL_PICTURES/$MESAIL_APP-main-$MESAIL_COLOR_SCHEME.png"
FAKE
  chmod +x "$WORK_FOLDER/bin/kwyckr" "$WORK_FOLDER/bin/go"
}

pictures_test_repository() {
  rm -rf "$WORK_FOLDER/repo" "$WORK_FOLDER/out"
  mkdir -p "$WORK_FOLDER/repo/apps/web/client" "$WORK_FOLDER/repo/tests/responsive" "$WORK_FOLDER/repo/scripts/ci"
  cp "$(cd "$(dirname "$0")" && pwd)/pictures.sh" "$WORK_FOLDER/repo/scripts/ci/pictures.sh"
  echo blue > "$WORK_FOLDER/repo/apps/web/client/look"
  echo 'dist/' > "$WORK_FOLDER/repo/.gitignore"
  touch "$WORK_FOLDER/repo/tests/responsive/go.mod"
  git init -q "$WORK_FOLDER/repo"
  pictures_test_git add -A
  pictures_test_git commit -q -m base
  pictures_test_git branch base
}

pictures_test_run() {
  local app="$WORK_FOLDER/repo/apps/web"
  "$WORK_FOLDER/bin/kwyckr" bundle "$app"
  env -u CI -u MESAIL_LOOK_CHANGED PATH="$WORK_FOLDER/bin:$PATH" MESAIL_GATES_BASE=base "$@" \
    bash "$WORK_FOLDER/repo/scripts/ci/pictures.sh" "$app" "$WORK_FOLDER/out" > "$WORK_FOLDER/output" 2>&1
}

pictures_test_expect() {
  local name="$1" wanted_code="$2" wanted_line="$3" code="$4"
  if [ "$code" = "$wanted_code" ] && grep -q -F -- "$wanted_line" "$WORK_FOLDER/output"; then
    echo "ok   $name"
    return
  fi
  echo "FAIL $name: rc=$code, wanted $wanted_code and '$wanted_line'" >&2
  cat "$WORK_FOLDER/output" >&2
  echo "$name" >> "$WORK_FOLDER/failures"
}

pictures_test_case() {
  local name="$1" look="$2" wanted_code="$3" wanted_line="$4"
  shift 4
  pictures_test_repository
  echo "$look" > "$WORK_FOLDER/repo/apps/web/client/look"
  pictures_test_run "$@"
  pictures_test_expect "$name" "$wanted_code" "$wanted_line" "$?"
}

pictures_test_same_pictures_of_a_changed_app() {
  pictures_test_repository
  touch "$WORK_FOLDER/repo/apps/web/client/new-file"
  pictures_test_run
  pictures_test_expect "a changed app with the same look passes" 0 "pictures: the same as the base" "$?"
}

pictures_test_main() {
  work_folder_remove_on_exit "$(mktemp -d)"
  pictures_test_fake_tools
  pictures_test_case "an unchanged app has nothing to compare" blue 0 "pictures: apps/web is unchanged"
  pictures_test_case "a changed look fails" red 1 "pictures: changed web-main-light.png"
  pictures_test_case "a wanted change passes and is still listed" red 0 "pictures: changed web-main-dark.png" MESAIL_LOOK_CHANGED=1
  pictures_test_case "a failing picture check fails, wanted or not" broken 1 "pictures: the check failed" MESAIL_LOOK_CHANGED=1
  pictures_test_case "a check that takes no picture fails" nothing 1 "pictures: the check failed" MESAIL_LOOK_CHANGED=1
  pictures_test_case "no base commit fails" red 1 "pictures: NOT COMPARED" MESAIL_GATES_BASE=missing
  pictures_test_case "no base commit passes in CI" red 0 "pictures: NOT COMPARED" MESAIL_GATES_BASE=missing CI=true
  pictures_test_same_pictures_of_a_changed_app
  [ ! -s "$WORK_FOLDER/failures" ]
}

pictures_test_main
