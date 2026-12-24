#!/usr/bin/env bash
# shellcheck shell=bash

namespace() {
  echo "${MESAIL_K3S_NAMESPACE:-develop}"
}

lima_folder() {
  echo "${LIMA_HOME:-/Volumes/HANGAR/mesail/lima}/mesail"
}
