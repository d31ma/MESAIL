#!/usr/bin/env bash

shared_tools_missing() {
  local tool
  for tool in jq python3 node; do
    command -v "$tool" > /dev/null 2>&1 || echo "$tool"
  done
}

shared_tools_ready() {
  local missing
  missing="$(shared_tools_missing)"
  [ -z "$missing" ] && return 0
  echo "gates: the shared checks need ${missing//$'\n'/ } on the PATH; install it first" >&2
  return 1
}
