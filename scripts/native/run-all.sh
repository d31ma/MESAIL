#!/usr/bin/env bash
set -euo pipefail
# shellcheck source-path=SCRIPTDIR/../floci
. "$(dirname "$0")/../floci/common.sh"
# shellcheck source-path=SCRIPTDIR
. "$(dirname "$0")/keycloak.sh"
# shellcheck source-path=SCRIPTDIR/../ci
. "$(dirname "$0")/../ci/tool-lock.sh"

usage() {
  cat << 'TEXT'
Usage: scripts/native/run-all.sh [--up | --down] [app ...]

Starts every Yon app (or the named ones) with `kyckr serve` and `kwyckr start`
(scripts/start-pair.sh) on this Mac, the Tac
apps as static files, the Mesail router on one origin and the calls server
(MESAIL_CALLS_URL, with a test call key made for the run), then runs the
blackbox tests in tests/blackbox against it and stops everything. The tests
run one at a time (in file order), and the fixture people sign in again
before a test whenever their tokens are 30 s old or more (tokens last 60 s;
scripts/floci/test.sh renews them before each test file).

  --up      start and keep running; prints MESAIL_BASE_URL (stop with --down)
  --tokens  write fresh tokens for the running --up stack (they last 60 s)
  --down    stop what --up started

Settings (environment):
  MESAIL_OWNER        your slice, for example slice-m3 (lock owner, data roots, logs)
  MESAIL_GOCACHE      the Go build cache (default on macOS: ~/Library/Caches/go-build-mesail,
                      a local disk (on this Mac a link to HANGAR), not the ANVIL NFS link of ~/Library/Caches/go-build)
  MESAIL_TEST_RUN     go test -run filter for tests/blackbox: one go test run with one set of
                      tokens, instead of one run per test
  MESAIL_SKIP_STATIC  1 skips the Tac bundles
  MESAIL_KEYCLOAK     native (default): start Keycloak 26.8.2 natively with the realm mesail
                      and its dev people (ana, bo, eve, carol, operator), seed the directory
                      (domains and people from deploy/floci/stack.json), then write the tokens
                      file (tokens from identity's sign-in); none: skip
  MESAIL_ROUTER_PASSTHROUGH  extra routes for the router, for example the realtime gateway:
                      /api/v1/realtime/socket=http://127.0.0.1:8116,/api/v1/realtime/stream=http://127.0.0.1:8116
  MESAIL_TOKENS_FILE  where the tokens go (default ~/Developer/AtlasFylo/mesail/<owner>/tokens.env,
                      mode 600); with MESAIL_KEYCLOAK=none, a file you made to load instead
  MESAIL_SECRETS_FILE NAME=value secrets (as in .env.example); generated per run when unset.
                      Each app gets the ones it uses in its process environment, unless its own .env
                      sets them.
  MESAIL_ROUTER_RATE_LIMIT  sign-ins per minute per address at the router (default 3000 here, as the Floci scripts: the blackbox suite sends over 1000 in a minute)
  MESAIL_KEYCLOAK_REBUILD  1 rebuilds the shared native Keycloak before the run (see below)
  MESAIL_KEYCLOAK_TOOLS    the native Keycloak folder (default ~/Developer/Tools/mesail-keycloak)

Shared native Keycloak: built once into MESAIL_KEYCLOAK_TOOLS and used by every
slice's native run. Rebuild it after a change in deploy/keycloak/dev,
deploy/keycloak/providers or deploy/keycloak/conf (for example PK1's passkey
provider): MESAIL_KEYCLOAK_REBUILD=1 scripts/native/run-all.sh. Rebuild only
when no other native run is using it; the run refuses while a Keycloak from
that folder is running. A run warns when the folder was built from other
deploy/keycloak files. Realm changes (deploy/keycloak/realm) need no rebuild:
each run imports the realm from the checkout.

Data roots: <mount>/<owner>/native/<service> (emptied at each start), where <mount> is the
test image mount point.
MESAIL_BYCKR_IMAGE_MOUNT and MESAIL_BYCKR_IMAGE (as in scripts/byckr-image.sh) name another mount point
and image file for the test image; the run needs that image attached and never attaches or detaches it.
Logs: ~/Library/Logs/local/MESAIL/<owner>/native-<time>/
TEXT
}

kwyckr_binary() {
  echo "${MESAIL_KWYCKR:-$HOME/Developer/Tools/kwyckr-$(tool_lock_version kwyckr)/kwyckr}"
}

kyckr_binary() {
  echo "${MESAIL_KYCKR:-$HOME/Developer/Tools/kyckr-$(tool_lock_version kyckr)/kyckr}"
}

engine_path() {
  echo "$(byckr_folder):$(dirname "$(kwyckr_binary)"):$(dirname "$(kyckr_binary)")"
}

byckr_folder() {
  echo "${MESAIL_BYCKR_DIR:-$HOME/Developer/Tools/byckr-$(tool_lock_version byckr)}"
}

atlas_image() {
  echo "${MESAIL_BYCKR_IMAGE_MOUNT:-$HOME/Developer/AtlasFylo/mesail}"
}

atlas_image_file() {
  echo "${MESAIL_BYCKR_IMAGE:-/Volumes/HANGAR/mesail-test/mesail-fylo-test.sparsebundle}"
}

run_folder() {
  echo "${TMPDIR:-/tmp}/mesail-native/$MESAIL_OWNER"
}

data_folder() {
  echo "$(atlas_image)/$MESAIL_OWNER/native"
}

inside_lock() {
  local holder="${MAC_HEAVY_JOB##* pid=}"
  [[ "$holder" =~ ^[0-9]+$ ]] && kill -0 "$holder" 2> /dev/null
}

heavy_job() {
  if inside_lock; then "$@"; return; fi
  MAC_HEAVY_COORDINATOR=caduceus-build "$HOME/.local/bin/mac-heavy" --owner "$MESAIL_OWNER" -- "$@"
}

check_atlas_image() {
  if mount | grep -q " on $(atlas_image) "; then return 0; fi
  echo "The test disk image is not attached. Attach it (it is shared; never detach it):"
  echo "  diskutil image attach --mountOptions nobrowse --mountPoint $(atlas_image) $(atlas_image_file)"
  return 1
}

free_port() {
  python3 -c 'import socket; s = socket.socket(); s.bind(("127.0.0.1", 0)); print(s.getsockname()[1]); s.close()'
}

yon_apps() {
  if [ "$#" -gt 0 ]; then printf '%s\n' "$@"; return; fi
  find "$(mesail_root)/apps" -mindepth 3 -maxdepth 3 -path '*/server/application.json' | awk -F/ '{print $(NF-2)}' | sort
}

owns_byckr() {
  [ "$(jq -r --arg name "$1" '.services[] | select(.name == $name) | .byckr' "$(mesail_stack_file)")" = true ]
}

copy_app() {
  local app="$1"
  mkdir -p "$(run_folder)/apps/$app"
  rsync -a --delete --exclude .tachyon --exclude dist --exclude .env --exclude application.local.json --exclude application.test.json "$(mesail_root)/apps/$app/" "$(run_folder)/apps/$app/"
}

app_root_of() {
  mkdir -p "$(data_folder)/$1"
  cd "$(data_folder)/$1" && pwd -P
}

point_copy_at_this_run() {
  local app="$1" file
  file="$(run_folder)/apps/$app/server/application.json"
  sed -E -i '' -e "s#\"/mnt/data/$app\"#\"$(app_root_of "$app")\"#g" \
    -e "s#\"dnsresolver\": *\"[^\"]*\"#\"dnsresolver\": \"http://directory.localhost:$(router_port)/_dev/dns-query\"#" "$file"
  "$(mesail_root)/deploy/lambda/rewrite-config.sh" "$file" "$(native_keycloak_url)" "port:$(router_port)"
}

router_port() {
  cat "$(run_folder)/router-port"
}

profile_file() {
  echo "$(run_folder)/apps/$1/server/application.native.json"
}

set_property() {
  local file
  file="$(profile_file "$1")"
  jq --arg path "$2" --arg value "$3" 'setpath($path | split("."); $value)' "$file" > "$file.new"
  mv "$file.new" "$file"
}

add_datasource() {
  local app="$1"
  point_copy_at_this_run "$app"
  if ! owns_byckr "$app"; then return 0; fi
  set_property "$app" datasource.url "$(app_root_of "$app")"
}

write_profile() {
  local app="$1"
  printf '{ "server": { "host": "127.0.0.1", "port": %s } }\n' "$(app_port "$app")" > "$(profile_file "$app")"
  add_datasource "$app"
  add_blob_store "$app"
  add_settings "$app"
  add_secrets "$app"
}

has_secret() {
  grep -qs "^$2=." "$(secrets_file "$1")" "$(run_folder)/apps/$1/.env"
}

secret_profiles() {
  if [ -f "$(run_folder)/apps/$1/server/application.secrets.json" ]; then echo "native,secrets"; return; fi
  echo native
}

previous_profile() {
  if has_secret "$1" "$2" && [ -f "$(run_folder)/apps/$1/server/application.$3.json" ]; then echo ",$3"; fi
}

signing_profile() {
  previous_profile "$1" IDENTITY_SIGNING_PREVIOUS rotation
}

service_secret_profile() {
  previous_profile "$1" SERVICE_CLIENT_PREVIOUS secretrotation
}

base_profiles() {
  echo "$(secret_profiles "$1")$(signing_profile "$1")$(service_secret_profile "$1")"
}

call_profiles() {
  if has_secret "$1" REALTIME_CALLS_PREVIOUS; then echo calls,rotation; return; fi
  echo calls
}

profile_list() {
  if has_secret "$1" REALTIME_CALLS_KEY; then echo "$(base_profiles "$1"),$(call_profiles "$1")"; return; fi
  base_profiles "$1"
}

router_base() {
  echo "http://127.0.0.1:$(cat "$(run_folder)/router-port")"
}

copy_env_file() {
  local app="$1"
  : > "$(run_folder)/apps/$app/.env"
  chmod 600 "$(run_folder)/apps/$app/.env"
  if [ ! -f "$(mesail_root)/apps/$app/.env" ]; then return 0; fi
  cat "$(mesail_root)/apps/$app/.env" >> "$(run_folder)/apps/$app/.env"
}

secrets_file() {
  echo "$(run_folder)/secret-env/$1.env"
}

add_secrets() {
  local app="$1" line
  mesail_load_secrets
  mkdir -p "$(run_folder)/secret-env"
  : > "$(secrets_file "$app")"
  chmod 600 "$(secrets_file "$app")"
  while read -r line; do
    if grep -q "^${line%%=*}=" "$(run_folder)/apps/$app/.env"; then continue; fi
    echo "$line" >> "$(secrets_file "$app")"
  done < <(mesail_app_secrets "$(run_folder)/apps/$app")
}

load_app_secrets() {
  set -a
  # shellcheck disable=SC1090
  . "$(secrets_file "$1")"
  set +a
}

add_settings() {
  local app="$1" file
  file="$(profile_file "$app")"
  jq --slurpfile stack "$(mesail_stack_file)" --arg app "$app" '. * ($stack[0].appSettings[$app] // {})' "$file" > "$file.new"
  mv "$file.new" "$file"
}

use_secrets() {
  if [ -n "${MESAIL_SECRETS_FILE:-}" ]; then return 0; fi
  MESAIL_SECRETS_FILE="$(run_folder)/secrets"
  mv "$(mesail_generate_secrets)" "$MESAIL_SECRETS_FILE"
  export MESAIL_SECRETS_FILE
}

blob_folder() {
  echo "$(data_folder)/blobs"
}

blob_secret() {
  mesail_load_secrets
  echo "$MESAIL_LINK_SECRET"
}

secret_folder() {
  echo "$(data_folder)/secrets"
}

dkim_selector() {
  jq -r '.directory.dkimselector // "mesail"' "$(mesail_root)/apps/directory/server/application.json"
}

make_dkim_key() {
  local domain="$1" file
  file="$(secret_folder)/dkim/$domain/$(dkim_selector).pem"
  mkdir -p "$(dirname "$file")"
  (umask 077 && openssl genpkey -algorithm RSA -pkeyopt rsa_keygen_bits:2048 -out "$file" 2> /dev/null)
  echo "test DKIM key for $domain (selector $(dkim_selector)) in the run's secrets folder"
}

make_dkim_keys() {
  local domain
  mkdir -p "$(secret_folder)"
  chmod 700 "$(secret_folder)"
  for domain in $(mesail_stack '.hostedDomains[]'); do
    make_dkim_key "$domain"
  done
}

point_mail_out() {
  local file
  file="$(run_folder)/apps/mail-out/server/application.json"
  jq --arg blobs "$(cd "$(blob_folder)" && pwd -P)" --arg secrets "$(cd "$(secret_folder)" && pwd -P)" \
    '.mailout.blobfolder = $blobs | .mailout.secretfolder = $secrets' "$file" > "$file.new"
  mv "$file.new" "$file"
}

add_mail_in_blobs() {
  set_property mail-in mailin.blobs.adapter local
  set_property mail-in mailin.blobs.folder "$(cd "$(blob_folder)" && pwd -P)"
  set_property mail-in mailin.blobs.link.base "$(router_base)/blobs"
}

add_mail_blobs() {
  local app="$1"
  mkdir -p "$(blob_folder)"
  case "$app" in
    mail-out) point_mail_out ;;
    mail-in) add_mail_in_blobs ;;
  esac
}

