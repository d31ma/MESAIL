#!/usr/bin/env bash
# shellcheck disable=SC2329
set -uo pipefail

usage() {
  cat << 'TEXT'
Usage: scripts/int/run.sh [options]

One integration run (MSL-INT): Mesail at one commit against given builds of KWYCKR (kwyckr), KYCKR (kyckr),
BYCKR (byckr, the storage program once called FYLO) and DuVay, without changing Mesail's pins. With no options it runs the pins.
It makes its own detached worktree of the Mesail commit, re-vendors DuVay there,
runs the steps, writes summary.md and removes the worktree.

Builds (each binary is checked by its SHA-256 before use; give a file and its hash together):
  --kwyckr <file> --kwyckr-sha256 <hex>           macOS arm64 kwyckr for the native gates and bundles
  --kwyckr-linux <file> --kwyckr-linux-sha256 <hex>  linux arm64 kwyckr for the Floci images
  --kyckr <file> --kyckr-sha256 <hex>             macOS arm64 kyckr for the native gates
  --kyckr-linux <file> --kyckr-linux-sha256 <hex> linux arm64 kyckr for the Floci images
  --byckr <file> --byckr-sha256 <hex>             macOS arm64 byckr for the native gates
  --byckr-linux <file> --byckr-linux-sha256 <hex> linux arm64 byckr for the Floci images
  --kwyckr-commit <sha>    the commit the kwyckr files were built from (for the summary)
  --kyckr-commit <sha>     the commit the kyckr files were built from (for the summary)
  --byckr-commit <sha>     the BYCKR commit the byckr files were built from (for the summary)
  --duvay <sha>            DuVay commit (40 characters) to vendor instead of the pin
Run:
  --mesail <ref>           Mesail commit or branch (default origin/develop, after a fetch)
  --steps <list>           comma list of native, a11y, menus, floci, k3s (default: the first four; k3s only when named)
  --native-apps <list>     native step runs only these apps (gates.sh --apps-only --app <app> each),
                           for a short smoke run, e.g. the apps that use FYLO
  --floci-tests <regex>    floci step runs only the blackbox tests matching it (MESAIL_TEST_RUN)
  --keep-worktree          keep the worktree (for debugging)
  --quick                  leave the slow blackbox tests off (by default the floci step sets
                           MESAIL_PASSKEY_EXPIRY_TEST=1 and MESAIL_K3_MEMBERS=200, as a release-green run needs)
  --keep-stack             leave the Floci stack running and keep its :int-<run> images, for the next
                           tester on the dev host (who stops the stack); remove the images later with
                           eval "$(mesail-devhost env)"; docker rmi $(docker images -q --filter reference='*:int-<run>')

A released binary is passed like any other build: download the release asset, take its hash
from the release's checksum file, and give both (for example --byckr-linux <file> --byckr-linux-sha256 <hex>).

Steps:
  native  scripts/gates.sh --all (mac-heavy --needs-screen)
  a11y    tests/responsive for web and web-admin, MESAIL_COLOR_SCHEME light and dark
  menus   the w-menu tests (MESAIL_MENU_TESTS=1) for web and web-admin, light and dark
  floci   scripts/int/floci.sh on the running Mesail dev host (ask mesail-devhost for the slot first):
          build images tagged :int-<run>, up, deploy, seed, blackbox tests, then only
          `docker compose stop` (never down.sh: no container, network or volume is removed);
          the :int-<run> images are removed after

  k3s     scripts/k3s/test.sh: the blackbox flows against the router on the K3s dev node (ADR 0014), through a
          localhost-only forward; never part of the default steps

Logs and summary: ~/Library/Logs/local/MESAIL/int/<run>/ (summary.md, steps.tsv, one log per step)
Worktree: ~/Developer/AnvilTargets/work/MESAIL/<run> from ~/Developer/AnvilTargets/git/MESAIL
Exit code: 0 when every step passed.
TEXT
  exit 2
}

shared_clone() {
  echo "${MESAIL_INT_CLONE:-$HOME/Developer/AnvilTargets/git/MESAIL}"
}

