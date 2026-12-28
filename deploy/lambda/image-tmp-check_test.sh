#!/usr/bin/env bash
set -uo pipefail
# shellcheck source-path=SCRIPTDIR
source "$(cd "$(dirname "$0")/../../scripts/ci" && pwd)/work-folder.sh"

image_tmp_test_root() {
  cd "$(dirname "$0")/../.." && pwd
}

image_tmp_test_fail() {
  echo "FAIL $1: $2" >&2
  exit 1
}

image_tmp_test_make_docker() {
  mkdir -p "$1/bin"
  cat > "$1/bin/docker" <<'FAKE'
#!/bin/sh
case "$1" in
  create) echo fake-container ;;
  export) cat "$FAKE_TAR" ;;
  rm) ;;
esac
FAKE
  chmod 755 "$1/bin/docker"
}

image_tmp_test_make_tar() {
  python3 -I - "$1" "$2" << 'PYTHON'
import io, sys, tarfile
with tarfile.open(sys.argv[1], "w") as archive:
    for name, uid in (("etc/passwd", 0), ("tmp/mine", 10001), (sys.argv[2], 0)):
        if name == "-":
            continue
        info = tarfile.TarInfo(name)
        info.uid = uid
        archive.addfile(info, io.BytesIO())
PYTHON
}

image_tmp_test_cleanup_lines() {
  grep -n 'rm -rf .*/tmp\|find /tmp' "$(image_tmp_test_root)/Dockerfile"
}

image_tmp_test_dockerfile_removes_dot_entries() {
  local old
  old="$(image_tmp_test_cleanup_lines | grep 'rm -rf' || true)"
  if [ -n "$old" ]; then image_tmp_test_fail "dockerfile cleanup" "a rm list leaves dot entries: $old"; fi
  local count
  count="$(image_tmp_test_cleanup_lines | grep -c 'find /tmp -mindepth 1 -delete')"
  if [ "$count" -lt 3 ]; then image_tmp_test_fail "dockerfile cleanup" "expected find cleanup in the tools, lambda and realtime stages, found $count"; fi
  echo "ok   dockerfile cleanup removes every entry of /tmp ($count stages)"
}

image_tmp_test_check_result() {
  local name="$1" found="$2" expected="$3" folder code
  folder="$(mktemp -d "$WORK_FOLDER/XXXXXX")"
  image_tmp_test_make_docker "$folder"
  image_tmp_test_make_tar "$folder/image.tar" "$found"
  PATH="$folder/bin:$PATH" FAKE_TAR="$folder/image.tar" "$(image_tmp_test_root)/deploy/lambda/image-tmp-check.sh" some-image > "$folder/out" 2>&1
  code=$?
  rm -rf "$folder"
  if [ "$code" != "$expected" ]; then image_tmp_test_fail "$name" "expected rc $expected, got $code"; fi
  echo "ok   $name"
}

main() {
  work_folder_remove_on_exit "$(mktemp -d)"
  image_tmp_test_dockerfile_removes_dot_entries
  image_tmp_test_check_result "clean image passes" "-" 0
  image_tmp_test_check_result "root-owned dot folder fails" "tmp/.yckr/config.json" 1
  echo "image-tmp-check_test: all passed"
}

main "$@"