gateway_port() {
  cat "$(run_folder)/gateway-$1-port"
}

add_gateway_address() {
  local app="$1"
  if [ "$app" != realtime ]; then return 0; fi
  set_property realtime realtime.gateway.url "http://127.0.0.1:$(gateway_port manage)"
}

realtime_upstream() {
  sed -n 's/^realtime=//p' "$(run_folder)/upstreams"
}

start_gateway() {
  if [ -z "$(realtime_upstream)" ]; then echo "realtime is not running; no gateway"; return 0; fi
  (cd "$(mesail_root)/edge/realtime" && GOFLAGS="${GOFLAGS:-} -buildvcs=false" go build -o "$(run_folder)/realtime-gateway" .)
  mesail_load_secrets
  MESAIL_REALTIME_GATEWAY_SECRET="$MESAIL_REALTIME_GATEWAY_SECRET" MESAIL_REALTIME_BACKEND="$(realtime_upstream)" \
    MESAIL_REALTIME_ORIGINS="$(router_base)" MESAIL_REALTIME_LISTEN="127.0.0.1:$(gateway_port public)" \
    MESAIL_REALTIME_MANAGE_LISTEN="127.0.0.1:$(gateway_port manage)" \
    "$(run_folder)/realtime-gateway" > "$(mesail_log_dir)/realtime-gateway.log" 2>&1 &
  echo "$!" >> "$(run_folder)/pids"
  echo "realtime gateway on 127.0.0.1:$(gateway_port public), management 127.0.0.1:$(gateway_port manage) (pid $!)"
}