worktree_base() {
  echo "${MESAIL_INT_WORK:-$HOME/Developer/AnvilTargets/work/MESAIL}"
}

log_base() {
  echo "${MESAIL_INT_LOGS:-$HOME/Library/Logs/local/MESAIL/int}"
}

all_steps() {
  echo "native,a11y,menus,floci"
}

client_apps() {
  echo "web web-admin"
}

color_schemes() {
  echo "light dark"
}

fail() {
  echo "int: $1" >&2
  exit 1
}

sha256_of() {
  shasum -a 256 "$1" | awk '{ print $1 }'
}

option_value() {
  [ "$#" -ge 2 ] || fail "$1 needs a value"
  echo "$2"
}

parse_arguments() {
  RUN_STEPS="$(all_steps)"
  MESAIL_REF=origin/develop
  KEEP_WORKTREE=0
  KEEP_STACK=0
  QUICK=0
  while [ "$#" -gt 0 ]; do
    case "$1" in
      --kwyckr) KWYCKR_MAC="$(option_value "$@")"; shift 2 ;;
      --kwyckr-sha256) KWYCKR_MAC_SHA256="$(option_value "$@")"; shift 2 ;;
      --kwyckr-linux) KWYCKR_LINUX="$(option_value "$@")"; shift 2 ;;
      --kwyckr-linux-sha256) KWYCKR_LINUX_SHA256="$(option_value "$@")"; shift 2 ;;
      --kyckr) KYCKR_MAC="$(option_value "$@")"; shift 2 ;;
      --kyckr-sha256) KYCKR_MAC_SHA256="$(option_value "$@")"; shift 2 ;;
      --kyckr-linux) KYCKR_LINUX="$(option_value "$@")"; shift 2 ;;
      --kyckr-linux-sha256) KYCKR_LINUX_SHA256="$(option_value "$@")"; shift 2 ;;
      --byckr) BYCKR_MAC="$(option_value "$@")"; shift 2 ;;
      --byckr-sha256) BYCKR_MAC_SHA256="$(option_value "$@")"; shift 2 ;;
      --byckr-linux) BYCKR_LINUX="$(option_value "$@")"; shift 2 ;;
      --byckr-linux-sha256) BYCKR_LINUX_SHA256="$(option_value "$@")"; shift 2 ;;
      --kwyckr-commit) KWYCKR_COMMIT="$(option_value "$@")"; shift 2 ;;
      --kyckr-commit) KYCKR_COMMIT="$(option_value "$@")"; shift 2 ;;
      --byckr-commit) BYCKR_COMMIT="$(option_value "$@")"; shift 2 ;;
      --duvay) DUVAY_COMMIT="$(option_value "$@")"; shift 2 ;;
      --mesail) MESAIL_REF="$(option_value "$@")"; shift 2 ;;
      --steps) RUN_STEPS="$(option_value "$@")"; shift 2 ;;
      --native-apps) NATIVE_APPS="$(option_value "$@")"; shift 2 ;;
      --floci-tests) FLOCI_TESTS="$(option_value "$@")"; shift 2 ;;
      --keep-worktree) KEEP_WORKTREE=1; shift ;;
      --keep-stack) KEEP_STACK=1; shift ;;
      --quick) QUICK=1; shift ;;
      -h | --help) usage ;;
      *) fail "unknown option $1 (see --help)" ;;
    esac
  done
}

paired() {
  local name="$1" file="$2" hash="$3"
  [ -z "$file$hash" ] && return 0
  [ -n "$file" ] && [ -n "$hash" ] || fail "--$name and --$name-sha256 go together"
  [[ "$hash" =~ ^[0-9a-f]{64}$ ]] || fail "--$name-sha256 must be 64 lowercase hex characters"
  [ -f "$file" ] || fail "--$name: no file $file"
}

