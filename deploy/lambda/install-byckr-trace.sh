#!/bin/sh
set -eu

real_byckr() {
  echo /usr/local/lib/mesail/byckr.real
}

install_wrapper() {
  mv /usr/local/bin/byckr "$(real_byckr)"
  install -m 755 /usr/local/lib/mesail/byckr-trace.sh /usr/local/bin/byckr
  echo "byckr trace wrapper installed (MESAIL_BYCKR_TRACE=1, test image only)"
}

main() {
  if [ "$1" != 1 ]; then echo "byckr trace wrapper not installed (MESAIL_BYCKR_TRACE=$1)"; return 0; fi
  install_wrapper
}

main "$@"