calls_port() {
  cat "$(run_folder)/calls-$1-port"
}

calls_url() {
  echo "http://127.0.0.1:$(calls_port http)"
}

calls_answers() {
  curl --fail --silent "$(calls_url)/api/v1/calls/live" > /dev/null
}

start_calls() {
  if [ -z "$(realtime_upstream)" ]; then echo "realtime is not running; no calls server"; return 0; fi
  (cd "$(mesail_root)/edge/calls" && GOFLAGS="${GOFLAGS:-} -mod=vendor -buildvcs=false" go build -o "$(run_folder)/calls" .)
  MESAIL_CALLS_KEYS_URL="$(router_base)/api/v1/realtime/calls/keys" MESAIL_CALLS_LISTEN="127.0.0.1:$(calls_port http)" \
    MESAIL_CALLS_MEDIA_LISTEN="127.0.0.1:$(calls_port media)" "$(run_folder)/calls" > "$(mesail_log_dir)/calls.log" 2>&1 &
  echo "$!" >> "$(run_folder)/pids"
  echo "export MESAIL_CALLS_URL=$(calls_url)" >> "$(run_folder)/env"
  echo "calls on $(calls_url) (pid $!)"
  mesail_wait_for calls 30 calls_answers
}

passthrough_routes() {
  local own="" public
  if [ -n "$(realtime_upstream)" ]; then
    public="http://127.0.0.1:$(gateway_port public)"
    own="/api/v1/realtime/socket=$public,/api/v1/realtime/stream=$public"
  fi
  echo "$own${MESAIL_ROUTER_PASSTHROUGH:+,$MESAIL_ROUTER_PASSTHROUGH}" | sed 's/^,//'
}

