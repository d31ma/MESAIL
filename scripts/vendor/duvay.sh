#!/usr/bin/env bash
set -euo pipefail

duvay_repository() { echo "https://github.com/d31ma/DUVAY"; }
pinned_release() { echo "v26.46.03"; }
pinned_commit() { echo "ba8f682a266fdfe28627d5331f457db52a0ae73e"; }
duvay_version() { echo "26.46.03"; }
duvay_commit() { echo "${MESAIL_DUVAY_COMMIT:-$(pinned_commit)}"; }
package_name() { echo "@d31ma/duvay"; }
package_license() { echo "MIT"; }
script_name() { echo "duvay-mesail.js"; }
style_name() { echo "duvay-mesail.css"; }
bundle_flags() { echo "--target=browser --format=esm --minify"; }
ui_folder() { echo "ui"; }
ui_prefix() { echo "ui:"; }

fail() {
  echo "duvay: $1" >&2
  exit 1
}

duvay_release() {
  if [ -z "${MESAIL_DUVAY_COMMIT:-}" ]; then pinned_release; return; fi
  echo develop
}

check_commit_override() {
  [ -z "${MESAIL_DUVAY_COMMIT:-}" ] && return 0
  [[ "$MESAIL_DUVAY_COMMIT" =~ ^[0-9a-f]{40}$ ]] || fail "MESAIL_DUVAY_COMMIT must be a full 40-character commit SHA"
  echo "DuVay commit override: $MESAIL_DUVAY_COMMIT (release label develop; integration runs only)"
}

usage() {
  echo "usage: scripts/vendor/duvay.sh [--app <app>] [--check] | --source" >&2
  echo "  MESAIL_DUVAY_COMMIT=<40-character sha> vendors that DuVay commit instead of the pin (scripts/int/run.sh)" >&2
  echo "  a line ui:<tag> in duvay-components.txt bundles the component <tag> of $(ui_folder)/duvay.project.json" >&2
  echo "  --source  fetch the DuVay source of that commit and print its folder as the last line" >&2
  exit 2
}

repository_root() {
  cd "$(dirname "$0")/../.." && pwd
}

vendor_folder() {
  cd "$(dirname "$0")" && pwd
}

cache_folder() {
  echo "${XDG_CACHE_HOME:-$HOME/Library/Caches}/mesail-vendor/duvay-$(duvay_commit)"
}

run_step() {
  local step="$1"
  shift
  echo "=== $step $(date +%H:%M:%S)"
  local status=0
  "$@" || status=$?
  echo "=== $step rc=$status"
  return "$status"
}

read_names() {
  local list_file="$1" name
  while IFS= read -r name || [ -n "$name" ]; do
    [ -n "$name" ] || continue
    [[ "$name" =~ ^[a-z0-9-]+$ ]] || fail "bad name '$name' in $list_file"
    echo "$name"
  done < "$list_file"
}

read_entries() {
  local list_file="$1" name
  while IFS= read -r name || [ -n "$name" ]; do
    [ -n "$name" ] || continue
    [[ "$name" =~ ^(ui:)?[a-z0-9-]+$ ]] || fail "bad name '$name' in $list_file"
    echo "$name"
  done < "$list_file"
}

module_names() {
  read_entries "$1" | grep -v "^$(ui_prefix)" || true
}

ui_tags() {
  read_entries "$1" | sed -n "s/^$(ui_prefix)//p"
}

uses_ui() {
  [ -n "$(ui_tags "$1")" ]
}

ui_project_file() {
  echo "$(repository_root)/$(ui_folder)/duvay.project.json"
}

ui_component() {
  local tag="$1" filter="$2"
  jq -r --arg tag "$tag" "[.components[]?, .copied[]?] | map(select(.tag == \$tag)) | .[0] | $filter // empty" "$(ui_project_file)"
}

ui_component_folder() {
  ui_component "$1" ".folder"
}

