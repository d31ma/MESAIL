#!/usr/bin/env bash
# shellcheck shell=bash

redirect_server_write() {
  cat > "$1/server.py" << 'SERVER'
import http.server
import pathlib
import sys


class Redirecting(http.server.BaseHTTPRequestHandler):
    def do_GET(self):
        if self.path == "/redirect":
            self.send_response(302)
            self.send_header("Location", "/released")
            self.end_headers()
            return
        self.send_response(200)
        self.end_headers()
        self.wfile.write(b"a released kyckr\n")

    def log_message(self, *arguments):
        pass


server = http.server.HTTPServer(("127.0.0.1", 0), Redirecting)
pathlib.Path(sys.argv[1]).write_text(str(server.server_port))
server.serve_forever()
SERVER
}

redirect_server_wait() {
  local file="$1" tenths=0
  while [ ! -s "$file" ]; do
    [ "$tenths" -lt 100 ] || { echo "the redirect server did not start: no port after 10 s" >&2; return 1; }
    sleep 0.1
    tenths=$((tenths + 1))
  done
}

redirect_server_run() (
  folder="$1"
  shift
  redirect_server_write "$folder"
  python3 "$folder/server.py" "$folder/port" &
  server=$!
  trap 'kill "$server" 2> /dev/null' EXIT
  redirect_server_wait "$folder/port" || exit 1
  "$@" "http://127.0.0.1:$(cat "$folder/port")"
)
