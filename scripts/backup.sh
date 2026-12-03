#!/usr/bin/env bash
# Makes a backup of the SQLite3 database file used by Firmas.

# Usage: run by itself or disclose the location of the source file as the first
# parameter, and the destination directory as the second.

set -euo pipefail

ROOT="$(cd "$(dirname $0)/.." && pwd)"
BINDIR="$ROOT/bin"
SRC="${1:-$BINDIR/firmas.db}"
DSTDIR="${2:-$BINDIR/backup}"
DST="$DSTDIR/$(date +%Y%m%d%H%M%S).db"

if [[ ! -f "$SRC" ]]; then
  echo "No database at $SRC" >&2
  exit 1
fi
command -v sqlite3 >/dev/null || { echo "sqlite3 not installed" >&2; exit 1; }

mkdir -p "$(dirname "$DST")"
sqlite3 "$SRC" ".backup '$DST'"
[[ "$(sqlite3 "$DST" "PRAGMA integrity_check")" == ok ]] \
  || { echo "Backup failed is integrity check: $DST" >&2; exit 1; }

echo "Backup in $DST ($(du -hs "$DST" | cut -f1))"