add_blob_store() {
  local app="$1"
  add_gateway_address "$app"
  add_mail_blobs "$app"
  if [ "$app" != attachments ]; then return 0; fi
  mkdir -p "$(blob_folder)"
  set_property "$app" attachments.adapter local
  set_property "$app" attachments.folder "$(cd "$(blob_folder)" && pwd -P)"
  set_property "$app" attachments.link.base "$(router_base)/blobs"
  set_property "$app" attachments.messaging "$(router_base)"
}

prepare_app() {
  local app="$1"
  copy_app "$app"
  copy_env_file "$app"
  write_profile "$app"
  "$(kwyckr_binary)" bundle "$(run_folder)/apps/$app"
}

prepare_apps() {
  local app failed=0
  for app in "$@"; do
    prepare_app "$app" > "$(mesail_log_dir)/prepare-$app.log" 2>&1 &
  done
  wait || failed=1
  for app in "$@"; do
    tail -3 "$(mesail_log_dir)/prepare-$app.log" | sed "s/^/$app: /"
  done
  return "$failed"
}

app_port() {
  cat "$(run_folder)/port-$1"
}

choose_app_ports() {
  local app
  for app in "$@"; do
    free_port > "$(run_folder)/port-$app"
  done
}

start_app() {
  local app="$1" port pair
  port="$(app_port "$app")"
  pair="$(mesail_root)/scripts/start-pair.sh"
  (cd "$(run_folder)/apps/$app" && load_app_secrets "$app" && PATH="$(engine_path):$PATH" \
    exec "$pair" "$(run_folder)/apps/$app" --port "$port" --profile "$(profile_list "$app")") > "$(mesail_log_dir)/app-$app.log" 2>&1 &
  echo "$!" >> "$(run_folder)/pids"
  echo "$app $!" >> "$(run_folder)/servers"
  echo "$app=http://127.0.0.1:$port" >> "$(run_folder)/upstreams"
  echo "$app: kyckr and kwyckr started on port $port (pid $!, log app-$app.log)"
}

