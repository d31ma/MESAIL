#!/usr/bin/env bash
# shellcheck shell=bash
set -uo pipefail
# shellcheck source-path=SCRIPTDIR
source "$(cd "$(dirname "$0")" && pwd)/tool-lock.sh"

tool_lock_test_commit() {
  echo 0123456789abcdef0123456789abcdef01234567
}

tool_lock_test_checksum() {
  echo 0000000000000000000000000000000000000000000000000000000000000000
}

tool_lock_test_build_line() {
  local tool="$1" platform="$2" variable
  variable="MESAIL_$(echo "$tool" | tr '[:lower:]' '[:upper:]')_BUILDS"
  echo "$tool 1.0.0 $platform file://\${$variable}/$(tool_lock_test_commit)/$platform/$tool $(tool_lock_test_checksum) -"
}

tool_lock_test_installer() {
  local folder="$1" source_folder
  source_folder="$(cd "$(dirname "$0")" && pwd)"
  mkdir -p "$folder"
  cp "$source_folder/tool-lock.sh" "$source_folder/release-address.sh" "$source_folder/install-tools.sh" "$folder/"
}

tool_lock_test_build_installer() {
  local work="$1" tool platform
  tool_lock_test_installer "$work/build-lock"
  for tool in kwyckr kyckr byckr; do
    for platform in macos-arm64 linux-arm64; do
      tool_lock_test_build_line "$tool" "$platform"
    done
  done > "$work/build-lock/tools.lock"
  grep "^go " "$(tool_lock_file)" >> "$work/build-lock/tools.lock"
}

tool_lock_test_kyckr_message() {
  echo "set MESAIL_KYCKR_BUILDS to the folder that holds the KYCKR builds, for example <folder>/kyckr-builds"
}

tool_lock_test_engine_variable() {
  case "$1" in
    kwyckr) echo MESAIL_KWYCKR_BUILDS ;;
    kyckr) echo MESAIL_KYCKR_BUILDS ;;
  esac
}

tool_lock_test_engine_message() {
  case "$1" in
    kwyckr) tool_lock_test_kwyckr_message ;;
    kyckr) tool_lock_test_kyckr_message ;;
  esac
}

tool_lock_test_byckr_message() {
  echo "set MESAIL_BYCKR_BUILDS to the folder that holds the gated BYCKR builds, for example <folder>/fylo-builds"
}

tool_lock_test_kwyckr_message() {
  echo "set MESAIL_KWYCKR_BUILDS to the folder that holds the KWYCKR builds, for example <folder>/kwyckr-builds"
}

tool_lock_test_fail() {
  echo "FAIL $1: $2" >&2
  exit 1
}

tool_lock_test_expect_equal() {
  local name="$1" expected="$2" actual="$3"
  if [ "$expected" != "$actual" ]; then tool_lock_test_fail "$name" "expected '$expected', got '$actual'"; fi
  echo "ok   $name"
}

tool_lock_test_expect_failure() {
  local name="$1" text="$2"
  shift 2
  local output
  if output="$("$@" 2>&1)"; then tool_lock_test_fail "$name" "expected a failure, got '$output'"; fi
  if [[ "$output" != *"$text"* ]]; then tool_lock_test_fail "$name" "'$text' not in '$output'"; fi
  echo "ok   $name"
}

tool_lock_test_set_folder() {
  local variable="$1" folder="$2"
  if [ "$folder" = unset ]; then unset "$variable"; return; fi
  export "$variable=$folder"
}

tool_lock_test_url_with() {
  local variable="$1" folder="$2" tool="$3" platform="$4"
  (
    unset MESAIL_BYCKR_BUILDS MESAIL_KWYCKR_BUILDS MESAIL_KYCKR_BUILDS
    tool_lock_test_set_folder "$variable" "$folder"
    tool_lock_file() { echo "$TOOL_LOCK_TEST_WORK/build-lock/tools.lock"; }
    tool_lock_url "$tool" "$platform"
  )
}

tool_lock_test_install_with() {
  local variable="$1" folder="$2" destination="$3" tool="$4"
  (
    unset MESAIL_BYCKR_BUILDS MESAIL_KWYCKR_BUILDS MESAIL_KYCKR_BUILDS
    tool_lock_test_set_folder "$variable" "$folder"
    "$TOOL_LOCK_TEST_WORK/build-lock/install-tools.sh" "$destination" "$tool"
  )
}

tool_lock_test_install_the_pin() {
  local variable="$1" folder="$2" destination="$3" tool="$4"
  (
    export "$variable=$folder"
    "$(cd "$(dirname "$0")" && pwd)/install-tools.sh" "$destination" "$tool"
  )
}

tool_lock_test_has_entry() {
  tool_lock_entry "$1" "$(tool_lock_platform)" > /dev/null 2>&1
}

tool_lock_test_repository_file() {
  echo "$(cd "$(dirname "$0")/../.." && pwd)/$1"
}

tool_lock_test_default_folder() {
  local tool="$1" file="$2" text="$3"
  tool_lock_test_expect_equal "$file takes the $tool folder from the lock" 1 "$(grep -c -F -- "$text" "$(tool_lock_test_repository_file "$file")")"
}