check_arguments() {
  paired kwyckr "${KWYCKR_MAC:-}" "${KWYCKR_MAC_SHA256:-}"
  paired kwyckr-linux "${KWYCKR_LINUX:-}" "${KWYCKR_LINUX_SHA256:-}"
  paired kyckr "${KYCKR_MAC:-}" "${KYCKR_MAC_SHA256:-}"
  paired kyckr-linux "${KYCKR_LINUX:-}" "${KYCKR_LINUX_SHA256:-}"
  paired byckr "${BYCKR_MAC:-}" "${BYCKR_MAC_SHA256:-}"
  paired byckr-linux "${BYCKR_LINUX:-}" "${BYCKR_LINUX_SHA256:-}"
  [ -z "${DUVAY_COMMIT:-}" ] || [[ "$DUVAY_COMMIT" =~ ^[0-9a-f]{40}$ ]] || fail "--duvay must be a full 40-character commit SHA"
  [ -z "${NATIVE_APPS:-}" ] || [[ "$NATIVE_APPS" =~ ^[a-z0-9-]+(,[a-z0-9-]+)*$ ]] || fail "--native-apps takes a comma list of app names"
  [[ "$RUN_STEPS" =~ ^(native|a11y|menus|floci|k3s)(,(native|a11y|menus|floci|k3s))*$ ]] || fail "--steps takes native, a11y, menus, floci, k3s"
}

wanted_step() {
  case ",$RUN_STEPS," in
    *",$1,"*) return 0 ;;
  esac
  return 1
}

start_run() {
  RUN_ID="int-$(date +%Y%m%d-%H%M%S)"
  RUN_LOGS="$(log_base)/$RUN_ID"
  WORKTREE="$(worktree_base)/$RUN_ID"
  STEPS_FILE="$RUN_LOGS/steps.tsv"
  mkdir -p "$RUN_LOGS" || fail "cannot make $RUN_LOGS"
  : > "$STEPS_FILE"
  echo "$$" > "$RUN_LOGS/run.pid"
  echo "=== run $RUN_ID: logs in $RUN_LOGS"
}

machine_state() {
  echo "- free disk: internal $(df -h ~ | awk 'NR == 2 { print $4 }'), ANVIL $(df -h "$(worktree_base)" | awk 'NR == 2 { print $4 }'), HANGAR $(df -h /Volumes/HANGAR 2> /dev/null | awk 'NR == 2 { print $4 }')"
  echo "- memory: $(memory_pressure 2> /dev/null | grep -i 'free percentage' | sed 's/^ *//'), swap $(sysctl -n vm.swapusage | awk '{ print $6 " of " $3 }'), load $(sysctl -n vm.loadavg | awk '{ print $2 }')"
}

record_step() {
  local name="$1" code="$2" seconds="$3" log="$4" command="$5"
  printf '%s\t%s\t%s\t%s\t%s\n' "$name" "$code" "$seconds" "$log" "$command" >> "$STEPS_FILE"
}

run_step() {
  local name="$1" command="$2" log="$RUN_LOGS/$1.log" started code
  shift 2
  started="$(date +%s)"
  echo "=== $name $(date +%H:%M:%S) (log $log)"
  ("$@") > "$log" 2>&1
  code=$?
  echo "=== $name rc=$code"
  record_step "$name" "$code" "$(($(date +%s) - started))" "$log" "$command"
  return "$code"
}

verified_copy() {
  local file="$1" hash="$2" target="$3" found
  found="$(sha256_of "$file")"
  [ "$found" = "$hash" ] || { echo "checksum mismatch for $file: expected $hash, found $found"; return 1; }
  mkdir -p "$(dirname "$target")" && cp "$file" "$target" && chmod 755 "$target" && echo "$target: sha256 $found ok"
}

mac_version() {
  "$1" --version
}

