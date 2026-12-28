#!/usr/bin/env bash
# shellcheck shell=bash
set -uo pipefail
# shellcheck source-path=SCRIPTDIR
source "$(cd "$(dirname "$0")/../ci" && pwd)/work-folder.sh"

release_version_test_root() {
  cd "$(dirname "$0")/../.." && pwd
}

release_version_test_rule() {
  echo "$(release_version_test_root)/scripts/release/release-version.mjs"
}

release_version_test_fail() {
  echo "FAIL $1: $2" >&2
  exit 1
}

release_version_test_expect_equal() {
  local name="$1" expected="$2" actual="$3"
  if [ "$expected" != "$actual" ]; then release_version_test_fail "$name" "expected '$expected', got '$actual'"; fi
  echo "ok   $name"
}

release_version_test_copy_is_unchanged() {
  release_version_test_expect_equal "release-version.mjs is the unchanged YCKR copy" db040a86f272b6d980614b4314ddea110c8674347faf5f5d05c83ee25cb2780f "$(tool_lock_sha256 "$(release_version_test_rule)")"
}

release_version_test_fixtures() {
  cat <<'DATES'
2026-12-20 26.12.03.07 26.12.307
2026-12-21 26.12.04.01 26.12.401
2026-11-01 26.11.01.07 26.11.107
2026-11-02 26.11.02.01 26.11.201
2026-11-29 26.11.05.07 26.11.507
2026-11-30 26.11.06.01 26.11.601
2026-08-31 26.08.06.01 26.8.601
2026-12-31 26.12.05.04 26.12.504
2027-01-01 27.01.01.05 27.1.105
2027-01-04 27.01.02.01 27.1.201
DATES
}

release_version_test_dates() {
  local day four three
  while read -r day four three; do
    release_version_test_expect_equal "$day is $four" "$four" "$(node "$(release_version_test_rule)" from-date "$day" 2>&1)"
    release_version_test_expect_equal "$four is $three in a package file" "$three" "$(node "$(release_version_test_rule)" three-part "$four" 2>&1)"
  done < <(release_version_test_fixtures)
}

release_version_test_sorted() {
  RULE="$(release_version_test_rule)" node --input-type=module -e 'const { ReleaseVersion } = await import(process.env.RULE); console.log(process.argv.slice(1).sort((left, right) => ReleaseVersion.compare(ReleaseVersion.parse(left), ReleaseVersion.parse(right))).join(" "))' "$@" 2>&1
}

release_version_test_order_is_by_date() {
  release_version_test_expect_equal "old and new forms sort by date, the suffix after the plain day" "26.46.02 26.12.03.07 26.12.03.07-1 26.12.04.01" "$(release_version_test_sorted 26.12.04.01 26.12.03.07-1 26.12.03.07 26.46.02)"
}

release_version_test_workflow_step() {
  awk '/id: calver/ { found = 1; next } found && /run: \|/ { inside = 1; next } inside && !/^          / { exit } inside { print substr($0, 11) }' "$(release_version_test_root)/.github/workflows/release.yml"
}

release_version_test_fake_date() {
  printf '#!/bin/sh\n[ "$*" = "-u +%%F" ] && { echo 2026-12-20; exit 0; }\necho 26.51.7\n' > "$1/date"
  chmod 755 "$1/date"
}

release_version_test_workflow_computes_the_version() {
  local work output root step
  root="$(release_version_test_root)"
  step="$(release_version_test_workflow_step)"
  work="$(mktemp -d)"
  work_folder_remove_on_exit "$work"
  release_version_test_fake_date "$work"
  output="$(cd "$root" && PATH="$work:$PATH" GITHUB_OUTPUT="$work/output" bash -eo pipefail -c "$step" 2>&1)"
  release_version_test_expect_equal "release.yml writes the version of the UTC date" "version=26.12.03.07" "$(cat "$work/output" 2> /dev/null)"
  release_version_test_expect_equal "release.yml prints the version" "CalVer: 26.12.03.07" "$output"
}

release_version_test_main() {
  # shellcheck source=../ci/tool-lock.sh
  source "$(release_version_test_root)/scripts/ci/tool-lock.sh"
  release_version_test_copy_is_unchanged
  release_version_test_dates
  release_version_test_order_is_by_date
  release_version_test_workflow_computes_the_version
  echo "release-version: all checks passed"
}

release_version_test_main
