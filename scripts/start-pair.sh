#!/bin/sh
# shellcheck disable=SC2329
set -eu

app=
port=0
host=
warm=0
profiles=
backend_pid=
frontend_pid=
backend_relay_pid=
frontend_relay_pid=
work=
address=
stopping=0
tenths=0
line=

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

drain_tenths() {
  echo 20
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

make_work_folder() {
  work="$(mktemp -d "${TMPDIR:-/tmp}/start-pair.XXXXXX")"
}

remove_work_folder() {
  rm -rf "$work"
}

make_key_file() {
  : > "$work/key"
  chmod 600 "$work/key"
  head -c 32 /dev/urandom | base64 | tr '+/' '-_' | tr -d '=\n' > "$work/key"
}

profile_arguments() {
  if [ -z "$profiles" ]; then return 0; fi
  echo "--profile $profiles"
}

new_pipe() {
  rm -f "$1"
  mkfifo "$1"
}

relay_until() {
  while IFS= read -r line && ! "$1"; do
    printf '%s\n' "$line"
  done
}

print_line() {
  [ -z "$line" ] || printf '%s\n' "$line"
}

record_line() {
  printf '%s\n' "$line" > "$1.new"
  mv "$1.new" "$1"
}

backend_ready_line() {
  case "$line" in
    *' ready at 127.0.0.1:'*', waiting for a frontend'*) return 0 ;;
    *) return 1 ;;
  esac
}

frontend_ready_line() {
  case "$line" in
    'yckr: kwyckr '*' ready at http'*) return 0 ;;
    *) return 1 ;;
  esac
}

unlinked_line() {
  case "$line" in
    *', no backend:'*) return 0 ;;
    *) return 1 ;;
  esac
}

print_linked_line() {
  unlinked_line || print_line
}

relay_backend() {
  trap '' TERM INT
  relay_until backend_ready_line
  print_line
  record_line "$work/backend.ready"
  exec cat
}

relay_frontend_errors() {
  trap '' TERM INT
  relay_until frontend_ready_line
  print_linked_line
  record_line "$work/frontend.ready"
  exec cat
}

start_backend() {
  new_pipe "$work/backend.pipe"
  relay_backend < "$work/backend.pipe" &
  backend_relay_pid=$!
  # shellcheck disable=SC2046
  kyckr serve "$app" --production --key-file "$work/key" --port 0 $(profile_arguments) > "$work/backend.pipe" 2>&1 &
  backend_pid=$!
}

backend_ready() {
  address="$(sed -n 's|.* ready at \(127\.0\.0\.1:[0-9][0-9]*\), waiting for a frontend.*|\1|p' "$work/backend.ready" 2> /dev/null)"
  [ -n "$address" ]
}

still_waiting() {
  ! "$2" && [ "$tenths" -lt "$1" ]
}

wait_for() {
  tenths=0
  while still_waiting "$1" "$2"; do
    sleep 0.1
    tenths=$((tenths + 1))
  done
}

backend_settled() {
  [ "$stopping" = 1 ] || backend_ready || ! kill -0 "$backend_pid" 2> /dev/null
}

wait_for_backend() {
  wait_for "$(wait_tenths)" backend_settled
  [ "$stopping" = 1 ] || backend_ready
}

start_frontend() {
  new_pipe "$work/frontend.pipe"
  relay_frontend_errors < "$work/frontend.pipe" >&2 &
  frontend_relay_pid=$!
  if [ -z "$host" ]; then
    kwyckr start "$app" --backend "http://$address" --key-file "$work/key" --port "$port" 2> "$work/frontend.pipe" &
  else
    kwyckr start "$app" --backend "http://$address" --key-file "$work/key" --port "$port" --host "$host" --allow-non-loopback 2> "$work/frontend.pipe" &
  fi
  frontend_pid=$!
}

frontend_unlinked() {
  grep -q ', no backend:' "$work/frontend.ready" 2> /dev/null
}

frontend_linked() {
  grep -q ' ready at http' "$work/frontend.ready" 2> /dev/null && ! frontend_unlinked
}

restart_frontend() {
  echo "start-pair: kwyckr started with no backend, so it starts again" >&2
  stop_process "$frontend_pid"
  link_tenths="$tenths"
  finish_relay "$frontend_relay_pid"
  tenths="$link_tenths"
  rm -f "$work/frontend.ready"
  start_frontend
}

restart_unlinked_frontend() {
  if frontend_unlinked; then restart_frontend; fi
}

frontend_settled() {
  [ "$stopping" = 1 ] || frontend_linked || ! kill -0 "$frontend_pid" 2> /dev/null
}

frontend_settled_after_restart() {
  restart_unlinked_frontend
  frontend_settled
}

wait_for_frontend() {
  wait_for "$(wait_tenths)" frontend_settled_after_restart
  frontend_settled
}

keep_watching() {
  [ "$stopping" = 0 ] && kill -0 "$backend_pid" 2> /dev/null && kill -0 "$frontend_pid" 2> /dev/null
}

watch_children() {
  while keep_watching; do
    sleep 0.2
  done
}

stop_process() {
  [ -n "$1" ] || return 0
  kill -TERM "$1" 2> /dev/null || true
  wait "$1" 2> /dev/null || true
}

relay_done() {
  ! kill -0 "$relay" 2> /dev/null
}

discard_relay() {
  kill -KILL "$1" 2> /dev/null || true
  wait "$1" 2> /dev/null || true
}

finish_relay() {
  [ -n "$1" ] || return 0
  relay="$1"
  wait_for "$(drain_tenths)" relay_done
  discard_relay "$relay"
}

stop_children() {
  stop_process "$frontend_pid"
  stop_process "$backend_pid"
  finish_relay "$frontend_relay_pid"
  finish_relay "$backend_relay_pid"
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
  trap 'remove_work_folder' EXIT
  make_work_folder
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