verify_builds() {
  local tools="$RUN_LOGS/tools" status=0
  if [ -n "${KWYCKR_MAC:-}" ]; then verified_copy "$KWYCKR_MAC" "$KWYCKR_MAC_SHA256" "$tools/macos/kwyckr" && mac_version "$tools/macos/kwyckr" || status=1; fi
  if [ -n "${KYCKR_MAC:-}" ]; then verified_copy "$KYCKR_MAC" "$KYCKR_MAC_SHA256" "$tools/macos/kyckr" && mac_version "$tools/macos/kyckr" || status=1; fi
  if [ -n "${BYCKR_MAC:-}" ]; then verified_copy "$BYCKR_MAC" "$BYCKR_MAC_SHA256" "$tools/macos/byckr" && mac_version "$tools/macos/byckr" || status=1; fi
  if [ -n "${KWYCKR_LINUX:-}" ]; then verified_copy "$KWYCKR_LINUX" "$KWYCKR_LINUX_SHA256" "$tools/linux/kwyckr-linux-arm64" || status=1; fi
  if [ -n "${KYCKR_LINUX:-}" ]; then verified_copy "$KYCKR_LINUX" "$KYCKR_LINUX_SHA256" "$tools/linux/kyckr-linux-arm64" || status=1; fi
  if [ -n "${BYCKR_LINUX:-}" ]; then verified_copy "$BYCKR_LINUX" "$BYCKR_LINUX_SHA256" "$tools/linux/byckr-linux-arm64" || status=1; fi
  return "$status"
}

run_alive() {
  local pid
  pid="$(cat "$(log_base)/$1/run.pid" 2> /dev/null)"
  [ -n "$pid" ] && kill -0 "$pid" 2> /dev/null
}

remove_stale_worktree() {
  local folder="$1" name
  name="$(basename "$folder")"
  run_alive "$name" && return 0
  git -C "$(shared_clone)" worktree remove --force "$folder" && echo "removed the worktree of the ended run $name"
}

remove_stale_worktrees() {
  local folder
  for folder in "$(worktree_base)"/int-20*; do
    [ -d "$folder" ] || continue
    remove_stale_worktree "$folder" || return 1
  done
}

make_worktree() {
  remove_stale_worktrees || return 1
  local clone commit
  clone="$(shared_clone)"
  git -C "$clone" fetch --prune origin || return 1
  commit="$(git -C "$clone" rev-parse --verify "$MESAIL_REF^{commit}")" || return 1
  git -C "$clone" worktree add --detach "$WORKTREE" "$commit" || return 1
  echo "worktree $WORKTREE at $commit"
}

manifest_file() {
  echo "$WORKTREE/apps/$1/client/manifest.json"
}

set_manifest_hashes() {
  local app="$1" folder script_sha style_sha manifest
  folder="$WORKTREE/apps/$app/client/shared/vendor/duvay"
  script_sha="$(sha256_of "$folder/duvay-mesail.js")"
  style_sha="$(sha256_of "$folder/duvay-mesail.css")"
  manifest="$(manifest_file "$app")"
  jq --arg script "$script_sha" --arg style "$style_sha" \
    '.tac.scriptSources["/shared/vendor/duvay/duvay-mesail.js"].sha256 = $script
     | .tac.styleSources["/shared/vendor/duvay/duvay-mesail.css"].sha256 = $style' "$manifest" > "$manifest.new" &&
    mv "$manifest.new" "$manifest" && echo "apps/$app manifest: script $script_sha, style $style_sha"
}

vendor_duvay() {
  local app
  export MESAIL_DUVAY_COMMIT="$DUVAY_COMMIT"
  for app in $(client_apps); do
    "$WORKTREE/scripts/vendor/duvay.sh" --app "$app" || return 1
    set_manifest_hashes "$app" || return 1
  done
}

use_builds() {
  export MESAIL_SLICE="$RUN_ID" MAC_HEAVY_COORDINATOR=caduceus-build
  if [ -n "${KWYCKR_MAC:-}" ]; then export MESAIL_KWYCKR="$RUN_LOGS/tools/macos/kwyckr" MESAIL_KWYCKR_SHA256="$KWYCKR_MAC_SHA256"; fi
  if [ -n "${KYCKR_MAC:-}" ]; then export MESAIL_KYCKR="$RUN_LOGS/tools/macos/kyckr" MESAIL_KYCKR_SHA256="$KYCKR_MAC_SHA256"; fi
  if [ -n "${BYCKR_MAC:-}" ]; then export MESAIL_BYCKR="$RUN_LOGS/tools/macos/byckr" MESAIL_BYCKR_SHA256="$BYCKR_MAC_SHA256"; fi
  if [ -n "${DUVAY_COMMIT:-}" ]; then export MESAIL_DUVAY_COMMIT="$DUVAY_COMMIT"; fi
  use_linux_builds
}

