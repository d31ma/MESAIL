#!/usr/bin/env bash
set -euo pipefail

folder="$(cd "$(dirname "$0")" && pwd)"
scratch="$(mktemp -d)"
trap 'rm -r "$scratch"' EXIT

check_line() {
  printf '%s\n' "$1" >"$scratch/page.md"
  "$folder/old-names.sh" "$scratch/page.md" >/dev/null 2>&1
}

refused() {
  ! check_line "$1" || { echo "FAIL: accepted: $1"; exit 1; }
}

accepted() {
  check_line "$1" || { echo "FAIL: refused: $1"; exit 1; }
}

refused 'Run `ty test` first.'
refused 'TACHYON'"'"'s prelude sends it.'
refused 'one FYLO process per root'
refused 'every FYLO-owning slice'
refused 'a Yon app and the Tac apps'
refused 'the old `fylo`.'
refused 'a "FYLO process" is slow'
refused 'the FYLO layout holds it'
refused 'the worker keeps running under `ty start`'
refused 'the files stay under `fylo` for a day'
refused 'every app'"'"'s `fylo root` step and "fylo image attach"'
refused 'it writes `<UTC time> fylo-start pid=<pid>` to `fylo-trace-<pid>.log`'
refused 'it does not stay as a zombie under `ty` (start it with setsid)'
refused 'DOMAIN.md "FYLO layout" and one FYLO process'
accepted 'Run `yckr --k test` first; KYCKR, KWYCKR, BYCKR and YCKR.'
accepted 'MESAIL_FYLO_ROOT, FYLO_LEASE_HEARTBEAT_SECONDS and x-tachyon-request-id'
accepted 'slices FYLO-TXN2, TAC-ST2 and error TY2022'
accepted 'scripts/fylo-image.sh, tac.html and /Developer/Tools/fylo-26.45.07/fylo'
accepted 'TACHYON ADR 0113 and the slot `tachyon-build`'
accepted 'mesail-fylo-test.sparsebundle and `fylo-write-rates-atlas.md`'
accepted 'notes in `tachyon-st2-pin-bump-notes.md`'
accepted 'the user chose "FYLO folders on ATLAS (Rec.)" for DOMAIN.md "FYLO layout"'
accepted $'it reports "FYLO operation\n  failed (EROOTLOCKED)" (diagnostic 2160)'
accepted '`SettingsReader` reads under `yon`'
"$folder/old-names.sh" >/dev/null || { "$folder/old-names.sh" || true; exit 1; }
floci_readme="$folder/../../deploy/floci/README.md"
"$folder/old-names.sh" "$floci_readme" >/dev/null || { "$folder/old-names.sh" "$floci_readme" || true; exit 1; }
echo "old-names_test: passed"
