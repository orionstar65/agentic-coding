#!/usr/bin/env python3
"""Validate YAML frontmatter in community markdown files.

Usage:
    python scripts/validate-frontmatter.py community/**/*.md
    python scripts/validate-frontmatter.py path/to/file.md [path/to/another.md ...]

Exit codes:
    0 — all files passed
    1 — one or more files failed validation
"""

import sys
import os
import glob
import re
from pathlib import Path

try:
    import yaml
except ImportError:
    print("ERROR: pyyaml is required. Run: pip install pyyaml", file=sys.stderr)
    sys.exit(1)

REQUIRED_FIELDS = ["title", "author", "date", "last_verified", "tags", "content_type", "maturity", "description"]
ALLOWED_TAGS = {"General", "TypeScript", "Python", "Go", "Terraform", "ML"}
ALLOWED_CONTENT_TYPES = {"tip", "gotcha", "guide", "setup", "resource"}
ALLOWED_MATURITY = {"draft", "reviewed", "proven", "graduated", "archived"}
DATE_PATTERN = re.compile(r"^\d{4}-\d{2}-\d{2}$")


def extract_frontmatter(content: str) -> dict | None:
    """Extract and parse YAML frontmatter from markdown content."""
    if not content.startswith("---"):
        return None

    parts = content.split("---", 2)
    if len(parts) < 3:
        return None

    try:
        return yaml.safe_load(parts[1]) or {}
    except yaml.YAMLError as e:
        raise ValueError(f"Invalid YAML: {e}") from e


def validate_frontmatter(path: str, fm: dict) -> list[str]:
    """Validate frontmatter fields. Returns list of error messages."""
    errors = []

    # Check required fields
    for field in REQUIRED_FIELDS:
        if field not in fm or fm[field] is None:
            errors.append(f"Missing required field: {field}")

    if errors:
        return errors  # stop early if required fields missing

    # Validate title
    if len(str(fm["title"])) < 5:
        errors.append("title must be at least 5 characters")

    # Validate author
    if not str(fm["author"]).strip():
        errors.append("author must not be empty")

    # Validate date fields
    for field in ("date", "last_verified"):
        val = str(fm[field])
        if not DATE_PATTERN.match(val):
            errors.append(f"{field} must be in YYYY-MM-DD format, got: {val!r}")

    # Validate tags
    tags = fm["tags"]
    if not isinstance(tags, list) or len(tags) == 0:
        errors.append("tags must be a non-empty list")
    else:
        invalid = [t for t in tags if t not in ALLOWED_TAGS]
        if invalid:
            errors.append(f"invalid tags: {invalid}. Allowed: {sorted(ALLOWED_TAGS)}")

    # Validate content_type
    if fm["content_type"] not in ALLOWED_CONTENT_TYPES:
        errors.append(f"content_type must be one of {sorted(ALLOWED_CONTENT_TYPES)}, got: {fm['content_type']!r}")

    # Validate maturity
    if fm["maturity"] not in ALLOWED_MATURITY:
        errors.append(f"maturity must be one of {sorted(ALLOWED_MATURITY)}, got: {fm['maturity']!r}")

    # Validate description
    if len(str(fm["description"])) < 10:
        errors.append("description must be at least 10 characters")

    return errors


def validate_file(path: str) -> tuple[bool, list[str]]:
    """Validate a single file. Returns (passed, errors)."""
    # Skip .meta.yml files and contribution templates (which have intentional placeholder values)
    if path.endswith(".meta.yml"):
        return True, []
    if os.path.basename(path) in ("_template.md", "index.md"):
        return True, []

    try:
        content = Path(path).read_text(encoding="utf-8-sig")
    except OSError as e:
        return False, [f"Cannot read file: {e}"]

    try:
        fm = extract_frontmatter(content)
    except ValueError as e:
        return False, [str(e)]

    if fm is None:
        return False, ["No frontmatter found (must start with ---)"]

    errors = validate_frontmatter(path, fm)
    return len(errors) == 0, errors


def main(paths: list[str]) -> int:
    """Validate all given paths. Returns exit code."""
    # Expand globs
    expanded = []
    for pattern in paths:
        matches = glob.glob(pattern, recursive=True)
        if matches:
            expanded.extend(matches)
        elif os.path.exists(pattern):
            expanded.append(pattern)

    if not expanded:
        print("No files to validate.", file=sys.stderr)
        return 0

    failures = 0
    for path in sorted(set(expanded)):
        if not path.endswith(".md"):
            continue
        if os.path.basename(path).startswith("."):
            continue

        passed, errors = validate_file(path)
        if passed:
            print(f"  PASS: {path}")
        else:
            print(f"  FAIL: {path}")
            for err in errors:
                print(f"        - {err}")
            failures += 1

    print()
    if failures == 0:
        print(f"All {len(expanded)} files passed validation.")
        return 0
    else:
        print(f"{failures} of {len(expanded)} files failed validation.")
        return 1


if __name__ == "__main__":
    sys.exit(main(sys.argv[1:]))