use_linux_builds() {
  [ -n "${KWYCKR_LINUX:-}${KYCKR_LINUX:-}${BYCKR_LINUX:-}" ] || return 0
  export MESAIL_INT_TOOLS="$RUN_LOGS/tools/linux" MESAIL_INT_BUILD=1
  export MESAIL_INT_KWYCKR_SHA256="${KWYCKR_LINUX_SHA256:-}" MESAIL_INT_KYCKR_SHA256="${KYCKR_LINUX_SHA256:-}"
  export MESAIL_INT_BYCKR_SHA256="${BYCKR_LINUX_SHA256:-}"
}

heavy() {
  "$HOME/.local/bin/mac-heavy" --owner msl-int "$@"
}

chosen_kwyckr() {
  echo "${MESAIL_KWYCKR:-$HOME/Developer/Tools/kwyckr-$(pinned_version kwyckr)/kwyckr}"
}

native_gates() {
  cd "$WORKTREE" && heavy --needs-screen -- "$WORKTREE/scripts/gates.sh" --all
}

needs_screen() {
  case "$1" in
    web | web-admin) return 0 ;;
  esac
  return 1
}

native_app_gates() {
  cd "$WORKTREE" || return 1
  if needs_screen "$1"; then heavy --needs-screen -- "$WORKTREE/scripts/gates.sh" --apps-only --app "$1"; return; fi
  heavy -- "$WORKTREE/scripts/gates.sh" --apps-only --app "$1"
}

native_steps() {
  local app status=0
  if [ -z "${NATIVE_APPS:-}" ]; then run_step native "scripts/gates.sh --all" native_gates; return; fi
  for app in $(echo "$NATIVE_APPS" | tr ',' ' '); do
    run_step "native-$app" "scripts/gates.sh --apps-only --app $app" native_app_gates "$app" || status=1
  done
  return "$status"
}

bundle_app() {
  cd "$WORKTREE" && heavy -- "$(chosen_kwyckr)" bundle "$WORKTREE/apps/$1" --target web
}

responsive_suite() {
  local app="$1" scheme="$2" menus="$3" filter="$4"
  cd "$WORKTREE/tests/responsive" &&
    MESAIL_APP="$app" MESAIL_DIST="$WORKTREE/apps/$app/dist/web" MESAIL_COLOR_SCHEME="$scheme" MESAIL_MENU_TESTS="$menus" \
      heavy --light --needs-screen -- go test -tags responsive -count=1 -v -run "$filter" ./...
}

suite_command() {
  echo "cd tests/responsive && MESAIL_APP=$1 MESAIL_DIST=apps/$1/dist/web MESAIL_COLOR_SCHEME=$2 MESAIL_MENU_TESTS=$3 go test -tags responsive -count=1 -v -run '$4' ./..."
}

browser_steps() {
  local app scheme status=0
  for app in $(client_apps); do
    run_step "bundle-$app" "kwyckr bundle apps/$app --target web" bundle_app "$app" || { status=1; continue; }
    for scheme in $(color_schemes); do
      browser_step a11y "$app" "$scheme" 0 '.' || status=1
      browser_step menus "$app" "$scheme" 1 'TestClosedMenus|TestMenuKeyboard' || status=1
    done
  done
  return "$status"
}

browser_step() {
  local kind="$1" app="$2" scheme="$3" menus="$4" filter="$5"
  wanted_step "$kind" || return 0
  run_step "$kind-$app-$scheme" "$(suite_command "$app" "$scheme" "$menus" "$filter")" responsive_suite "$app" "$scheme" "$menus" "$filter"
}

image_tag() {
  echo "$RUN_ID" | tr -cd 'a-z0-9-'
}

blackbox_timeout() {
  echo 45m
}

slow_test_count() {
  echo 200
}

use_slow_tests() {
  if [ "$QUICK" = 1 ]; then echo "slow blackbox tests stay off (--quick)"; return 0; fi
  export MESAIL_PASSKEY_EXPIRY_TEST=1 MESAIL_K3_MEMBERS="${MESAIL_K3_MEMBERS:-$(slow_test_count)}"
}

