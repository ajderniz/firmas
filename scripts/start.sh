#!/usr/bin/env bash
# Starts the Firmas server and stores its PID to allow stop.sh to end it later.

# Usage: run by itself or set PREFIX, BIN, PORT and CONF according to the local
# setup.

# PREFIX: path to directory preferred to store files relating to the server.
# BIN:    path to the binary file (defaults to being within PREFIX)
# PORT:   port number to listen on
# CONF:   path to configuration file (deafults to being within PREFIX)

set -euo pipefail

ROOT="$(cd "$(dirname $0)/.." && pwd)"
PREFIX=${PREFIX:-$ROOT/bin}
BIN="${BIN:-$PREFIX/firmas}"
PORT="${PORT:-8080}"
WAIT_SECS=15

name="$(basename "$BIN")"
PIDFILE="$PREFIX/$name.pid"
LOGDIR="$PREFIX/firmas_log"
CONF="${CONF:-$PREFIX/$name.toml}"

running() {
  local pidfile="$PIDFILE"
  [[ -f "$pidfile" ]] && kill -0 "$(cat "$pidfile")" 2>/dev/null
}

listening() {
  (: </dev/tcp/127.0.0.1/"$PORT") 2>/dev/null
}

if running; then
  echo "Server already running (pid $(cat "$PIDFILE"))"
  exit 1
fi
if [[ ! -x "$BIN" ]]; then
  echo "Missing $BIN; run 'make' first" >&2
  exit 1
fi
mkdir -p "$LOGDIR"
(cd "$(dirname "$BIN")"
setsid "./$(basename "$BIN")" -port "$PORT" -quiet 2>>"$LOGDIR/err" &
echo $! >"$PIDFILE")
echo "Server started on port $PORT (pid $(cat "$PIDFILE"))"

for ((i = 0; i < WAIT_SECS * 4; i++)); do
  listening && exit 0
  if ! running; then
    echo "Server exited; see $LOGDIR/err" >&2
    exit 1
  fi
  sleep 0.25
done
echo "Server not listening on port $PORT after ${WAIT_SECS}s" &>2
exit 1