tool_lock_test_defaults_follow_the_lock() {
  local file
  tool_lock_test_default_folder kwyckr scripts/native/run-all.sh 'Tools/kwyckr-$(tool_lock_version kwyckr)/kwyckr}'
  tool_lock_test_default_folder kyckr scripts/native/run-all.sh 'Tools/kyckr-$(tool_lock_version kyckr)/kyckr}'
  tool_lock_test_default_folder byckr scripts/native/run-all.sh 'Tools/byckr-$(tool_lock_version byckr)}'
  tool_lock_test_default_folder kwyckr scripts/floci/run-all.sh 'Tools/kwyckr-$(tool_lock_version kwyckr)/kwyckr"'
  tool_lock_test_default_folder byckr apps/devicebox/server/packages/devicebox/fyloStorage_test.go '"byckr-"+lockedVersion(t, "byckr")'
  for file in scripts/native/run-all.sh scripts/floci/run-all.sh apps/devicebox/server/packages/devicebox/fyloStorage_test.go; do
    tool_lock_test_expect_equal "$file holds no tool version" 0 "$(grep -c -E '(kwyckr|kyckr|byckr)-[0-9]+\.' "$(tool_lock_test_repository_file "$file")")"
  done
  tool_lock_test_expect_equal "the integration run asks the lock for the kwyckr version" 1 "$(grep -c 'pinned_version kwyckr' "$(tool_lock_test_repository_file scripts/int/run.sh)")"
}

tool_lock_test_names_in() {
  local name="$1" file="$2"
  grep -c -F -- "$name" "$(tool_lock_test_repository_file "$file")" | awk '{ print ($1 > 0) }'
}

tool_lock_test_engine_build_arguments_agree() {
  local name file root
  root="$(tool_lock_test_repository_file .)"
  for name in INT_KWYCKR_SHA256 INT_KYCKR_SHA256; do
    for file in Dockerfile deploy/lambda/install-tools.sh scripts/floci/build.sh; do
      tool_lock_test_expect_equal "$file names $name" 1 "$(tool_lock_test_names_in "$name" "$file")"
    done
    tool_lock_test_expect_equal "scripts/int/run.sh sets MESAIL_$name" 1 "$(tool_lock_test_names_in "MESAIL_$name" scripts/int/run.sh)"
  done
  for file in Dockerfile deploy/lambda/install-tools.sh scripts/floci/build.sh scripts/k3s/build-push.sh; do
    tool_lock_test_expect_equal "$file names INT_BUILD" 1 "$(tool_lock_test_names_in INT_BUILD "$file")"
  done
  tool_lock_test_expect_equal "scripts/int/run.sh marks its image build as an integration build" 1 "$(tool_lock_test_names_in 'MESAIL_INT_BUILD=1' scripts/int/run.sh)"
  tool_lock_test_expect_equal "no build argument is still named INT_TY_SHA256" 0 "$(cd "$root" && grep -r -l --exclude=tool-lock_test.sh -F INT_TY_SHA256 Dockerfile deploy scripts | wc -l | tr -d ' ')"
}

tool_lock_test_unmarked_stages() {
  awk -v mark='LABEL org.mesail.int-build="${INT_BUILD:-0}"' '
    $1 == "FROM" { stage = $NF; holds[stage] = holds[$2]; declared[stage] = declared[$2]; marked[stage] = marked[$2]; names[++count] = stage }
    $1 == "ARG" && $2 ~ /^INT_BUILD=?$/ { declared[stage] = 1 }
    $1 == "&&" && $2 ~ /\/install-tools\.sh$/ { holds[stage] = 1 }
    $1 == "COPY" && $2 ~ /^--from=/ && holds[substr($2, 8)] && / \/out\// { holds[stage] = 1 }
    $0 == mark { marked[stage] = declared[stage] }
    END { for (i = 1; i <= count; i++) if (holds[names[i]] && !marked[names[i]]) print names[i] }
  ' "$1" | tr '\n' ' '
}

tool_lock_test_integration_images_are_marked() {
  local work="$1" file
  file="$(tool_lock_test_repository_file Dockerfile)"
  tool_lock_test_expect_equal "every image with the pinned tools carries the integration mark" "" "$(tool_lock_test_unmarked_stages "$file")"
  grep -v -F 'LABEL org.mesail.int-build' "$file" > "$work/Dockerfile.unmarked"
  tool_lock_test_expect_equal "a Dockerfile without the mark is noticed in every such image" "lambda-tools lambda realtime container web-bundles router-web " "$(tool_lock_test_unmarked_stages "$work/Dockerfile.unmarked")"
}