floci_settings() {
  MESAIL_IMAGE_TAG="$(image_tag)"
  export MESAIL_INT_KEEP_STACK="$KEEP_STACK"
  export MESAIL_OWNER=msl-int MESAIL_LOG_DIR="$RUN_LOGS/floci" MESAIL_IMAGE_TAG
  if [ -n "${FLOCI_TESTS:-}" ]; then export MESAIL_TEST_RUN="$FLOCI_TESTS"; fi
  GOFLAGS="${GOFLAGS:+$GOFLAGS }-timeout=$(blackbox_timeout)"
  export GOFLAGS
  use_slow_tests
  mkdir -p "$MESAIL_LOG_DIR"
}

floci_stack() {
  floci_settings
  cd "$WORKTREE" && heavy -- "$WORKTREE/scripts/floci/run-all.sh" --bundle-only || return 1
  TACHYON_LOCK_ROOT="$HOME/Library/Caches/mac-locks/mesail-docker" MAC_HEAVY_COORDINATOR=mesail-docker \
    heavy --weight 1 -- "$WORKTREE/scripts/int/floci.sh"
}

own_images() {
  docker images --format '{{.Repository}}:{{.Tag}}' | grep -E ":$(image_tag)\$"
}

remove_image() {
  if docker rmi "$1" > /dev/null 2>&1; then echo "removed $1"; return; fi
  echo "kept $1: a container still uses it (never forced; the dev host owner lists it for cleanup)"
}

remove_own_images() {
  local image
  eval "$("$HOME/.local/bin/mesail-devhost" env)" || return 1
  for image in $(own_images); do
    remove_image "$image"
  done
}

floci_steps() {
  wanted_step floci || return 0
  run_step floci "MESAIL_IMAGE_TAG=$(image_tag) MESAIL_TEST_RUN='${FLOCI_TESTS:-}' scripts/int/floci.sh (after run-all.sh --bundle-only)" floci_stack
  local code=$?
  if [ "$KEEP_STACK" = 1 ] && [ "$code" = 0 ]; then echo "=== the stack and its :$(image_tag) images are kept (--keep-stack)"; return "$code"; fi
  run_step floci-images "docker rmi <every :$(image_tag) image>" remove_own_images
  return "$code"
}

k3s_stack() {
  cd "$WORKTREE" && heavy --weight 1 -- "$WORKTREE/scripts/k3s/test.sh"
}

k3s_steps() {
  wanted_step k3s || return 0
  run_step k3s "scripts/k3s/test.sh (the router on the K3s dev node)" k3s_stack
}

run_steps() {
  local status=0
  if wanted_step native; then native_steps || status=1; fi
  if wanted_step a11y || wanted_step menus; then browser_steps || status=1; fi
  floci_steps || status=1
  k3s_steps || status=1
  return "$status"
}

byckr_slice_folder() {
  echo "$HOME/Developer/AtlasFylo/mesail/slice-$RUN_ID"
}

clean_up() {
  if [ -d "$(byckr_slice_folder)" ]; then rm -rf "$(byckr_slice_folder)" && echo "removed $(byckr_slice_folder)"; fi
  rm -rf "$RUN_LOGS/tools"
  if [ "$KEEP_WORKTREE" = 1 ] || [ ! -d "$WORKTREE" ]; then return 0; fi
  git -C "$(shared_clone)" worktree remove --force "$WORKTREE" && echo "removed $WORKTREE"
}

pinned_duvay() {
  sed -n 's/^pinned_commit() { echo "\([0-9a-f]*\)"; }$/\1/p' "$WORKTREE/scripts/vendor/duvay.sh"
}

pinned_version() {
  awk -v tool="$1" '$1 == tool { print $2; exit }' "$WORKTREE/scripts/ci/tools.lock"
}

build_line() {
  local name="$1" commit="$2" mac="$3" linux="$4"
  [ -n "$mac$linux" ] || { echo "- $name: the pin, version $(pinned_version "$5")"; return; }
  echo "- $name: commit ${commit:-not given}; macOS ${mac:-pin}; linux ${linux:-pin}"
}

