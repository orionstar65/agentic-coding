#!/bin/bash
# check-links.sh — Check for broken local links in markdown files
# This script only checks local (relative) links; external URLs are not fetched.
# Usage: bash scripts/check-links.sh [--local-only]
# --local-only is accepted for CI compatibility (local-only is the default and only mode).

set -euo pipefail

REPO_ROOT="$(git rev-parse --show-toplevel 2>/dev/null || pwd)"
BROKEN=0
CHECKED=0

# Extract markdown links from a file, return relative links only
extract_local_links() {
    local file="$1"
    # Match [text](link) patterns, exclude http/https/mailto and anchor-only links
    grep -oP '\[([^\]]*)\]\(([^)]+)\)' "$file" 2>/dev/null \
        | grep -oP '(?<=\()([^)]+)(?=\))' \
        | grep -v '^https\?://' \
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

# Find all markdown files in docs/ and community/
mapfile -t MD_FILES < <(find "$REPO_ROOT/docs" "$REPO_ROOT/community" -name "*.md" 2>/dev/null || true)

if [ ${#MD_FILES[@]} -eq 0 ]; then
    echo "No markdown files found in docs/ or community/"
    exit 0
fi

for file in "${MD_FILES[@]}"; do
    base_dir=$(dirname "$file")
    rel_file="${file#$REPO_ROOT/}"

    while IFS= read -r link; do
        CHECKED=$((CHECKED + 1))

        if ! check_local_link "$base_dir" "$link"; then
            echo "  BROKEN: $rel_file → $link"
            BROKEN=$((BROKEN + 1))
        fi
    done < <(extract_local_links "$file")
done

echo ""
echo "Checked $CHECKED local links across ${#MD_FILES[@]} files."

if [ "$BROKEN" -gt 0 ]; then
    echo "$BROKEN broken link(s) found."
    exit 1
else
    echo "No broken links found."
    exit 0
fi
