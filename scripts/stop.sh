#!/usr/bin/env bash
# Stops the Firmas server, provided it finds the PID file created by the
# 'start.sh' script.

# Usage: run by itself or set PREFIX and BIN according to the local setup.

# PREFIX: path to directory preferred to store files relating to the server.
# BIN:    path to the binary file (defaults to being within PREFIX). Used to
#         locate the pidfile, therefore it should be the exact same value passed
#         as BIN to 'start.sh'.

set -uo pipefail

ROOT="$(cd "$(dirname $0)/.." && pwd)"
PREFIX="${PREFIX:-$ROOT/bin}"
BIN="${BIN:-$PREFIX/firmas}"
WAIT_SECS=5

pidfile="$PREFIX/$(basename "$BIN").pid"
if [[ ! -f "$pidfile" ]]; then
  echo "Server not running"
  exit 0
fi
pid="$(cat "$pidfile")"
kill -0 "$pid" 2>/dev/null \
  || { echo "Server not running (stale pidfile)"; rm -f "$pidfile"; exit 0; }
kill "$pid"
for ((i = 0; i < WAIT_SECS * 4; i++)); do
  kill -0 "$pid" 2>/dev/null || break
  sleep 0.25
done
if kill -0 "$pid" 2>/dev/null; then
  echo "Server did not stop in ${WAIT_SECS}s; killing"
  kill -9 "$pid"
fi
rm -f "$pidfile"
echo "Server stopped (pid "$pid")"