shas_section() {
  echo "## Commits"
  echo "- Mesail: $(git -C "$WORKTREE" rev-parse HEAD 2> /dev/null) ($MESAIL_REF)"
  echo "- DuVay: ${DUVAY_COMMIT:-$(pinned_duvay) (the pin)}"
  build_line KWYCKR "${KWYCKR_COMMIT:-}" "${KWYCKR_MAC_SHA256:+kwyckr sha256 $KWYCKR_MAC_SHA256}" "${KWYCKR_LINUX_SHA256:+kwyckr sha256 $KWYCKR_LINUX_SHA256}" kwyckr
  build_line KYCKR "${KYCKR_COMMIT:-}" "${KYCKR_MAC_SHA256:+kyckr sha256 $KYCKR_MAC_SHA256}" "${KYCKR_LINUX_SHA256:+kyckr sha256 $KYCKR_LINUX_SHA256}" kyckr
  build_line BYCKR "${BYCKR_COMMIT:-}" "${BYCKR_MAC_SHA256:+byckr sha256 $BYCKR_MAC_SHA256}" "${BYCKR_LINUX_SHA256:+byckr sha256 $BYCKR_LINUX_SHA256}" byckr
}

steps_table() {
  echo "## Steps"
  echo "| step | result | minutes | log |"
  echo "| --- | --- | --- | --- |"
  awk -F '\t' '{ printf "| %s | %s | %.1f | %s |\n", $1, ($2 == 0 ? "pass" : "FAIL rc=" $2), $3 / 60, $4 }' "$STEPS_FILE"
}

failure_lines() {
  grep -E -- '^ *--- FAIL|^FAIL|_test\.go:[0-9]+:|rc=[1-9][0-9]*$|timed out|checksum mismatch|did not|not running|^error|ERROR' "$1" | head -60
}

gate_log_folder() {
  sed -n 's/^gates: logs in //p' "$1" | head -1
}

storage_failures() {
  local folder
  folder="$(gate_log_folder "$1")"
  [ -n "$folder" ] || return 0
  echo "gates' own logs: $folder"
  grep -c '"event":"handler.storage_failed"' "$folder"/*.log 2> /dev/null | grep -v ':0$' | sed 's/^/store calls that failed (handler.storage_failed): /'
}

failure_section() {
  local name code log command
  echo "## Failures"
  while IFS="$(printf '\t')" read -r name code _ log command; do
    [ "$code" = 0 ] && continue
    echo "### $name (rc=$code)"
    echo "Reproduce in a worktree of the Mesail commit above, with the same builds: \`$command\`"
    echo '```'
    failure_lines "$log"
    storage_failures "$log"
    echo '```'
  done < "$STEPS_FILE"
}

flows_file() {
  echo "${MESAIL_INT_FLOWS:-$(cd "$(dirname "$0")" && pwd)/flows.tsv}"
}

blackbox_log() {
  echo "$RUN_LOGS/floci/blackbox.log"
}

count_results() {
  sed -n "s/^ *--- $1: \\([A-Za-z0-9_]*\\).*/\\1/p" "$(blackbox_log)" | grep -cE "$2"
}

flow_result() {
  local pattern="$1" passed failed skipped
  [ -n "$pattern" ] || { echo "not covered (no blackbox test yet)"; return; }
  [ -f "$(blackbox_log)" ] || { echo "not run"; return; }
  passed="$(count_results PASS "$pattern")"
  failed="$(count_results FAIL "$pattern")"
  skipped="$(count_results SKIP "$pattern")"
  [ "$failed" = 0 ] || { echo "FAIL ($failed failed, $passed passed)"; return; }
  [ "$passed" != 0 ] || [ "$skipped" = 0 ] || { echo "skipped ($skipped tests; see the blackbox log for why)"; return; }
  [ "$passed" != 0 ] || { echo "not run (no test matched $pattern)"; return; }
  [ "$skipped" = 0 ] || { echo "pass ($passed tests, $skipped skipped)"; return; }
  echo "pass ($passed tests)"
}

known_file() {
  echo "${MESAIL_INT_KNOWN:-$(cd "$(dirname "$0")" && pwd)/known.tsv}"
}

