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

byckr_root_test_run() {
  local checkout="$1" script
  shift
  script="$(byckr_root_test_folder)/byckr-root.sh"
  (cd "$checkout" && env -u GITHUB_ACTIONS -u RUNNER_ENVIRONMENT -u ACT "$@" "$script" "$checkout/roots")
}

byckr_root_test_github_machine() {
  local checkout="$1/github" answer
  mkdir -p "$checkout"
  answer="$(byckr_root_test_run "$checkout" GITHUB_ACTIONS=true RUNNER_ENVIRONMENT=github-hosted)"
  byckr_root_test_expect_equal "GitHub's temporary machine is accepted" 0 "$?"
  byckr_root_test_expect_equal "the roots go to the folder given" "MESAIL_BYCKR_ROOT=$checkout/roots" "$answer"
  byckr_root_test_expect_equal "byckr's official switch is set in the folder the gates run from" '{ "byckr": { "allowSystemDisk": true } }' "$(cat "$checkout/application.json")"
}

byckr_root_test_other_machine() {
  local checkout="$1" name="$2" answer
  shift 2
  mkdir -p "$checkout"
  answer="$(byckr_root_test_run "$checkout" "$@" 2> "$checkout/errors")"
  byckr_root_test_expect_equal "$name is refused" 1 "$?"
  byckr_root_test_expect_equal "$name gets no root" "" "$answer"
  byckr_root_test_expect_equal "$name gets no switch" no "$([ -e "$checkout/application.json" ] && echo yes || echo no)"
  byckr_root_test_expect_contains "$name is told why" "not one of GitHub's temporary machines" "$(cat "$checkout/errors")"
}

byckr_root_test_other_machines() {
  local work="$1"
  byckr_root_test_other_machine "$work/developer" "a developer's machine"
  byckr_root_test_other_machine "$work/self-hosted" "a self-hosted runner" GITHUB_ACTIONS=true RUNNER_ENVIRONMENT=self-hosted
  byckr_root_test_other_machine "$work/act" "a run under act" GITHUB_ACTIONS=true RUNNER_ENVIRONMENT=github-hosted ACT=true
  byckr_root_test_other_machine "$work/outside-actions" "a shell that names only the runner kind" RUNNER_ENVIRONMENT=github-hosted
}

byckr_root_test_keeps_a_settings_file() {
  local checkout="$1/kept"
  mkdir -p "$checkout"
  echo '{}' > "$checkout/application.json"
  byckr_root_test_run "$checkout" GITHUB_ACTIONS=true RUNNER_ENVIRONMENT=github-hosted > /dev/null 2>&1
  byckr_root_test_expect_equal "a settings file that is already there stops the step" 1 "$?"
  byckr_root_test_expect_equal "and it is not replaced" '{}' "$(cat "$checkout/application.json")"
}

byckr_root_test_switch_is_in_one_place() {
  local root places
  root="$(byckr_root_test_folder)/../.."
  places="$(git -C "$root" grep -l -E 'allowSystemDisk|allow-system-disk|ALLOW_SYSTEM_DISK' -- . ':!*.md' ':!*_test.sh' ':!*_test.go')"
  byckr_root_test_expect_equal "outside the tests, only the GitHub machine step turns byckr's disk check off" "scripts/ci/byckr-root.sh" "$places"
}

byckr_root_test_workflow_skips_act() {
  local step
  step="$(grep -B 1 -F 'scripts/ci/byckr-root.sh "$RUNNER_TEMP/byckr" >> "$GITHUB_ENV"' "$(byckr_root_test_folder)/../../.github/workflows/ci.yml")"
  byckr_root_test_expect_contains "the app gates set the switch, and not under act" 'if: ${{ !env.ACT }}' "$step"
}

# shellcheck disable=SC2016
byckr_root_test_workflow_act_folder() {
  local step
  step="$(grep -A 1 -F 'if: ${{ env.ACT }}' "$(byckr_root_test_folder)/../../.github/workflows/ci.yml")"
  byckr_root_test_expect_contains "under act the byckr roots are in a byckr folder" 'echo "MESAIL_BYCKR_ROOT=$RUNNER_TEMP/byckr" >> "$GITHUB_ENV"' "$step"
}

byckr_root_test_main() {
  local work
  work="$(mktemp -d)"
  work_folder_remove_on_exit "$work"
  byckr_root_test_github_machine "$work"
  byckr_root_test_other_machines "$work"
  byckr_root_test_keeps_a_settings_file "$work"
  byckr_root_test_switch_is_in_one_place
  byckr_root_test_workflow_skips_act
  byckr_root_test_workflow_act_folder
  echo "byckr-root: all checks passed"
}

byckr_root_test_main
