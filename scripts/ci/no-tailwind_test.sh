#!/usr/bin/env bash
set -euo pipefail
# shellcheck source-path=SCRIPTDIR
source "$(cd "$(dirname "$0")" && pwd)/work-folder.sh"

checker() { echo "$(cd "$(dirname "$0")" && pwd)/no-tailwind.sh"; }

fixture() {
  local folder="$1" html="$2" css="$3"
  rm -rf "$folder" && mkdir -p "$folder/components/a/b"
  echo "$html" > "$folder/components/a/b/view.html"
  echo "$css" > "$folder/components/a/b/view.css"
}

expect() {
  local wanted="$1" name="$2" folder="$3" got=pass
  "$(checker)" "$folder" > /dev/null 2>&1 || got=fail
  [ "$got" = "$wanted" ] || { echo "no-tailwind test: $name: wanted $wanted, got $got"; exit 1; }
  echo "ok: $name"
}

repository_case() {
  local wanted="$1" name="$2" work="$3" file="$4" text="$5"
  rm -rf "$work" && mkdir -p "$work/apps/web/client/shared" "$(dirname "$work/$file")"
  echo "$text" > "$work/$file"
  expect "$wanted" "$name" "$work"
}

repository_cases() {
  local work="$1"
  repository_case pass "a clean repository" "$work" apps/web/client/shared/app.css '.x { gap: 0; }'
  repository_case fail "a config file anywhere" "$work" tools/x/tailwind.config.js ''
  repository_case fail "a postcss config file" "$work" apps/web/postcss.config.mjs ''
  repository_case fail "the temporary layout file" "$work" scripts/vendor/duvay-layout-temporary.css ''
  repository_case fail "a package line" "$work" apps/web/package.json '{ "tailwindcss": "4" }'
  repository_case fail "a block in any app" "$work" apps/web/client/shared/app.css '.x { @apply flex; }'
}

main() {
  local work
  work="$(mktemp -d)"
  work_folder_remove_on_exit "$work"
  fixture "$work" '<div class="d-flex flex-wrap ga-2 gap-half mt-1 shrink-across" :class="row.kind"></div>' '.x { gap: 0; }'
  expect pass "DuVay and app classes" "$work"
  fixture "$work" '<div class="d-flex min-w-0"></div>' ''
  expect fail "a plain utility class" "$work"
  fixture "$work" '<div class="sm:px-6"></div>' ''
  expect fail "a variant class" "$work"
  fixture "$work" '<div class="grid-cols-[1fr_auto]"></div>' ''
  expect fail "an arbitrary value class" "$work"
  fixture "$work" '<div></div>' '/* @tachyon-generated-tailwind:start */'
  expect fail "a generated block" "$work"
  fixture "$work" '<div></div>' '.x { @apply flex; }'
  expect fail "an apply line" "$work"
  repository_cases "$work"
}

main