failed_tests() {
  sed -n 's/^ *--- FAIL: \([A-Za-z0-9_]*\).*/\1/p' "$(blackbox_log)" | sort -u
}

known_reason() {
  awk -F '\t' -v name="$1" '$1 == name { print $2 }' "$(known_file)"
}

failed_test_line() {
  local reason
  reason="$(known_reason "$1")"
  if [ -n "$reason" ]; then echo "- $1: known bug, $reason"; return; fi
  echo "- $1: NEW (not in scripts/int/known.tsv)"
}

failed_section() {
  local name
  wanted_step floci || return 0
  [ -f "$(blackbox_log)" ] || return 0
  echo "## Failed blackbox tests"
  for name in $(failed_tests); do
    failed_test_line "$name"
  done
  [ -n "$(failed_tests)" ] || echo "none"
}

skipped_tests() {
  awk '/\.go:[0-9]+: / { reason = $0; sub(/^ *[A-Za-z0-9_]*\.go:[0-9]+: /, "", reason) } /^ *--- SKIP: / { print "- " $3 ": " reason; reason = "" }' "$(blackbox_log)"
}

skipped_section() {
  wanted_step floci || return 0
  [ -f "$(blackbox_log)" ] || return 0
  echo "## Skipped blackbox tests"
  skipped_tests | grep . || echo "none"
}

untested_flows() {
  local pattern
  wanted_step floci || return 0
  while IFS="$(printf '\t')" read -r _ pattern; do
    case "$(flow_result "$pattern")" in
      pass*) ;;
      *) echo "$pattern" ;;
    esac
  done < "$(flows_file)"
}

coverage_section() {
  local flow pattern
  echo "## Flows on the dev host (Floci blackbox)"
  wanted_step floci || { echo "The floci step was not asked for in this run; no flow was tested."; return 0; }
  echo "| flow | result | tests |"
  echo "| --- | --- | --- |"
  while IFS="$(printf '\t')" read -r flow pattern; do
    echo "| $flow | $(flow_result "$pattern") | \`${pattern:--}\` |"
  done < "$(flows_file)"
}

run_result() {
  if awk -F '\t' '$2 != 0 { found = 1 } END { exit !found }' "$STEPS_FILE"; then echo RED; return; fi
  echo GREEN
}

headline_result() {
  local untested
  untested="$(untested_flows | grep -c .)"
  if [ "$(run_result)" = RED ] || [ "$untested" = 0 ]; then run_result; return; fi
  echo "GREEN, INCOMPLETE ($untested flows not tested; not release-green)"
}

write_summary() {
  local summary="$RUN_LOGS/summary.md"
  {
    echo "# MSL-INT $RUN_ID: $(headline_result)"
    echo "Started $STARTED_AT, ended $(date '+%Y-%m-%d %H:%M:%S %Z'). Steps asked: $RUN_STEPS."
    shas_section
    echo "## Machine at start"
    echo "$MACHINE_AT_START"
    steps_table
    coverage_section
    failed_section
    skipped_section
    failure_section
  } > "$summary"
  echo "=== summary: $summary"
  cat "$summary"
}

stop_run() {
  trap - INT TERM
  record_step stopped 130 0 "$RUN_LOGS/steps.tsv" "the run was stopped (INT or TERM)"
  write_summary
  clean_up
  exit 130
}

main() {
  parse_arguments "$@"
  check_arguments
  start_run
  trap stop_run INT TERM
  STARTED_AT="$(date '+%Y-%m-%d %H:%M:%S %Z')"
  MACHINE_AT_START="$(machine_state)"
  run_step builds "verify every given binary by its SHA-256" verify_builds &&
    run_step worktree "git worktree add --detach <Mesail commit>" make_worktree &&
    { [ -z "${DUVAY_COMMIT:-}" ] || run_step duvay "MESAIL_DUVAY_COMMIT=$DUVAY_COMMIT scripts/vendor/duvay.sh --app <app>" vendor_duvay; } &&
    use_builds &&
    run_steps
  write_summary
  clean_up
  [ "$(run_result)" = GREEN ]
}

{ main "$@"; exit "$?"; }