tool_lock_test_start_pair_is_in_the_image() {
  tool_lock_test_expect_equal "the Docker build context holds scripts/start-pair.sh" 1 "$(tool_lock_test_names_in '!scripts/start-pair.sh' .dockerignore)"
  tool_lock_test_expect_equal "the Dockerfile copies scripts/start-pair.sh" 1 "$(tool_lock_test_names_in 'COPY --chmod=755 scripts/start-pair.sh /usr/local/lib/mesail/start-pair.sh' Dockerfile)"
  tool_lock_test_expect_equal "start.sh runs the pair start" 1 "$(tool_lock_test_names_in 'exec /usr/local/lib/mesail/start-pair.sh' deploy/lambda/start.sh)"
  tool_lock_test_expect_equal "realtime-start.sh runs the pair start" 1 "$(tool_lock_test_names_in '/usr/local/lib/mesail/start-pair.sh "$MESAIL_APP_ROOT"' deploy/lambda/realtime-start.sh)"
  tool_lock_test_expect_equal "the Dockerfile bundles with kwyckr" 5 "$(grep -c 'kwyckr bundle /' "$(tool_lock_test_repository_file Dockerfile)")"
  tool_lock_test_expect_equal "no Dockerfile line still runs ty" 0 "$(grep -c -E '(^| )ty (bundle|start)' "$(tool_lock_test_repository_file Dockerfile)")"
}

tool_lock_test_native_pair_path_is_made_before_the_folder_changes() {
  tool_lock_test_expect_equal "native run-all makes the start-pair path before it changes folder" 1 "$(tool_lock_test_names_in 'pair="$(mesail_root)/scripts/start-pair.sh"' scripts/native/run-all.sh)"
  tool_lock_test_expect_equal "native run-all starts the app with that path" 1 "$(tool_lock_test_names_in 'exec "$pair" ' scripts/native/run-all.sh)"
  tool_lock_test_expect_equal "native run-all never finds the path after the folder changed" 0 "$(tool_lock_test_names_in 'exec "$(mesail_root)' scripts/native/run-all.sh)"
}

tool_lock_test_no_invented_byckr_platforms() {
  tool_lock_test_expect_failure "no byckr build for linux-x64" "tools.lock has no byckr for linux-x64" tool_lock_entry byckr linux-x64
  tool_lock_test_expect_failure "no byckr build for macos-x64" "tools.lock has no byckr for macos-x64" tool_lock_entry byckr macos-x64
}

tool_lock_test_old_name_is_gone() {
  tool_lock_test_expect_failure "no fylo entry is left" "tools.lock has no fylo for macos-arm64" tool_lock_entry fylo macos-arm64
  tool_lock_test_expect_failure "no ty entry is left" "tools.lock has no ty for macos-arm64" tool_lock_entry ty macos-arm64
  tool_lock_test_expect_equal "the platform's tools do not include fylo" 0 "$(tool_lock_tools macos-arm64 | grep -c -x fylo)"
  tool_lock_test_expect_equal "the platform's tools do not include ty" 0 "$(tool_lock_tools macos-arm64 | grep -c -x ty)"
  tool_lock_test_expect_equal "the platform's tools include byckr" 1 "$(tool_lock_tools macos-arm64 | grep -c -x byckr)"
  tool_lock_test_expect_equal "the platform's tools include kwyckr" 1 "$(tool_lock_tools macos-arm64 | grep -c -x kwyckr)"
  tool_lock_test_expect_equal "the platform's tools include kyckr" 1 "$(tool_lock_tools macos-arm64 | grep -c -x kyckr)"
  tool_lock_test_expect_equal "the linux-arm64 tools include kwyckr" 1 "$(tool_lock_tools linux-arm64 | grep -c -x kwyckr)"
  tool_lock_test_expect_equal "the linux-arm64 tools include kyckr" 1 "$(tool_lock_tools linux-arm64 | grep -c -x kyckr)"
}

