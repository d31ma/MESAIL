#!/usr/bin/env bash
# shellcheck shell=bash

work_folder_remove_on_exit() {
  WORK_FOLDER="$1"
  trap 'rm -rf "$WORK_FOLDER"' EXIT
}