check_ui_entry() {
  local tag="$1" folder
  folder="$(ui_component_folder "$tag")"
  [ -n "$folder" ] || fail "$(ui_folder)/duvay.project.json has no component $tag"
  [ -f "$(repository_root)/$(ui_folder)/$folder/$tag.js" ] || fail "missing $(ui_folder)/$folder/$tag.js"
  [ -f "$(repository_root)/$(ui_folder)/$folder/$tag.css" ] || fail "missing $(ui_folder)/$folder/$tag.css"
}

check_ui() {
  local source="$1" components_file="$2" tag pinned
  uses_ui "$components_file" || return 0
  [ -f "$(ui_project_file)" ] || fail "no $(ui_folder)/duvay.project.json for the ui: components"
  [ -f "$source/sdk/runtime.js" ] || fail "DuVay $(duvay_commit) has no SDK (sdk/runtime.js), which the ui: components need"
  pinned="$(jq -r '.duvay.commit // empty' "$(ui_project_file)")"
  [ "$pinned" = "$(duvay_commit)" ] || echo "note: the ui: components pin DuVay $pinned; this build takes the rest from $(duvay_commit)"
  for tag in $(ui_tags "$components_file"); do
    check_ui_entry "$tag"
  done
}

source_is_pinned() {
  local source="$1"
  [ -d "$source/.git" ] || return 1
  [ "$(git -C "$source" rev-parse HEAD 2>/dev/null)" = "$(duvay_commit)" ] || return 1
  [ -z "$(git -C "$source" status --porcelain --untracked-files=all)" ]
}

download_source() {
  local source="$1"
  case "$source" in
    */mesail-vendor/duvay-"$(duvay_commit)") rm -rf "$source" ;;
    *) fail "refusing to replace unexpected cache folder $source" ;;
  esac
  mkdir -p "$source" &&
  git -C "$source" init --quiet &&
  git -C "$source" remote add origin "$(duvay_repository)" &&
  git -C "$source" -c core.hooksPath=/dev/null fetch --depth 1 --no-tags origin "$(duvay_commit)" &&
  git -C "$source" -c core.hooksPath=/dev/null -c advice.detachedHead=false checkout --detach FETCH_HEAD
}

fetch_source() {
  local source="$1"
  if source_is_pinned "$source"; then
    echo "using cached DuVay $(duvay_commit) in $source"
    return 0
  fi
  download_source "$source" || return 1
  source_is_pinned "$source" || fail "DuVay checkout in $source is not commit $(duvay_commit)"
  echo "fetched DuVay $(duvay_commit) into $source"
}

check_components() {
  local source="$1" components_file="$2" name
  for name in $(module_names "$components_file"); do
    [ -f "$source/src/components/$name.js" ] || fail "DuVay has no component src/components/$name.js"
  done
}

icon_set_path() {
  echo "docs/mesail/ux/mockups/build/mesail-icons.js"
}

check_icon_set() {
  local root="$1"
  [ -f "$root/$(icon_set_path)" ] && return 0
  fail "Mesail's icon set $(icon_set_path) is missing; it comes from mesail-ux's mockups build on develop, so rebase onto develop after that merge and run again"
}

write_entry_line() {
  local name="$1" tag
  case "$name" in
    "$(ui_prefix)"*)
      tag="${name#"$(ui_prefix)"}"
      echo "import './$(ui_folder)/$(ui_component_folder "$tag")/$tag.js';"
      ;;
    *) echo "import './src/components/$name.js';" ;;
  esac
}

write_script_entry() {
  local components_file="$1" name
  echo "import './src/icons.js';"
  echo "import './mesail-icons.js';"
  echo "import './src/components/base.js';"
  for name in $(read_entries "$components_file"); do
    write_entry_line "$name"
  done
}

stage_ui() {
  local source="$1" work="$2" components_file="$3"
  uses_ui "$components_file" || return 0
  mkdir -p "$work/$(ui_folder)/vendor" &&
  cp -R "$source/sdk" "$work/sdk" &&
  cp -R "$(repository_root)/$(ui_folder)/components" "$work/$(ui_folder)/components" &&
  ln -s ../.. "$work/$(ui_folder)/vendor/duvay"
}

