#!/bin/bash
# check-links.sh — Check for broken local links in markdown files
# This script only checks local (relative) links; external URLs are not fetched.
# Usage: bash scripts/check-links.sh [--local-only]
# --local-only is accepted for CI compatibility (local-only is the default and only mode).
#
# Compatible with bash 3.2+ (macOS) and bash 4+ (Linux/CI).

set -euo pipefail

REPO_ROOT="$(git rev-parse --show-toplevel 2>/dev/null || pwd)"
BROKEN=0
CHECKED=0

# Extract markdown links from a file, return relative links only.
# Uses only POSIX grep + sed (no GNU grep -P required).
extract_local_links() {
    local file="$1"
    # Match [text](link) and extract just the URL portion
    grep -o '\[[^]]*\]([^)]*)' "$file" 2>/dev/null \
        | sed 's/\[[^]]*\](\([^)]*\))/\1/' \
        | grep -v '^https://' \
        | grep -v '^http://' \
        | grep -v '^mailto:' \
        | grep -v '^#' \
        | sed 's/#[^/]*$//' \
        | grep -v '^$' \
        || true
}

check_local_link() {
    local base_dir="$1"
    local link="$2"

    # Resolve relative to the file's directory
    if [[ "$link" == /* ]]; then
        target="$REPO_ROOT$link"
    else
        target="$base_dir/$link"
    fi

    # Normalize path
    target=$(cd "$(dirname "$target")" 2>/dev/null && pwd)/$(basename "$target") 2>/dev/null || echo "$target"

    if [ ! -f "$target" ] && [ ! -d "$target" ]; then
        return 1
    fi
    return 0
}

# Find all markdown files in docs/ and community/.
# Use a while-read loop instead of mapfile for bash 3.2 compatibility.
FILE_COUNT=0
while IFS= read -r file; do
    FILE_COUNT=$((FILE_COUNT + 1))
    base_dir=$(dirname "$file")
    rel_file="${file#$REPO_ROOT/}"

    while IFS= read -r link; do
        CHECKED=$((CHECKED + 1))

        if ! check_local_link "$base_dir" "$link"; then
            echo "  BROKEN: $rel_file -> $link"
            BROKEN=$((BROKEN + 1))
        fi
    done < <(extract_local_links "$file")
done < <(find "$REPO_ROOT/docs" "$REPO_ROOT/community" -name "*.md" 2>/dev/null || true)

if [ "$FILE_COUNT" -eq 0 ]; then
    echo "No markdown files found in docs/ or community/"
    exit 0
fi

echo ""
echo "Checked $CHECKED local links across $FILE_COUNT files."

if [ "$BROKEN" -gt 0 ]; then
    echo "$BROKEN broken link(s) found."
    exit 1
else
    echo "No broken links found."
    exit 0
fi
