#!/usr/bin/env bash
# serve-docs.sh — start the local MkDocs documentation server
#
# Usage: ./serve-docs.sh
#
# On first run: creates an isolated virtual environment and installs
# dependencies. Subsequent runs skip installation if requirements.txt
# hasn't changed. Opens your browser automatically once the server is ready.

set -euo pipefail

REPO_ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
VENV="$REPO_ROOT/.venv"
REQS="$REPO_ROOT/requirements.txt"
CONFIG="$REPO_ROOT/.mkdocs/mkdocs.yml"
DOCS_URL="http://127.0.0.1:8042/docs/index.html"

# ── UI helpers ────────────────────────────────────────────────────────────────
step() { printf '\n\033[1;36m▶\033[0m  %s\n' "$*"; }
ok()   { printf '\033[1;32m✓\033[0m  %s\n' "$*"; }
die()  { printf '\n\033[1;31m✗\033[0m  %s\n\n' "$*" >&2; exit 1; }

# ── Require Python 3.8+ ───────────────────────────────────────────────────────
step "Checking Python"
PYTHON=""
for cmd in python3 python; do
    if command -v "$cmd" &>/dev/null; then
        if "$cmd" -c 'import sys; sys.exit(0 if sys.version_info >= (3, 8) else 1)' 2>/dev/null; then
            PYTHON="$cmd"
            break
        fi
    fi
done
[ -n "$PYTHON" ] || die "Python 3.8+ not found. Install it from https://python.org, then re-run this script."
ok "$($PYTHON --version)"

# ── Virtual environment ───────────────────────────────────────────────────────
if [ ! -d "$VENV" ]; then
    step "Creating virtual environment"
    "$PYTHON" -m venv "$VENV"
    ok "Created .venv/"
fi

PIP="$VENV/bin/pip"
MKDOCS="$VENV/bin/mkdocs"

# ── Dependencies ──────────────────────────────────────────────────────────────
# Hash requirements.txt and skip pip if nothing changed (fast path).
STAMP="$VENV/.installed-hash"
REQS_HASH=$("$PYTHON" -c "
import hashlib, sys
print(hashlib.sha256(open(sys.argv[1], 'rb').read()).hexdigest())
" "$REQS")
LAST_HASH=$(cat "$STAMP" 2>/dev/null || echo "")

if [ ! -f "$MKDOCS" ] || [ "$REQS_HASH" != "$LAST_HASH" ]; then
    step "Installing dependencies"
    "$PIP" install --quiet --upgrade pip
    "$PIP" install --quiet -r "$REQS"
    echo "$REQS_HASH" > "$STAMP"
    ok "Dependencies installed"
else
    ok "Dependencies up to date"
fi

# ── Open browser once server is ready ────────────────────────────────────────
_open_browser() {
    # Poll port 8042 using Python sockets (available on all platforms).
    local attempts=0
    while ! "$PYTHON" -c "
import socket, sys
s = socket.socket()
s.settimeout(0.3)
try:
    s.connect(('127.0.0.1', 8042))
    s.close()
    sys.exit(0)
except Exception:
    sys.exit(1)
" 2>/dev/null; do
        sleep 0.5
        attempts=$((attempts + 1))
        [ "$attempts" -lt 60 ] || return 0  # give up after 30s; server may have errored
    done

    if command -v open &>/dev/null; then
        open "$DOCS_URL"        # macOS
    elif command -v xdg-open &>/dev/null; then
        xdg-open "$DOCS_URL"   # Linux
    fi
}

_open_browser &
OPENER_PID=$!

# ── Cleanup on exit ───────────────────────────────────────────────────────────
_cleanup() {
    kill "$OPENER_PID" 2>/dev/null || true
}
trap _cleanup EXIT INT TERM

# ── Start server ──────────────────────────────────────────────────────────────
step "Starting docs server"
printf '  \033[4;34m%s\033[0m  (Ctrl+C to stop)\n\n' "$DOCS_URL"

# Suppress the mkdocs-material MkDocs 2.0 compatibility warning.
# The package checks this env var in material/templates/__init__.py.
export NO_MKDOCS_2_WARNING=true

"$MKDOCS" serve -f "$CONFIG"
