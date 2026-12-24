#!/usr/bin/env bash
# shellcheck shell=bash

dkim_selector() {
  jq -r '.directory.dkimselector // "mesail"' "$(mesail_root)/apps/directory/server/application.json"
}

dkim_variable() {
  local domain="$1" prefix
  prefix="$(jq -r '.mailout.secretprefix' "$(mesail_root)/apps/mail-out/server/application.json")"
  echo "${prefix}DKIM_${domain}_$(dkim_selector)" | tr '[:lower:]' '[:upper:]' | tr -c '[:upper:][:digit:]_\n' '_'
}

dkim_public_record() {
  printf 'v=DKIM1; k=ed25519; p=%s' "$(openssl pkey -pubout -outform DER | tail -c 32 | base64)"
}
