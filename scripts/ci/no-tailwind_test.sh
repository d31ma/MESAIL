#!/usr/bin/env bash
set -euo pipefail

checker() { echo "$(cd "$(dirname "$0")" && pwd)/no-tailwind.sh"; }

fixture() {
  local folder="$1" html="$2" css="$3"
  rm -rf "$folder" && mkdir -p "$folder/components/a/b"
  echo "$html" > "$folder/components/a/b/tac.html"
  echo "$css" > "$folder/components/a/b/tac.css"
}

expect() {
  local wanted="$1" name="$2" folder="$3" got=pass
  "$(checker)" "$folder" > /dev/null 2>&1 || got=fail
  [ "$got" = "$wanted" ] || { echo "no-tailwind test: $name: wanted $wanted, got $got"; exit 1; }
  echo "ok: $name"
}

main() {
  local work
  work="$(mktemp -d)"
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
  rm -rf "$work"
}

main