hash_inline_scripts() {
  (cd "$(mesail_root)/deploy/router" && GOFLAGS="${GOFLAGS:-} -buildvcs=false" go run . csp-hashes "$1")
}

bundle_static_app() {
  local app="$1" prefix="$2"
  copy_app "$app"
  if "$(kwyckr_binary)" bundle "$(run_folder)/apps/$app" --target web; then
    hash_inline_scripts "$(run_folder)/apps/$app/dist/web"
    echo "$prefix=$(run_folder)/apps/$app/dist/web" >> "$(run_folder)/static"
    return 0
  fi
  echo "warning: $app did not bundle; its pages are not served"
}

bundle_static_apps() {
  local app prefix
  : > "$(run_folder)/static"
  if [ "${MESAIL_SKIP_STATIC:-0}" = 1 ]; then echo "Tac bundles skipped (MESAIL_SKIP_STATIC=1)"; return; fi
  while read -r app prefix; do
    mesail_step "bundle-$app" bundle_static_app "$app" "$prefix"
  done < <(mesail_stack '.staticApps[] | "\(.app) \(.prefix)"')
}

joined() {
  paste -sd, "$1"
}

dev_dns_settings() {
  local directory
  directory="$(mesail_root)/apps/directory/server/application.json"
  if [ ! -f "$directory" ]; then return 0; fi
  echo "MESAIL_ROUTER_DEV_DNS_DOMAINS=$(mesail_stack '.hostedDomains | join(",")')"
  echo "MESAIL_ROUTER_DEV_DNS_MAIL_HOST=$(jq -r '.directory.mailhost' "$directory")"
  echo "MESAIL_ROUTER_DEV_DNS_SPF=$(jq -r '.directory.spfmechanism' "$directory")"
}

blob_settings() {
  if ! grep -qE '^(attachments|mail-in) ' "$(run_folder)/servers"; then return 0; fi
  echo "MESAIL_ROUTER_BLOBS_FOLDER=$(cd "$(blob_folder)" && pwd -P)"
  echo "MESAIL_ROUTER_BLOBS_BASE=$(router_base)/blobs"
  echo "MESAIL_ROUTER_BLOBS_SECRET=$(blob_secret)"
}

