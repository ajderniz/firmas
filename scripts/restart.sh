#!/usr/bin/env bash
# Restarts the server using `start.sh` and `stop.sh`.

# Usage: run by itself or provide the variables according to the local setup.

# PORT:  Port number to have the server listen to when restarting.
# START: Location of `start.sh`.
# STOP:  Location of `stop.sh`.

set -euo pipefail

PORT="${PORT:-8080}"

DIR="$(dirname "$0")"
START="${START:-$DIR/start.sh}"
STOP="${STOP:-$DIR/stop.sh}"

./"$STOP" && (PORT="$PORT" ./"$START")