bundle_script() {
  local source="$1" work="$2" components_file="$3" flags
  read -ra flags <<< "$(bundle_flags)"
  check_components "$source" "$components_file"
  check_ui "$source" "$components_file"
  cp -R "$source/src" "$work/src" || return 1
  stage_ui "$source" "$work" "$components_file" || return 1
  cp "$(repository_root)/$(icon_set_path)" "$work/mesail-icons.js" || return 1
  write_script_entry "$components_file" > "$work/entry.js" || return 1
  (cd "$work" && bun build entry.js "${flags[@]}" --metafile=meta.json --outfile="out/$(script_name)")
}

style_order() {
  local source="$1" index
  for index in $(grep -oE '"\./[a-z-]+\.css"' "$source/src/duvay.css" | tr -d '"'); do
    grep -oE 'components/[a-z0-9-]+\.css' "$source/src/$index" || true
  done | sed -e 's#^components/##' -e 's#\.css$##'
}

core_styles() {
  local source="$1"
  grep -oE '"\./[a-z-]+\.css"' "$source/src/core.css" | tr -d '"' | sed -e 's#^\./##' -e 's#\.css$##'
}

ordered_styles() {
  local source="$1" styles_file="$2" order name
  order="$(style_order "$source")"
  for name in $(read_names "$styles_file"); do
    grep -qx "$name" <<< "$order" || fail "DuVay has no indexed style src/components/$name.css"
  done
  grep -x -F -f <(read_names "$styles_file") <<< "$order"
}

strip_style() {
  perl -0pe 's{/\*.*?\*/}{}gs; s{\@import[^;]*;}{}g' "$1"
}

assemble_ui_styles() {
  local work="$1" tag
  for tag in $(bundled_ui_tags "$work"); do
    strip_style "$(repository_root)/$(ui_folder)/$(ui_component_folder "$tag")/$tag.css" || return 1
  done
}

assemble_styles() {
  local source="$1" styles_file="$2" work="$3" name
  echo "@layer duvay {"
  for name in $(core_styles "$source"); do
    perl "$(vendor_folder)/duvay-utility-filter.pl" < "$source/src/$name.css" || return 1
  done
  for name in $(ordered_styles "$source" "$styles_file"); do
    strip_style "$source/src/components/$name.css" || return 1
  done
  assemble_ui_styles "$work" || return 1
  echo "}"
}

bundle_styles() {
  local source="$1" work="$2" styles_file="$3"
  assemble_styles "$source" "$styles_file" "$work" > "$work/styles.css" || return 1
  (cd "$work" && bun build styles.css --minify --outfile="out/$(style_name)")
}

copy_license() {
  local source="$1" work="$2"
  cp "$source/LICENSE" "$work/out/LICENSE"
}

sha256_of() {
  shasum -a 256 "$1" | cut -d' ' -f1
}

style_inputs() {
  local source="$1" styles_file="$2" work="$3" name tag
  for name in $(core_styles "$source"); do
    echo "src/$name.css"
  done
  for name in $(ordered_styles "$source" "$styles_file"); do
    echo "src/components/$name.css"
  done
  for tag in $(bundled_ui_tags "$work"); do
    echo "$(ui_folder)/$(ui_component_folder "$tag")/$tag.css"
  done
}

script_inputs() {
  local work="$1"
  jq -r '.inputs | keys[] | select(startswith("src/") or startswith("sdk/") or startswith("ui/"))' "$work/meta.json"
}

