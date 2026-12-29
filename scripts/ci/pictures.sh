#!/usr/bin/env bash
# shellcheck shell=bash
set -uo pipefail

repository_root() {
  cd "$(dirname "$0")/../.." && pwd
}

take_pictures() {
  local root="$1" name="$2" dist="$3" folder="$4" scheme
  mkdir -p "$folder"
  for scheme in light dark; do
    (cd "$root/tests/responsive" && MESAIL_PICTURES="$folder" MESAIL_APP="$name" MESAIL_COLOR_SCHEME="$scheme" \
      MESAIL_DIST="$dist" go test -tags responsive -count=1 -run '^TestPictures$' .) || return 1
  done
  [ -n "$(ls "$folder")" ]
}

base_commit() {
  git -C "$1" merge-base "${MESAIL_GATES_BASE:-origin/develop}" HEAD 2>/dev/null
}

not_compared() {
  echo "pictures: NOT COMPARED, this checkout has no base commit (MESAIL_GATES_BASE names one)"
  [ -n "${CI:-}" ]
}

app_unchanged() {
  local root="$1" base="$2" name="$3"
  git -C "$root" diff --quiet "$base" -- "apps/$name" &&
    [ -z "$(git -C "$root" ls-files --others --exclude-standard -- "apps/$name")" ]
}

take_base_pictures() {
  local root="$1" base="$2" name="$3" folder="$4" tree
  tree="$(mktemp -d)"
  trap "rm -rf '$tree'" EXIT
  mkdir -p "$folder"
  git -C "$root" archive "$base" "apps/$name" | tar -x -C "$tree" || return 1
  kwyckr bundle "$tree/apps/$name" --target web || return 1
  take_pictures "$root" "$name" "$tree/apps/$name/dist/web" "$folder"
}

changed_pictures() {
  local before="$1" after="$2" picture
  for picture in $( (ls "$before" && ls "$after") | sort -u); do
    cmp -s "$before/$picture" "$after/$picture" || echo "$picture"
  done
}

judge_pictures() {
  local before="$1" after="$2" changed
  changed="$(changed_pictures "$before" "$after")"
  [ -n "$changed" ] || { echo "pictures: the same as the base"; return 0; }
  echo "$changed" | sed 's/^/pictures: changed /'
  echo "pictures: compare $before with $after"
  [ -z "${MESAIL_LOOK_CHANGED:-}" ] || { echo "pictures: accepted by --look-changed"; return 0; }
  echo "pictures: if this new look is wanted, run the gates again with --look-changed"
  return 1
}

compare_with_base() {
  local root="$1" name="$2" out="$3" base
  base="$(base_commit "$root")" || { not_compared; return; }
  app_unchanged "$root" "$base" "$name" && { echo "pictures: apps/$name is unchanged, nothing to compare"; return 0; }
  take_base_pictures "$root" "$base" "$name" "$out/before" || echo "pictures: the base could not be pictured in full"
  judge_pictures "$out/before" "$out/after"
}

main() {
  local app="${1:?usage: pictures.sh <app folder> <pictures folder>}" out="${2:?usage: pictures.sh <app folder> <pictures folder>}"
  local root name
  root="$(repository_root)"
  name="$(basename "$app")"
  rm -rf "$out/before" "$out/after"
  take_pictures "$root" "$name" "$app/dist/web" "$out/after" || { echo "pictures: the check failed"; return 1; }
  compare_with_base "$root" "$name" "$out"
}

main "$@"
