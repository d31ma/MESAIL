#!/usr/bin/env bash
# shellcheck shell=bash
set -uo pipefail
# shellcheck source-path=SCRIPTDIR
source "$(cd "$(dirname "$0")" && pwd)/tool-lock.sh"
# shellcheck source-path=SCRIPTDIR
source "$(cd "$(dirname "$0")" && pwd)/work-folder.sh"

runner_lock_test_root() {
  cd "$(dirname "$0")/../.." && pwd
}

runner_lock_test_fail() {
  echo "FAIL $1: $2" >&2
  exit 1
}

runner_lock_test_expect_equal() {
  local name="$1" expected="$2" actual="$3"
  if [ "$expected" != "$actual" ]; then runner_lock_test_fail "$name" "expected '$expected', got '$actual'"; fi
  echo "ok   $name"
}

runner_lock_test_platform() {
  case "$1" in
    ubuntu-24.04) echo linux-x64 ;;
    ubuntu-24.04-arm) echo linux-arm64 ;;
  esac
}

runner_lock_test_install_steps() {
  awk '
    /^jobs:/ { in_jobs = 1; next }
    /^[^ ]/ { in_jobs = 0 }
    in_jobs && /^  [A-Za-z0-9_-]+:/ { job = $1; sub(/:$/, "", job); runner = "not-named" }
    in_jobs && /^    runs-on:/ { runner = $2 }
    in_jobs && /scripts\/ci\/install-tools\.sh/ {
      first = NF + 1
      for (i = 1; i <= NF; i++) if ($i ~ /scripts\/ci\/install-tools\.sh$/) first = i + 2
      tools = ""
      for (i = first; i <= NF; i++) tools = tools " " $i
      print job, runner (tools == "" ? " no-tool-named" : tools)
    }
  ' "$1"
}

runner_lock_test_has_line() {
  local lock="$1" tool="$2" platform="$3"
  (
    tool_lock_file() { echo "$lock"; }
    tool_lock_entry "$tool" "$platform"
  ) > /dev/null 2>&1
}

runner_lock_test_tools_without_line() {
  local lock="$1" platform="$2" tool
  shift 2
  for tool in "$@"; do
    runner_lock_test_has_line "$lock" "$tool" "$platform" || printf ' %s' "$tool"
  done
}

runner_lock_test_tools_fault() {
  local lock="$1" job="$2" platform="$3" missing
  shift 3
  missing="$(runner_lock_test_tools_without_line "$lock" "$platform" "$@")"
  [ -z "$missing" ] || echo "job $job: tools.lock has no $platform line for:$missing"
}

runner_lock_test_step_fault() {
  local lock="$1" job="$2" runner="$3" platform
  shift 3
  platform="$(runner_lock_test_platform "$runner")"
  [ -n "$platform" ] || { echo "job $job: no platform is known for the runner $runner"; return; }
  runner_lock_test_tools_fault "$lock" "$job" "$platform" "$@"
}

runner_lock_test_faults() {
  local lock="$1" workflow="$2" job runner tools
  while read -r job runner tools; do
    # shellcheck disable=SC2086
    runner_lock_test_step_fault "$lock" "$job" "$runner" $tools
  done < <(runner_lock_test_install_steps "$workflow")
}

runner_lock_test_workflows() {
  find "$(runner_lock_test_root)/.github/workflows" -type f \( -name '*.yml' -o -name '*.yaml' \) | sort
}

runner_lock_test_fixture_lock() {
  printf '%s\n' \
    "kyckr 1.0.0 linux-arm64 https://github.com/d31ma/KYCKR/releases/download/v1.0.0/kyckr-linux-arm64 - -" \
    "bun 1.0.0 linux-x64 https://example.invalid/bun-linux-x64.zip - -" > "$1/tools.lock"
}

runner_lock_test_fixture_workflow() {
  local file="$1" runner="$2" tools="$3"
  printf 'jobs:\n  shared:\n    runs-on: %s\n    steps:\n      - run: scripts/ci/install-tools.sh "$RUNNER_TEMP/tools" %s\n' "$runner" "$tools" > "$file"
}

runner_lock_test_case() {
  local work="$1" runner="$2" tools="$3" expected="$4"
  runner_lock_test_fixture_workflow "$work/ci.yml" "$runner" "$tools"
  runner_lock_test_expect_equal "'$tools' on $runner" "$expected" "$(runner_lock_test_faults "$work/tools.lock" "$work/ci.yml")"
}

runner_lock_test_judges_a_runner() {
  local work="$1"
  runner_lock_test_fixture_lock "$work"
  runner_lock_test_case "$work" ubuntu-24.04-arm kyckr ""
  runner_lock_test_case "$work" ubuntu-24.04 bun ""
  runner_lock_test_case "$work" ubuntu-24.04 kyckr "job shared: tools.lock has no linux-x64 line for: kyckr"
  runner_lock_test_case "$work" ubuntu-24.04-arm bun "job shared: tools.lock has no linux-arm64 line for: bun"
  runner_lock_test_case "$work" ubuntu-24.04-arm "kyckr bun" "job shared: tools.lock has no linux-arm64 line for: bun"
  runner_lock_test_case "$work" ubuntu-22.04 kyckr "job shared: no platform is known for the runner ubuntu-22.04"
  runner_lock_test_case "$work" ubuntu-24.04 "" "job shared: tools.lock has no linux-x64 line for: no-tool-named"
}

runner_lock_test_mentions() {
  local workflow
  while read -r workflow; do
    grep -F 'install-tools.sh' "$workflow"
  done < <(runner_lock_test_workflows) | wc -l | tr -d ' '
}

runner_lock_test_steps_read() {
  local workflow
  while read -r workflow; do
    runner_lock_test_install_steps "$workflow"
  done < <(runner_lock_test_workflows) | wc -l | tr -d ' '
}

runner_lock_test_reads_every_install_step() {
  local mentions
  mentions="$(runner_lock_test_mentions)"
  runner_lock_test_expect_equal "the workflows install tools" yes "$([ "$mentions" -gt 0 ] && echo yes || echo no)"
  runner_lock_test_expect_equal "every install step of the workflows is read" "$mentions" "$(runner_lock_test_steps_read)"
}

runner_lock_test_repository_agrees() {
  local workflow
  while read -r workflow; do
    runner_lock_test_expect_equal "each runner of ${workflow##*/} has its tools in the lock" "" "$(runner_lock_test_faults "$(tool_lock_file)" "$workflow")"
  done < <(runner_lock_test_workflows)
}

runner_lock_test_runs_in_the_gates() {
  runner_lock_test_expect_equal "gates.sh runs this test" 1 "$(grep -c -F '"$root/scripts/ci/runner-lock_test.sh"' "$(runner_lock_test_root)/scripts/gates.sh")"
}

runner_lock_test_main() {
  local work
  work="$(mktemp -d "${TMPDIR:-/tmp}/runner-lock-test.XXXXXX")"
  work_folder_remove_on_exit "$work"
  runner_lock_test_judges_a_runner "$work"
  runner_lock_test_reads_every_install_step
  runner_lock_test_repository_agrees
  runner_lock_test_runs_in_the_gates
  echo "runner-lock: all checks passed"
}

runner_lock_test_main