start_router() {
  local settings
  (cd "$(mesail_root)/deploy/router" && GOFLAGS="${GOFLAGS:-} -buildvcs=false" go build -o "$(run_folder)/mesail-router" .)
  read -ra settings <<< "$({ blob_settings; dev_dns_settings; } | tr '\n' ' ')"
  env ${settings[@]+"${settings[@]}"} MESAIL_ROUTER_LISTEN="127.0.0.1:$(cat "$(run_folder)/router-port")" \
    MESAIL_ROUTER_UPSTREAMS="$(joined "$(run_folder)/upstreams")" MESAIL_ROUTER_STATIC_FOLDERS="$(joined "$(run_folder)/static")" \
    MESAIL_ROUTER_RATE_LIMIT="${MESAIL_ROUTER_RATE_LIMIT:-3000}" MESAIL_ROUTER_PASSTHROUGH="$(passthrough_routes)" \
    "$(run_folder)/mesail-router" > "$(mesail_log_dir)/router.log" 2>&1 &
  echo "$!" >> "$(run_folder)/pids"
  echo "export MESAIL_BASE_URL=$(router_base)" > "$(run_folder)/env"
  echo "router on $(router_base) (pid $!)"
}

service_answers() {
  curl --fail --silent "$1/api/v1/$2/health" > /dev/null
}

wait_for_app() {
  local base="$1" app="$2" pid="$3" waited=0
  until service_answers "$base" "$app"; do
    if ! kill -0 "$pid" 2> /dev/null; then echo "$app stopped:"; tail -20 "$(mesail_log_dir)/app-$app.log"; return 1; fi
    if [ "$waited" -ge "$(start_seconds)" ]; then echo "timed out after $waited s waiting for $app"; return 1; fi
    sleep 1
    waited=$((waited + 1))
  done
  echo "$app answers after ${waited} s"
}

start_seconds() {
  echo "${MESAIL_START_SECONDS:-180}"
}

router_answers() {
  curl --fail --silent "$1/_router/ready" > /dev/null
}

wait_for_services() {
  local base app
  base="$(sed -n 's/^export MESAIL_BASE_URL=//p' "$(run_folder)/env")"
  mesail_wait_for router 30 router_answers "$base"
  while read -r app pid; do
    wait_for_app "$base" "$app" "$pid" || echo "warning: $app did not start; its tests fail"
  done < "$(run_folder)/servers"
}

reset_data() {
  rm -rf "$(data_folder)"
  mkdir -p "$(data_folder)"
}

start_all() {
  local app
  check_atlas_image
  stop_all
  rm -rf "$(run_folder)"
  mkdir -p "$(run_folder)"
  : > "$(run_folder)/pids"
  : > "$(run_folder)/upstreams"
  : > "$(run_folder)/servers"
  free_port > "$(run_folder)/router-port"
  free_port > "$(run_folder)/gateway-public-port"
  free_port > "$(run_folder)/gateway-manage-port"
  free_port > "$(run_folder)/calls-http-port"
  free_port > "$(run_folder)/calls-media-port"
  use_secrets
  reset_data
  mesail_step dkim-keys make_dkim_keys
  launch_keycloak
  # shellcheck disable=SC2046
  choose_app_ports $(yon_apps "$@")
  # shellcheck disable=SC2046
  mesail_step prepare-apps prepare_apps $(yon_apps "$@")
  for app in $(yon_apps "$@"); do
    mesail_step "start-$app" start_app "$app"
  done
  bundle_static_apps
  mesail_step start-gateway start_gateway
  mesail_step start-router start_router
  mesail_step wait-services wait_for_services
  mesail_step start-calls start_calls
  finish_keycloak
  cat "$(run_folder)/env"
}

stop_all() {
  local pid
  if [ ! -f "$(run_folder)/pids" ]; then return 0; fi
  while read -r pid; do
    kill "$pid" 2> /dev/null || true
  done < "$(run_folder)/pids"
  rm -f "$(run_folder)/pids"
  echo "stopped the native Mesail of $MESAIL_OWNER"
}

launch_keycloak() {
  if ! keycloak_wanted; then echo "no Keycloak (MESAIL_KEYCLOAK=${MESAIL_KEYCLOAK})"; return 0; fi
  mesail_step keycloak-build build_keycloak
  mesail_step keycloak-start start_keycloak
}

finish_keycloak() {
  if ! keycloak_wanted; then return 0; fi
  mesail_step keycloak-wait mesail_wait_for Keycloak 300 keycloak_answers
  mesail_step seed-directory seed_directory
  mesail_step tokens write_tokens
  mesail_step scheduler start_scheduler
}

native_schedule_paths() {
  local path
  for path in $(mesail_stack '.schedules[] | select(.native) | .path'); do
    if grep -q "^$(echo "$path" | cut -d/ -f4) " "$(run_folder)/servers"; then echo "$path"; fi
  done | paste -sd, -
}

