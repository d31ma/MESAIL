#!/usr/bin/env bash
set -euo pipefail

folder="$(cd "$(dirname "$0")" && pwd)"
scratch="$(mktemp -d)"
trap 'rm -r "$scratch"' EXIT
# shellcheck source-path=SCRIPTDIR
source "$folder/duvay.sh"

failed() {
  echo "FAIL: $1"
  exit 1
}

fresh_app() {
  local output="$scratch/$1/shared/vendor/duvay" name
  mkdir -p "$output"
  for name in duvay-mesail.js duvay-mesail.css duvay-layout.css; do
    echo "$1 $name" >"$output/$name"
  done
  printf '{"name": "kept", "tac": {"scripts": ["/shared/vendor/duvay/duvay-mesail.js"], "names": {"words": ["kept"]}, "styleSources": {"/shared/styles/app.css": {"kind": "foundation"}, "/shared/vendor/duvay/duvay-mesail.css": {"sha256": "stale"}}}}\n' >"$scratch/$1/manifest.json"
}

field() {
  jq -r "$2" "$scratch/$1/manifest.json"
}

settle() {
  update_manifest "$scratch/$1/manifest.json" "$scratch/$1/shared/vendor/duvay" "$2"
}

fresh_app written
settle written build >/dev/null || failed "the build did not write the manifest"
[ "$(field written '.tac.styleSources["/shared/vendor/duvay/duvay-mesail.css"].sha256')" = "$(sha256_of "$scratch/written/shared/vendor/duvay/duvay-mesail.css")" ] || failed "the style checksum was not written"
[ "$(field written '.tac.scriptSources["/shared/vendor/duvay/duvay-mesail.js"].sha256')" = "$(sha256_of "$scratch/written/shared/vendor/duvay/duvay-mesail.js")" ] || failed "the script checksum was not written"
[ "$(field written '.name + " " + .tac.names.words[0] + " " + .tac.styleSources["/shared/styles/app.css"].kind')" = "kept kept foundation" ] || failed "another manifest value changed"
settle written check >/dev/null || failed "the check refused a current manifest"

fresh_app stale
if message="$(settle stale check 2>&1)"; then failed "the check accepted a stale manifest"; fi
case "$message" in
  *"$scratch/stale/manifest.json"*duvay.sh*) ;;
  *) failed "the message does not name the manifest: $message" ;;
esac
[ "$(field stale '.tac.styleSources["/shared/vendor/duvay/duvay-mesail.css"].sha256')" = stale ] || failed "the check changed the manifest"
echo "duvay_test: passed"
