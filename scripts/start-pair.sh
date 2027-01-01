#!/bin/sh
set -eu

app=
port=0
host=
warm=0
profiles=
backend_pid=
frontend_pid=
forwarded=0
backend_log=
frontend_log=
frontend_forwarded=0
key_file=
address=
stopping=0

usage() {
  echo "usage: start-pair.sh <app folder> [--port <number>] [--host <address> --allow-non-loopback] [--warm] [--profile <name,name>]" >&2
  exit 2
}

fail() {
  echo "start-pair: $1" >&2
  exit 1
}

wait_tenths() {
  echo $((${MESAIL_START_TIMEOUT:-120} * 10))
}

read_arguments() {
  [ "$#" -gt 0 ] || usage
  app="$1"
  shift
  while [ "$#" -gt 0 ]; do
    case "$1" in
      --port) [ "$#" -ge 2 ] || usage; port="$2"; shift 2 ;;
      --host) [ "$#" -ge 2 ] || usage; host="$2"; shift 2 ;;
      --allow-non-loopback) shift ;;
      --warm) warm=1; shift ;;
      --profile) [ "$#" -ge 2 ] || usage; profiles="$2"; shift 2 ;;
      *) usage ;;
    esac
  done
  [ -d "$app" ] || fail "no app at $app"
}

require_engines() {
  command -v kyckr > /dev/null 2>&1 || fail "kyckr is not on the PATH"
  command -v kwyckr > /dev/null 2>&1 || fail "kwyckr is not on the PATH"
}

make_key_file() {
  key_file="$(mktemp)"
  chmod 600 "$key_file"
  head -c 32 /dev/urandom | base64 | tr '+/' '-_' | tr -d '=\n' > "$key_file"
}

profile_arguments() {
  if [ -z "$profiles" ]; then return 0; fi
  echo "--profile $profiles"
}

start_backend() {
  backend_log="$(mktemp)"
  # shellcheck disable=SC2046
  kyckr serve "$app" --production --key-file "$key_file" --port 0 $(profile_arguments) > "$backend_log" 2>&1 &
  backend_pid=$!
}

forward_new_bytes() {
  size=$(( $(wc -c < "$1") ))
  [ "$size" -gt "$2" ] || return 0
  tail -c "+$(($2 + 1))" "$1" | head -c "$((size - $2))" || true
}

forward_backend_output() {
  forward_new_bytes "$backend_log" "$forwarded"
  forwarded=$size
}

forward_frontend_output() {
  [ -n "$frontend_log" ] || return 0
  forward_new_bytes "$frontend_log" "$frontend_forwarded"
  frontend_forwarded=$size
}

backend_ready() {
  address="$(sed -n 's|.* ready at \(127\.0\.0\.1:[0-9][0-9]*\), waiting for a frontend.*|\1|p' "$backend_log" | head -1)"
  [ -n "$address" ]
}

wait_for_backend() {
  tenths=0
  while [ "$stopping" = 0 ] && ! backend_ready; do
    forward_backend_output
    kill -0 "$backend_pid" 2> /dev/null || return 1
    [ "$tenths" -lt "$(wait_tenths)" ] || return 1
    sleep 0.1
    tenths=$((tenths + 1))
  done
  forward_backend_output
}

start_frontend() {
  frontend_log="$(mktemp)"
  frontend_forwarded=0
  if [ -z "$host" ]; then
    kwyckr start "$app" --backend "http://$address" --key-file "$key_file" --port "$port" > "$frontend_log" 2>&1 &
  else
    kwyckr start "$app" --backend "http://$address" --key-file "$key_file" --port "$port" --host "$host" --allow-non-loopback > "$frontend_log" 2>&1 &
  fi
  frontend_pid=$!
}

frontend_ready() {
  grep -q ' ready at http' "$frontend_log"
}

frontend_unlinked() {
  grep -q ', no backend:' "$frontend_log"
}

restart_frontend() {
  echo "start-pair: kwyckr started with no backend, so it starts again" >&2
  stop_process "$frontend_pid"
  rm -f "$frontend_log"
  start_frontend
}

wait_for_frontend() {
  tenths=0
  while [ "$stopping" = 0 ] && kill -0 "$frontend_pid" 2> /dev/null; do
    if frontend_ready && ! frontend_unlinked; then return 0; fi
    [ "$tenths" -lt "$(wait_tenths)" ] || return 1
    if frontend_unlinked; then restart_frontend; fi
    sleep 0.1
    tenths=$((tenths + 1))
  done
}

keep_watching() {
  [ "$stopping" = 0 ] && kill -0 "$backend_pid" 2> /dev/null && kill -0 "$frontend_pid" 2> /dev/null
}

watch_children() {
  while keep_watching; do
    forward_backend_output
    forward_frontend_output
    sleep 0.2
  done
}

remove_files() {
  rm -f "$key_file" "$backend_log" "$frontend_log"
}

stop_process() {
  [ -n "$1" ] || return 0
  kill -TERM "$1" 2> /dev/null || true
  wait "$1" 2> /dev/null || true
}

stop_children() {
  stop_process "$frontend_pid"
  stop_process "$backend_pid"
  forward_backend_output
  forward_frontend_output
  remove_files
}

ended_code() {
  if kill -0 "$frontend_pid" 2> /dev/null; then wait "$backend_pid" || return $?; else wait "$frontend_pid" || return $?; fi
}

finish() {
  code=0
  if [ "$stopping" = 0 ]; then ended_code || code=$?; fi
  stop_children
  [ "$stopping" = 0 ] || exit 0
  echo "start-pair: a Yon process ended (exit $code), so the app stops" >&2
  [ "$code" != 0 ] || code=1
  exit "$code"
}

finish_warm_up() {
  stop_children
  echo "start-pair: the handlers of $app are built" >&2
  exit 0
}

give_up_on_link() {
  stop_children
  fail "kwyckr did not link to kyckr within ${MESAIL_START_TIMEOUT:-120} s"
}

give_up() {
  reason="stopped before it was ready"
  if kill -0 "$backend_pid" 2> /dev/null; then reason="did not report a ready address within ${MESAIL_START_TIMEOUT:-120} s"; fi
  stop_children
  fail "kyckr $reason"
}

main() {
  read_arguments "$@"
  require_engines
  trap 'remove_files' EXIT
  make_key_file
  trap 'stopping=1' TERM INT
  start_backend
  wait_for_backend || give_up
  [ "$stopping" = 0 ] || { stop_children; exit 0; }
  [ "$warm" = 0 ] || finish_warm_up
  start_frontend
  wait_for_frontend || give_up_on_link
  watch_children
  finish
}

main "$@"
