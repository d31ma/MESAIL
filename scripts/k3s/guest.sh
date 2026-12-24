#!/usr/bin/env bash
# shellcheck shell=bash

namespace() {
  echo "${MESAIL_K3S_NAMESPACE:-develop}"
}

lima_folder() {
  echo "${LIMA_HOME:-/Volumes/HANGAR/mesail/lima}/mesail"
}

kubectl_on_node() {
  timeout 60 ssh -F "$(lima_folder)/ssh.config" -o ControlPath=none lima-mesail \
    "sudo k3s kubectl -n $(namespace) $*" 2> /dev/null
}