start_scheduler() {
  local paths
  paths="$(native_schedule_paths)"
  if [ -z "$paths" ]; then echo "no scheduled route to call"; return 0; fi
  mesail_load_secrets
  MESAIL_SCHEDULER_TOKEN_URL="$(router_base)/api/v1/identity/service-token" \
    MESAIL_SCHEDULER_CLIENT_SECRET="$MESAIL_SERVICE_CLIENT_SECRET" MESAIL_SCHEDULER_BASE="$(router_base)" \
    MESAIL_SCHEDULER_PATHS="$paths" MESAIL_SCHEDULER_SECONDS="${MESAIL_SCHEDULE_SECONDS:-$(mesail_stack .nativeScheduleSeconds)}" \
    "$(mesail_root)/deploy/lambda/scheduler.sh" > "$(mesail_log_dir)/scheduler.log" 2>&1 &
  echo "$!" >> "$(run_folder)/pids"
  echo "scheduler for $paths (pid $!, log scheduler.log)"
}

use_tokens() {
  if [ ! -f "$(tokens_file)" ]; then echo "no tokens file: tests that need a token skip"; return 0; fi
  # shellcheck disable=SC1090
  . "$(tokens_file)"
}

load_tokens() {
  mesail_step tokens write_tokens
  use_tokens
}

token_refresh_seconds() {
  echo 30
}

token_age_seconds() {
  echo $(($(date +%s) - $(stat -f %m "$(tokens_file)")))
}

tokens_are_fresh() {
  [ -f "$(tokens_file)" ] && [ "$(token_age_seconds)" -lt "$(token_refresh_seconds)" ]
}

renew_old_tokens() {
  if tokens_are_fresh; then return 0; fi
  mesail_step tokens write_tokens
}

fresh_tokens() {
  export MESAIL_SECRETS_FILE="${MESAIL_SECRETS_FILE:-$(run_folder)/secrets}"
  write_tokens
}

go_blackbox() {
  # shellcheck disable=SC1091
  . "$(run_folder)/env"
  (cd "$(mesail_root)/tests/blackbox" && GOFLAGS="${GOFLAGS:-} -buildvcs=false" \
    go test -tags blackbox -count=1 -v -run "$1" ./...)
}

blackbox_tests() {
  grep -ho '^func Test[A-Za-z0-9_]*' "$(mesail_root)"/tests/blackbox/*_test.go | sed 's/^func //'
}

run_test() {
  local name="$1"
  echo "=== test $name $(date +%H:%M:%S)"
  renew_old_tokens
  use_tokens
  go_blackbox "^${name}\$"
}

report_failed_tests() {
  if [ "$#" -eq 0 ]; then echo "=== every blackbox test passed"; return 0; fi
  echo "=== blackbox tests that failed ($#): $*"
  return 1
}

run_every_test() {
  local name failed=()
  for name in $(blackbox_tests); do
    run_test "$name" || failed+=("$name")
  done
  report_failed_tests ${failed[@]+"${failed[@]}"}
}

run_filter() {
  load_tokens
  go_blackbox "$MESAIL_TEST_RUN"
}

run_blackbox() {
  if [ -n "${MESAIL_TEST_RUN:-}" ]; then run_filter; return; fi
  run_every_test
}

start_test_stop() {
  trap stop_all EXIT
  start_all "$@"
  mesail_step blackbox run_blackbox
}

main() {
  export MESAIL_OWNER="${MESAIL_OWNER:-native}"
  export MESAIL_LOG_DIR="${MESAIL_LOG_DIR:-$HOME/Library/Logs/local/MESAIL/$MESAIL_OWNER/native-$(date +%Y%m%d-%H%M%S)}"
  mkdir -p "$MESAIL_LOG_DIR"
  mesail_load_settings
  case "${1:-}" in
    -h|--help) usage ;;
    --down) stop_all ;;
    --tokens) fresh_tokens ;;
    --up) shift; echo "native: logs in $(mesail_log_dir)"; heavy_job "$0" --start-only "$@" ;;
    --start-only) shift; start_all "$@" ;;
    --test-only) shift; start_test_stop "$@" ;;
    *) echo "native: logs in $(mesail_log_dir)"; heavy_job "$0" --test-only "$@" ;;
  esac
}

main "$@"
