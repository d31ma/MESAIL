#!/bin/sh
set -eu

checksum_for() {
  case "$1" in
    arm64) echo "$2" ;;
    amd64) echo "$3" ;;
    *) echo "unsupported architecture: $1" >&2; return 1 ;;
  esac
}

download_checked() {
  url="$1" expected="$2" target="$3"
  echo "=== download $url"
  curl --fail --silent --show-error --location --retry 3 "$url" --output "$target"
  echo "$expected  $target" | sha256sum --check --strict
}

install_go() {
  architecture="$1"
  expected="$(checksum_for "$architecture" "$GO_SHA256_ARM64" "$GO_SHA256_AMD64")"
  download_checked "https://go.dev/dl/go${GO_VERSION}.linux-${architecture}.tar.gz" "$expected" /tmp/go.tar.gz
  tar -C /usr/local -xzf /tmp/go.tar.gz
  rm /tmp/go.tar.gz
}

install_local() {
  name="$1" expected="$2"
  [ -f "/tmp/int-tools/$name" ] || { echo "no file $name in the int-tools context (MESAIL_INT_TOOLS must be a folder that holds it)" >&2; return 1; }
  echo "=== local $name for an integration run (not the pin)"
  echo "$expected  /tmp/int-tools/$name" | sha256sum --check --strict
  install -m 755 "/tmp/int-tools/$name" "/usr/local/bin/$name"
}

install_engine() {
  name="$1" expected="$2" variable="$3"
  if [ -n "$expected" ]; then install_local "$name" "$expected"; return; fi
  echo "no $name build is pinned for linux: give a $name develop build (kwyckr from KWYCKR, kyckr from KYCKR) in the int-tools context ($variable and MESAIL_$variable)" >&2
  return 1
}

install_engines() {
  install_engine kwyckr "${INT_KWYCKR_SHA256:-}" INT_KWYCKR_SHA256
  install_engine kyckr "${INT_KYCKR_SHA256:-}" INT_KYCKR_SHA256
}

install_byckr() {
  architecture="$1"
  if [ -n "${INT_BYCKR_SHA256:-}" ]; then install_local byckr "$INT_BYCKR_SHA256"; return; fi
  expected="$(checksum_for "$architecture" "$BYCKR_SHA256_ARM64" "$BYCKR_SHA256_AMD64")"
  [ -n "$expected" ] || { echo "no BYCKR build is pinned for $architecture" >&2; return 1; }
  install_local byckr "$expected"
}

check_engine_versions() {
  echo "kwyckr $(kwyckr --version) (integration build)"
  echo "kyckr $(kyckr --version) (integration build)"
}

check_byckr_version() {
  if [ -n "${INT_BYCKR_SHA256:-}" ]; then echo "byckr $(byckr --version) (integration build)"; return; fi
  byckr --version | grep -F "$BYCKR_VERSION"
}

check_versions() {
  /usr/local/go/bin/go version | grep -F "go${GO_VERSION} "
  check_engine_versions
  check_byckr_version
  rm -rf /tmp/int-tools
}

main() {
  architecture="$(dpkg --print-architecture)"
  install_go "$architecture"
  install_engines
  install_byckr "$architecture"
  check_versions
}

main "$@"