input_file() {
  local source="$1" input="$2"
  case "$input" in
    "$(ui_folder)"/*) echo "$(repository_root)/$input" ;;
    *) echo "$source/$input" ;;
  esac
}

input_hashes() {
  local source="$1" work="$2" styles_file="$3" input
  {
    script_inputs "$work"
    style_inputs "$source" "$styles_file" "$work"
    echo "LICENSE"
  } | LC_ALL=C sort -u | while IFS= read -r input; do
    echo "$input $(sha256_of "$(input_file "$source" "$input")")"
  done
}

bundled_ui_tags() {
  local work="$1" tag
  script_inputs "$work" | sed -n "s|^$(ui_folder)/.*/\([a-z0-9-]*\)\.js$|\1|p" | LC_ALL=C sort -u
}

ui_record() {
  local tag="$1"
  jq --arg tag "$tag" --arg folder "$(ui_folder)" '
    ([.copied[]? | select(.tag == $tag) | {tag, kind: "copy", folder: "\($folder)/\(.folder)", sourceCommit: .source.commit, sourceFile: .source.file, checksum, notes: [.notes[]?.text]}]
     + [.components[]? | select(.tag == $tag) | {tag, kind: "own", folder: "\($folder)/\(.folder)"}])[0]' "$(ui_project_file)"
}

ui_records() {
  local work="$1" tag
  for tag in $(bundled_ui_tags "$work"); do
    ui_record "$tag"
  done | jq -s .
}

output_hashes() {
  local work="$1" file
  for file in "$(script_name)" "$(style_name)" LICENSE; do
    echo "$file $(sha256_of "$work/out/$file")"
  done
}

lines_to_object() {
  jq -R -s 'split("\n") | map(select(length > 0) | split(" ")) | map({(.[0]): .[1]}) | add'
}

write_provenance() {
  local source="$1" work="$2" components_file="$3" styles_file="$4" built_at="$5"
  jq -n \
    --arg package "$(package_name)" \
    --arg version "$(duvay_version)" \
    --arg license "$(package_license)" \
    --arg repository "$(duvay_repository)" \
    --arg release "$(duvay_release)" \
    --arg commit "$(duvay_commit)" \
    --arg bundler "bun $(bun --version)" \
    --arg flags "$(bundle_flags)" \
    --arg built_at "$built_at" \
    --arg icon_set "$(icon_set_path)" \
    --arg icon_set_sha "$(sha256_of "$(repository_root)/$(icon_set_path)")" \
    --argjson components "$(module_names "$components_file" | jq -R . | jq -s .)" \
    --argjson styles "$(ordered_styles "$source" "$styles_file" | jq -R . | jq -s .)" \
    --argjson inputs "$(input_hashes "$source" "$work" "$styles_file" | lines_to_object)" \
    --argjson outputs "$(output_hashes "$work" | lines_to_object)" \
    --argjson ui "$(ui_records "$work")" \
    '{package: $package, version: $version, license: $license,
      source: {repository: $repository, release: $release, commit: $commit},
      components: $components, styles: $styles,
      iconSet: {file: $icon_set, sha256: $icon_set_sha},
      build: {bundler: $bundler, flags: ($flags | split(" ")), cssLayer: "duvay", builtAt: $built_at},
      inputs: $inputs, outputs: $outputs}
     + (if ($ui | length) > 0 then {ui: $ui} else {} end)' > "$work/out/PROVENANCE.json"
}

work_folder() {
  echo "${TMPDIR:-/tmp}/duvay-vendor.$$"
}

current_build_date() {
  date -u +%Y-%m-%dT%H:%M:%SZ
}

previous_build_date() {
  local output="$1"
  [ -f "$output/PROVENANCE.json" ] || return 0
  jq -r '.build.builtAt // empty' "$output/PROVENANCE.json"
}

build_into() {
  local source="$1" work="$2" components_file="$3" styles_file="$4" built_at="$5"
  mkdir -p "$work/out"
  read_entries "$components_file" > /dev/null
  ordered_styles "$source" "$styles_file" > /dev/null
  run_step bundle-script bundle_script "$source" "$work" "$components_file"
  run_step bundle-styles bundle_styles "$source" "$work" "$styles_file"
  run_step license copy_license "$source" "$work"
  run_step provenance write_provenance "$source" "$work" "$components_file" "$styles_file" "$built_at"
}