tool_lock_test_engine_line() {
  local tool="$1" platform="$2" url checksum variable
  url="$(tool_lock_field "$tool" "$platform" 4)" || tool_lock_test_fail "a $tool entry for $platform" "missing"
  checksum="$(tool_lock_field "$tool" "$platform" 5)"
  variable="MESAIL_$(echo "$tool" | tr '[:lower:]' '[:upper:]')_BUILDS"
  tool_lock_test_expect_equal "the $tool $platform address and checksum are allowed" "" "$(tool_lock_check_address "$tool" "$platform" "$url" "$checksum" 2>&1)"
  tool_lock_test_expect_equal "the $tool $platform address is its own build or release" 1 "$(echo "$url" | grep -c -E "^(file://\\\$\{$variable\}/[0-9a-f]{40}/$platform/$tool|https://.*)\$")"
  tool_lock_test_expect_equal "the $tool $platform entry installs the file as it is" "-" "$(tool_lock_field "$tool" "$platform" 6)"
  tool_lock_test_expect_equal "the $tool $platform entry has the version of the tool" "$(tool_lock_version "$tool")" "$(tool_lock_field "$tool" "$platform" 2)"
}

tool_lock_test_engine_lines() {
  local tool platform
  for tool in kwyckr kyckr byckr; do
    for platform in macos-arm64 linux-arm64; do
      tool_lock_test_engine_line "$tool" "$platform"
    done
  done
  tool_lock_test_expect_equal "the earlier byckr build is not named in the lock" 0 "$(grep -c '48461b9' "$(tool_lock_file)")"
  tool_lock_test_expect_equal "every engine checksum is used once" 6 "$(awk '$1 ~ /^(kwyckr|kyckr|byckr)$/ { print $5 }' "$(tool_lock_file)" | sort -u | wc -l | tr -d ' ')"
  tool_lock_test_expect_equal "tools.lock holds no local path" 0 "$(grep -c -E '/(Users|home|Volumes)/' "$(tool_lock_file)")"
}

tool_lock_test_no_invented_engine_platforms() {
  local tool
  for tool in kwyckr kyckr; do
    tool_lock_test_expect_failure "no $tool build for linux-x64" "tools.lock has no $tool for linux-x64" tool_lock_entry "$tool" linux-x64
    tool_lock_test_expect_failure "no $tool build for macos-x64" "tools.lock has no $tool for macos-x64" tool_lock_entry "$tool" macos-x64
    tool_lock_test_expect_equal "only two $tool entries (macos-arm64 and linux-arm64)" 2 "$(awk -v tool="$tool" '$1 == tool' "$(tool_lock_file)" | wc -l | tr -d ' ')"
  done
}

tool_lock_test_resolves_the_builds_folders() {
  local work="$1"
  tool_lock_test_expect_equal "the byckr url uses MESAIL_BYCKR_BUILDS" "file://$work/builds/$(tool_lock_test_commit)/macos-arm64/byckr" "$(tool_lock_test_url_with MESAIL_BYCKR_BUILDS "$work/builds" byckr macos-arm64)"
  tool_lock_test_expect_equal "a trailing slash is not doubled" "file://$work/builds/$(tool_lock_test_commit)/linux-arm64/byckr" "$(tool_lock_test_url_with MESAIL_BYCKR_BUILDS "$work/builds/" byckr linux-arm64)"
  tool_lock_test_expect_equal "the kwyckr url uses MESAIL_KWYCKR_BUILDS" "file://$work/kwyckr/$(tool_lock_test_commit)/macos-arm64/kwyckr" "$(tool_lock_test_url_with MESAIL_KWYCKR_BUILDS "$work/kwyckr" kwyckr macos-arm64)"
  tool_lock_test_expect_equal "the kyckr url uses MESAIL_KYCKR_BUILDS" "file://$work/kyckr/$(tool_lock_test_commit)/macos-arm64/kyckr" "$(tool_lock_test_url_with MESAIL_KYCKR_BUILDS "$work/kyckr" kyckr macos-arm64)"
  tool_lock_test_expect_equal "a released tool url is not changed" "https://go.dev/dl/go1.27.3.linux-arm64.tar.gz" "$(tool_lock_test_url_with MESAIL_KWYCKR_BUILDS unset go linux-arm64)"
}

tool_lock_test_asks_for_the_right_folder() {
  local tool variable
  tool_lock_test_expect_failure "an unset byckr folder is named" "$(tool_lock_test_byckr_message)" tool_lock_test_url_with MESAIL_BYCKR_BUILDS unset byckr macos-arm64
  tool_lock_test_expect_failure "an empty byckr folder is named" "$(tool_lock_test_byckr_message)" tool_lock_test_url_with MESAIL_BYCKR_BUILDS "" byckr macos-arm64
  tool_lock_test_expect_failure "the kwyckr folder does not stand in for the kyckr folder" "$(tool_lock_test_kyckr_message)" tool_lock_test_url_with MESAIL_KWYCKR_BUILDS /some/folder kyckr macos-arm64
  tool_lock_test_expect_failure "the kyckr folder does not stand in for the kwyckr folder" "$(tool_lock_test_kwyckr_message)" tool_lock_test_url_with MESAIL_KYCKR_BUILDS /some/folder kwyckr macos-arm64
  for tool in kwyckr kyckr; do
    variable="$(tool_lock_test_engine_variable "$tool")"
    tool_lock_test_expect_failure "an unset $tool folder is named" "$(tool_lock_test_engine_message "$tool")" tool_lock_test_url_with "$variable" unset "$tool" macos-arm64
    tool_lock_test_expect_failure "an empty $tool folder is named" "$(tool_lock_test_engine_message "$tool")" tool_lock_test_url_with "$variable" "" "$tool" macos-arm64
    tool_lock_test_expect_failure "a relative $tool folder is refused" "$variable must be an absolute path" tool_lock_test_url_with "$variable" relative/folder "$tool" macos-arm64
    tool_lock_test_expect_failure "the byckr folder does not stand in for the $tool folder" "$(tool_lock_test_engine_message "$tool")" tool_lock_test_url_with MESAIL_BYCKR_BUILDS /some/folder "$tool" macos-arm64
  done
}

tool_lock_test_byckr_install_needs_its_folder() {
  local work="$1"
  if ! tool_lock_test_has_entry byckr; then echo "skip the byckr install checks: no byckr entry for $(tool_lock_platform)"; return 0; fi
  tool_lock_test_expect_failure "byckr install says which folder is missing" "$(tool_lock_test_byckr_message)" tool_lock_test_install_with MESAIL_BYCKR_BUILDS unset "$work/install-byckr-unset" byckr
}

tool_lock_test_install_needs_the_builds_folders() {
  local work="$1" tool
  tool_lock_test_byckr_install_needs_its_folder "$work"
  for tool in kwyckr kyckr; do
    if ! tool_lock_test_has_entry "$tool"; then echo "skip the $tool install checks: no $tool entry for $(tool_lock_platform)"; continue; fi
    tool_lock_test_expect_failure "$tool install says which folder is missing" "$(tool_lock_test_engine_message "$tool")" tool_lock_test_install_with "$(tool_lock_test_engine_variable "$tool")" unset "$work/install-$tool-unset" "$tool"
  done
}

tool_lock_test_install_refuses_a_fake() {
  local work="$1" tool="$2" variable="$3" commit="$4" platform
  platform="$(tool_lock_platform)"
  if ! tool_lock_test_has_entry "$tool"; then return 0; fi
  mkdir -p "$work/fake-$tool/$commit/$platform"
  printf 'not the pinned build\n' > "$work/fake-$tool/$commit/$platform/$tool"
  tool_lock_test_expect_failure "a $tool file with another checksum is refused" "checksum mismatch" tool_lock_test_install_with "$variable" "$work/fake-$tool" "$work/install-fake-$tool" "$tool"
}

tool_lock_test_install_checks_the_checksums() {
  local work="$1"
  tool_lock_test_install_refuses_a_fake "$work" byckr MESAIL_BYCKR_BUILDS "$(tool_lock_test_commit)"
  tool_lock_test_install_refuses_a_fake "$work" kwyckr MESAIL_KWYCKR_BUILDS "$(tool_lock_test_commit)"
  tool_lock_test_install_refuses_a_fake "$work" kyckr MESAIL_KYCKR_BUILDS "$(tool_lock_test_commit)"
}

tool_lock_test_release_address() {
  echo "https://github.com/d31ma/KYCKR/releases/download/v1.0.0/kyckr-$(tool_lock_platform)"
}

tool_lock_test_fake_download() {
  local folder="$1"
  mkdir -p "$folder"
  printf 'a released kyckr\n' > "$folder/released"
  printf '#!/bin/sh\necho "$4" >> "%s/asked"\ncp "%s/released" "$6"\n' "$folder" "$folder" > "$folder/curl"
  chmod 755 "$folder/curl"
}

tool_lock_test_install_release() {
  local folder="$1" address="$2" checksum="$3"
  rm -rf "${folder:?}/installed" "$folder/asked"
  tool_lock_test_installer "$folder"
  echo "kyckr 1.0.0 $(tool_lock_platform) $address $checksum -" > "$folder/tools.lock"
  PATH="$folder:$PATH" MESAIL_CI_CACHE="" "$folder/install-tools.sh" "$folder/installed" kyckr
}

tool_lock_test_accepts_a_release_line() {
  local folder="$1/release" checksum output
  tool_lock_test_fake_download "$folder"
  checksum="$(tool_lock_sha256 "$folder/released")"
  output="$(tool_lock_test_install_release "$folder" "$(tool_lock_test_release_address)" "$checksum" 2>&1)" || tool_lock_test_fail "a release line is installed" "$output"
  tool_lock_test_expect_equal "a release line installs the downloaded file" "a released kyckr" "$(cat "$folder/installed/bin/kyckr")"
  tool_lock_test_expect_equal "a release line downloads its address" "$(tool_lock_test_release_address)" "$(cat "$folder/asked")"
  tool_lock_test_expect_failure "a release file with another checksum is refused" "checksum mismatch" tool_lock_test_install_release "$folder" "$(tool_lock_test_release_address)" "$(tool_lock_test_checksum)"
}

tool_lock_test_refuses_an_address() {
  local folder="$1" name="$2" address="$3" checksum="$4" text="$5"
  tool_lock_test_expect_failure "$name is refused" "$text" tool_lock_test_install_release "$folder" "$address" "$checksum"
  tool_lock_test_expect_equal "$name is not downloaded" no "$([ -e "$folder/asked" ] && echo yes || echo no)"
}

tool_lock_test_refuses_other_addresses() {
  local folder="$1/refused" good checksum name address
  tool_lock_test_fake_download "$folder"
  checksum="$(tool_lock_sha256 "$folder/released")"
  good="$(tool_lock_test_release_address)"
  while read -r name address; do
    tool_lock_test_refuses_an_address "$folder" "$name" "$address" "$checksum" "tools.lock address is not allowed for kyckr"
  done << LINES
another-host ${good/github.com/example.com}
a-look-alike-host ${good/github.com/github.com.example.com}
plain-http ${good/https:/http:}
another-owner ${good/d31ma/someone}
another-repository ${good/KYCKR/KWYCKR}
a-file-of-another-tool ${good/%kyckr-$(tool_lock_platform)/kwyckr-$(tool_lock_platform)}
a-query $good?x=1
LINES
  tool_lock_test_refuses_an_address "$folder" "a missing checksum" "$good" "" "tools.lock has no sha256 for kyckr"
}

tool_lock_test_names_the_fix_for_a_released_binary() {
  local work="$1" tool="$2" output
  if ! tool_lock_test_has_entry "$tool"; then echo "skip the pinned-binary check: no $tool entry for $(tool_lock_platform)"; return 0; fi
  printf 'a released %s\n' "$tool" > "$work/released-$tool"
  output="$(tool_lock_verify_binary "$tool" "$work/released-$tool" 2>&1)"
  tool_lock_test_expect_equal "a $tool binary with another checksum is refused" 1 "$(echo "$output" | grep -c 'checksum mismatch for')"
  tool_lock_test_expect_equal "the $tool refusal names the installer and the override" 1 "$(echo "$output" | grep -c "scripts/ci/install-tools.sh <folder> $tool, or set MESAIL_$(echo "$tool" | tr '[:lower:]' '[:upper:]')")"
}

tool_lock_test_locked_commit() {
  tool_lock_field "$1" "$(tool_lock_platform)" 4 2> /dev/null | grep -o -E '/[0-9a-f]{40}/' | tr -d '/'
}

tool_lock_test_installs_from_a_temp_folder() {
  local work="$1" tool="$2" variable="$3" commit="$4" source_folder="$5" platform file
  platform="$(tool_lock_platform)"
  file="$source_folder/$commit/$platform/$tool"
  if [ -z "$source_folder" ] || [ -z "$commit" ] || [ ! -f "$file" ] || ! tool_lock_test_has_entry "$tool"; then echo "skip the $tool install check: $variable does not hold the build for $platform"; return 0; fi
  mkdir -p "$work/real-$tool/$commit/$platform"
  ln -s "$file" "$work/real-$tool/$commit/$platform/$tool"
  tool_lock_test_install_the_pin "$variable" "$work/real-$tool" "$work/install-$tool" "$tool" > "$work/install-$tool.out" 2>&1 || tool_lock_test_fail "install $tool" "$(cat "$work/install-$tool.out")"
  tool_lock_test_expect_equal "the installed $tool prints the locked version" "$(tool_lock_version "$tool")" "$(tool_lock_binary_version "$work/install-$tool/bin/$tool")"
}

tool_lock_test_fake_tool() {
  local work="$1" text="$2"
  printf '#!/bin/sh\necho "%s"\n' "$text" > "$work/kwyckr"
  chmod 755 "$work/kwyckr"
}

tool_lock_test_fake_lock() {
  local work="$1" version="$2" checksum="$3"
  printf 'kwyckr %s %s file:///unused %s -\n' "$version" "$(tool_lock_platform)" "$checksum" > "$work/tools.lock"
}

tool_lock_test_gate_functions() {
  local name
  for name in override_sha256 version_matches report_checked_tool override_is_pinned_build integration_build_matches override_matches pinned_tool_matches; do
    sed -n -e "/^$name()/,/^}/p" "$(tool_lock_test_repository_file scripts/gates.sh)"
  done
}

tool_lock_test_pin_check() {
  local work="$1" override="$2"
  (
    eval "$(tool_lock_test_gate_functions)"
    MESAIL_KWYCKR_SHA256="$override"
    tool_lock_file() { echo "$work/tools.lock"; }
    pinned_tool_matches kwyckr "$work/kwyckr"
  )
}

tool_lock_test_accepts_every_version_form() {
  local work="$1" text
  for text in 26.46.02 26.12.03.07 26.12.03.07-1 26.45.07-develop.8acdfe5 26.12.03.07-develop.8acdfe5; do
    tool_lock_test_fake_tool "$work" "$text"
    tool_lock_test_fake_lock "$work" "$text" "$(tool_lock_sha256 "$work/kwyckr")"
    tool_lock_test_expect_equal "the pin check accepts a tool that prints $text" "kwyckr $text $work/kwyckr checksum ok" "$(tool_lock_test_pin_check "$work" "" 2>&1)"
  done
}

tool_lock_test_reads_the_first_version_word() {
  local work="$1" text="26.46.02 (990e71eca5ac)" checksum
  tool_lock_test_fake_tool "$work" "$text"
  checksum="$(tool_lock_sha256 "$work/kwyckr")"
  tool_lock_test_fake_lock "$work" 26.46.02 "$checksum"
  tool_lock_test_expect_equal "the version of a tool is the first word it prints" 26.46.02 "$(tool_lock_binary_version "$work/kwyckr")"
  tool_lock_test_expect_equal "the pin check accepts the version with its commit" "kwyckr $text $work/kwyckr checksum ok" "$(tool_lock_test_pin_check "$work" "" 2>&1)"
  tool_lock_test_expect_equal "the pin check accepts it with the checksum override set" "kwyckr $text $work/kwyckr checksum ok" "$(tool_lock_test_pin_check "$work" "$checksum" 2>&1)"
}

tool_lock_test_refuses_another_version() {
  local work="$1" text="26.46.03 (990e71eca5ac)" checksum refusal
  tool_lock_test_fake_tool "$work" "$text"
  checksum="$(tool_lock_sha256 "$work/kwyckr")"
  tool_lock_test_fake_lock "$work" 26.46.02 "$checksum"
  refusal="kwyckr must be 26.46.02, found $text ($work/kwyckr)"
  tool_lock_test_expect_failure "another version is refused" "$refusal" tool_lock_test_pin_check "$work" ""
  tool_lock_test_expect_failure "another version of the pinned build is refused with the checksum override set" "$refusal" tool_lock_test_pin_check "$work" "$checksum"
}

tool_lock_test_accepts_an_integration_build() {
  local work="$1" text="26.46.03 (990e71eca5ac)" checksum
  tool_lock_test_fake_tool "$work" "$text"
  checksum="$(tool_lock_sha256 "$work/kwyckr")"
  tool_lock_test_fake_lock "$work" 26.46.02 "0000000000000000000000000000000000000000000000000000000000000000"
  tool_lock_test_expect_equal "a build other than the pin may have another version" "kwyckr $text $work/kwyckr checksum ok (integration build, not the pinned 26.46.02)" "$(tool_lock_test_pin_check "$work" "$checksum" 2>&1)"
}

tool_lock_test_dockerfile_value() {
  sed -n "s/^ARG $2=//p" "$1"
}

tool_lock_test_dockerfile_argument() {
  local file="$1" name="$2" expected="$3" actual
  actual="$(tool_lock_test_dockerfile_value "$file" "$name")"
  [ "$actual" = "$expected" ] || tool_lock_test_fail "the Dockerfile's $name" "tools.lock says '$expected', the Dockerfile says '$actual'"
  echo "ok   the Dockerfile's $name matches tools.lock"
}

tool_lock_test_dockerfile_go_image() {
  local file="$1" expected="golang:$2-" actual
  actual="$(tool_lock_test_dockerfile_value "$file" GOLANG_IMAGE)"
  [[ "$actual" == "$expected"* ]] || tool_lock_test_fail "the Dockerfile's GOLANG_IMAGE" "tools.lock says '$expected', the Dockerfile says '$actual'"
  echo "ok   the Dockerfile's GOLANG_IMAGE matches tools.lock"
}

tool_lock_test_dockerfile_matches_the_lock() {
  local file="$1" version
  version="$(tool_lock_field go linux-arm64 2)"
  tool_lock_test_expect_equal "both linux Go entries of tools.lock have one version" "$version" "$(tool_lock_field go linux-x64 2)"
  tool_lock_test_dockerfile_argument "$file" GO_VERSION "$version"
  tool_lock_test_dockerfile_argument "$file" GO_SHA256_ARM64 "$(tool_lock_field go linux-arm64 5)"
  tool_lock_test_dockerfile_argument "$file" GO_SHA256_AMD64 "$(tool_lock_field go linux-x64 5)"
  tool_lock_test_dockerfile_go_image "$file" "$version"
}

tool_lock_test_changed_dockerfile_is_refused() {
  local work="$1" name="$2" change="$3"
  sed "$change" "$(tool_lock_test_repository_file Dockerfile)" > "$work/Dockerfile"
  tool_lock_test_expect_failure "another $name in the Dockerfile is refused" "the Dockerfile's $name" tool_lock_test_dockerfile_matches_the_lock "$work/Dockerfile"
}

tool_lock_test_go_drift_is_refused() {
  local work="$1"
  tool_lock_test_changed_dockerfile_is_refused "$work" GO_VERSION 's/^ARG GO_VERSION=.*/ARG GO_VERSION=1.0.0/'
  tool_lock_test_changed_dockerfile_is_refused "$work" GO_SHA256_ARM64 's/^ARG GO_SHA256_ARM64=./ARG GO_SHA256_ARM64=x/'
  tool_lock_test_changed_dockerfile_is_refused "$work" GO_SHA256_AMD64 's/^ARG GO_SHA256_AMD64=./ARG GO_SHA256_AMD64=x/'
  tool_lock_test_changed_dockerfile_is_refused "$work" GOLANG_IMAGE 's/^ARG GOLANG_IMAGE=golang:[^-]*/ARG GOLANG_IMAGE=golang:1.0.0/'
}

tool_lock_test_write_redirect_server() {
  cat > "$1/server.py" << 'SERVER'
import http.server
import pathlib
import sys


class Redirecting(http.server.BaseHTTPRequestHandler):
    def do_GET(self):
        if self.path == "/redirect":
            self.send_response(302)
            self.send_header("Location", "/released")
            self.end_headers()
            return
        self.send_response(200)
        self.end_headers()
        self.wfile.write(b"a released kyckr\n")

    def log_message(self, *arguments):
        pass


server = http.server.HTTPServer(("127.0.0.1", 0), Redirecting)
pathlib.Path(sys.argv[1]).write_text(str(server.server_port))
server.serve_forever()
SERVER
}

tool_lock_test_wait_for_port() {
  local file="$1" tenths=0
  while [ ! -s "$file" ]; do
    [ "$tenths" -lt 100 ] || tool_lock_test_fail "the redirect server starts" "no port after 10 s"
    sleep 0.1
    tenths=$((tenths + 1))
  done
}

tool_lock_test_fetch() {
  local folder="$1" url="$2" checksum="$3"
  # shellcheck disable=SC2016
  NO_PROXY=127.0.0.1 bash -c 'set -euo pipefail; source "$1"; fetch_verified "$2" "$3" "$4"' \
    "$folder/fetch" "$folder/install-lib.sh" "$url" "$checksum" "$folder"
}

tool_lock_test_redirect_cases() {
  local folder="$1" base checksum output
  base="http://127.0.0.1:$(cat "$folder/port")"
  printf 'a released kyckr\n' > "$folder/expected"
  checksum="$(tool_lock_sha256 "$folder/expected")"
  output="$(tool_lock_test_fetch "$folder" "$base/released" "$checksum" 2>&1)" || tool_lock_test_fail "the test server answers" "$output"
  echo "ok   the test server answers"
  rm -f "${folder:?}/$checksum"
  tool_lock_test_expect_failure "a redirect to plain http is refused" "curl: (1)" tool_lock_test_fetch "$folder" "$base/redirect" "$checksum"
}

tool_lock_test_refuses_a_plain_http_redirect() {
  local folder="$1/redirect"
  tool_lock_test_installer "$folder"
  sed '/^main "\$@"$/d' "$folder/install-tools.sh" > "$folder/install-lib.sh"
  tool_lock_test_write_redirect_server "$folder"
  (
    python3 "$folder/server.py" "$folder/port" &
    # shellcheck disable=SC2064
    trap "kill $! 2> /dev/null" EXIT
    tool_lock_test_wait_for_port "$folder/port"
    tool_lock_test_redirect_cases "$folder"
  ) || exit 1
}

tool_lock_test_release_address_rule_is_written_once() {
  local places
  places="$(git -C "$(dirname "$0")/../.." grep -l -F '/releases/download/"' -- scripts deploy ':!*_test.sh')"
  tool_lock_test_expect_equal "the release address rule is written once, for both shells" "scripts/ci/release-address.sh" "$places"
}

tool_lock_test_runs_in_the_gates() {
  tool_lock_test_expect_equal "gates.sh runs this test" 1 "$(tool_lock_test_names_in '"$root/scripts/ci/tool-lock_test.sh"' scripts/gates.sh)"
}

tool_lock_test_main() {
  local work byckr_builds="${MESAIL_BYCKR_BUILDS:-}" kwyckr_builds="${MESAIL_KWYCKR_BUILDS:-}" kyckr_builds="${MESAIL_KYCKR_BUILDS:-}"
  work="$(mktemp -d "${TMPDIR:-/tmp}/tool-lock-test.XXXXXX")"
  TOOL_LOCK_TEST_WORK="$work"
  trap 'rm -rf "$TOOL_LOCK_TEST_WORK"' EXIT
  tool_lock_test_build_installer "$work"
  tool_lock_test_defaults_follow_the_lock
  tool_lock_test_engine_build_arguments_agree
  tool_lock_test_integration_images_are_marked "$work"
  tool_lock_test_start_pair_is_in_the_image
  tool_lock_test_native_pair_path_is_made_before_the_folder_changes
  tool_lock_test_runs_in_the_gates
  tool_lock_test_dockerfile_matches_the_lock "$(tool_lock_test_repository_file Dockerfile)"
  tool_lock_test_go_drift_is_refused "$work"
  tool_lock_test_release_address_rule_is_written_once
  tool_lock_test_no_invented_byckr_platforms
  tool_lock_test_old_name_is_gone
  tool_lock_test_engine_lines
  tool_lock_test_accepts_a_release_line "$work"
  tool_lock_test_refuses_other_addresses "$work"
  tool_lock_test_refuses_a_plain_http_redirect "$work"
  tool_lock_test_no_invented_engine_platforms
  tool_lock_test_accepts_every_version_form "$work"
  tool_lock_test_reads_the_first_version_word "$work"
  tool_lock_test_refuses_another_version "$work"
  tool_lock_test_accepts_an_integration_build "$work"
  tool_lock_test_resolves_the_builds_folders "$work"
  tool_lock_test_asks_for_the_right_folder
  tool_lock_test_install_needs_the_builds_folders "$work"
  tool_lock_test_install_checks_the_checksums "$work"
  tool_lock_test_names_the_fix_for_a_released_binary "$work" kwyckr
  tool_lock_test_names_the_fix_for_a_released_binary "$work" kyckr
  tool_lock_test_installs_from_a_temp_folder "$work" byckr MESAIL_BYCKR_BUILDS "$(tool_lock_test_locked_commit byckr)" "$byckr_builds"
  tool_lock_test_installs_from_a_temp_folder "$work" kwyckr MESAIL_KWYCKR_BUILDS "$(tool_lock_test_locked_commit kwyckr)" "$kwyckr_builds"
  tool_lock_test_installs_from_a_temp_folder "$work" kyckr MESAIL_KYCKR_BUILDS "$(tool_lock_test_locked_commit kyckr)" "$kyckr_builds"
  echo "tool-lock: all checks passed"
}

tool_lock_test_main