same_output() {
  local work="$1" output="$2"
  diff -r "$work/out" "$output" > /dev/null 2>&1
}

install_output() {
  local source="$1" work="$2" output="$3" components_file="$4" styles_file="$5"
  write_provenance "$source" "$work" "$components_file" "$styles_file" "$(current_build_date)" || return 1
  case "$output" in
    */client/shared/vendor/duvay) rm -rf "$output" ;;
    *) fail "refusing to replace unexpected output folder $output" ;;
  esac
  mkdir -p "$output" || return 1
  cp "$work/out/"* "$output/" || return 1
  echo "wrote $output"
}

report_difference() {
  local work="$1" output="$2"
  diff -rq "$work/out" "$output" >&2 || true
  fail "vendored DuVay in $output is stale; run scripts/vendor/duvay.sh"
}

manifest_entries() {
  local output="$1" script_path style_path
  script_path="/shared/vendor/duvay/$(script_name)"
  style_path="/shared/vendor/duvay/$(style_name)"
  jq -n \
    --arg script "$script_path" \
    --arg style "$style_path" \
    --arg package "$(package_name)" \
    --arg version "$(duvay_version)" \
    --arg license "$(package_license)" \
    --arg script_sha "$(sha256_of "$output/$(script_name)")" \
    --arg style_sha "$(sha256_of "$output/$(style_name)")" \
    '{scripts: [$script],
      scriptSources: {($script): {package: $package, version: $version, license: $license, sha256: $script_sha}},
      styleSources: {($style): {kind: "vendor", package: $package, version: $version, license: $license, sha256: $style_sha}}}'
}

print_source() {
  local source
  source="$(cache_folder)"
  check_commit_override >&2
  run_step fetch fetch_source "$source" >&2
  echo "$source"
}

parse_arguments() {
  local app="web" mode="build"
  while [ "$#" -gt 0 ]; do
    case "$1" in
      --app) [ "$#" -ge 2 ] || usage; app="$2"; shift 2 ;;
      --check) mode="check"; shift ;;
      *) usage ;;
    esac
  done
  [[ "$app" =~ ^[a-z0-9-]+$ ]] || fail "bad app name '$app'"
  echo "$app $mode"
}

main() {
  local arguments app mode root output source work built_at
  if [ "$#" = 1 ] && [ "$1" = --source ]; then print_source; return; fi
  parse_arguments "$@" > /dev/null
  arguments="$(parse_arguments "$@")"
  app="${arguments% *}"
  mode="${arguments#* }"
  root="$(repository_root)"
  [ -d "$root/apps/$app/client" ] || fail "no app folder apps/$app/client"
  output="$root/apps/$app/client/shared/vendor/duvay"
  check_icon_set "$root"
  check_commit_override
  source="$(cache_folder)"
  work="$(work_folder)"
  trap 'rm -rf "$(work_folder)"' EXIT
  mkdir "$work"
  run_step fetch fetch_source "$source"
  built_at="$(previous_build_date "$output")"
  build_into "$source" "$work" "$(vendor_folder)/duvay-components.txt" "$(vendor_folder)/duvay-styles.txt" "${built_at:-$(current_build_date)}"
  if same_output "$work" "$output"; then
    echo "vendored DuVay in apps/$app/client/shared/vendor/duvay is up to date"
  elif [ "$mode" = check ]; then
    report_difference "$work" "$output"
  else
    run_step install install_output "$source" "$work" "$output" "$(vendor_folder)/duvay-components.txt" "$(vendor_folder)/duvay-styles.txt"
  fi
  echo "=== manifest entries for apps/$app/client/manifest.json (tac)"
  manifest_entries "$output"
  echo "=== first lines of apps/$app/client/shared/styles/app.css"
  echo "@layer duvay, theme, base, components, utilities;"
  echo "@import \"../vendor/duvay/$(style_name)\" layer(duvay);"
}

main "$@"
