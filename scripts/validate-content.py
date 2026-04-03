#!/usr/bin/env python3
"""Validate content structure for community/ markdown files.

Enforces hard floors on required structural elements — not quality targets.
Fails CI on files that are structurally empty or clearly incomplete.

Rules by content_type:
  gotcha  — body must contain a "Rule" marker (section or bold text)
             and if it uses ## section headings, "## What went wrong"
             must have at least 15 words of content
  tip     — body must contain at least one fenced code block
  guide   — body must contain at least two ## section headings

Templates (_template.md) and .meta.yml files are skipped.

Usage:
    python scripts/validate-content.py community/**/*.md
    python scripts/validate-content.py path/to/file.md

Exit codes:
    0 — all files passed
    1 — one or more files failed
"""

import sys
import os
import re
import glob
from pathlib import Path

try:
    import yaml
except ImportError:
    print("ERROR: pyyaml is required. Run: pip install pyyaml", file=sys.stderr)
    sys.exit(1)


# Minimum words in "## What went wrong" section when that heading is used.
# Only applies if the file uses the section-heading format, not inline bold.
# 15 words ≈ one specific sentence ("Claude suggested X in Y; this caused Z in production").
MIN_WHAT_WENT_WRONG_WORDS = 15


def extract_frontmatter_and_body(content: str) -> tuple[dict | None, str]:
    """Return (frontmatter_dict, body_text). frontmatter is None if absent."""
    if not content.startswith("---"):
        return None, content
    parts = content.split("---", 2)
    if len(parts) < 3:
        return None, content
    try:
        fm = yaml.safe_load(parts[1]) or {}
    except yaml.YAMLError:
        return None, content
    return fm, parts[2]


def _strip_html_comments(text: str) -> str:
    """Remove HTML comments so comment-only sections don't inflate word counts."""
    return re.sub(r"<!--.*?-->", "", text, flags=re.DOTALL)


def _extract_section(body: str, heading: str) -> str | None:
    """Extract content of a ## section by line scanning.

    Returns the section body text if the heading is found, None otherwise.
    Linear time; no backtracking risk.
    """
    lines = body.splitlines()
    in_section = False
    result = []
    for line in lines:
        if re.match(rf"^##\s+{re.escape(heading)}\s*$", line, re.IGNORECASE):
            in_section = True
            continue
        if in_section:
            if re.match(r"^##", line):
                break
            result.append(line)
    return "\n".join(result) if in_section else None


def validate_gotcha(body: str) -> list[str]:
    """Validate gotcha body structure."""
    errors = []
    clean = _strip_html_comments(body)

    # 1. Must contain a Rule marker — either ## The rule heading or **Rule:**/Rule: bold text.
    has_rule_heading = bool(re.search(r"^##\s+the rule", clean, re.IGNORECASE | re.MULTILINE))
    has_rule_bold = bool(re.search(r"\*{1,2}Rule[:\*]", clean, re.IGNORECASE))
    if not has_rule_heading and not has_rule_bold:
        errors.append(
            "gotcha must contain a 'The rule' section (## The rule) or bold Rule marker (**Rule:**). "
            "The rule must be imperative and specific enough to paste into CLAUDE.md."
        )

    # 2. If the file uses the ## What went wrong section heading, that section must have
    #    at least MIN_WHAT_WENT_WRONG_WORDS words of actual content (excluding comments).
    #    Files using the older inline-bold format (**What went wrong:**) are not checked here.
    section_text = _extract_section(clean, "what went wrong")
    if section_text is not None:
        word_count = len(section_text.strip().split())
        if word_count < MIN_WHAT_WENT_WRONG_WORDS:
            errors.append(
                f"'## What went wrong' section has {word_count} words (minimum {MIN_WHAT_WENT_WRONG_WORDS}). "
                "Describe the specific failure with at least 2 concrete sentences."
            )

    return errors


def validate_tip(body: str) -> list[str]:
    """Validate tip body structure."""
    errors = []
    # Tips must include at least one fenced code block.
    # A tip without a concrete example is an observation, not a tip.
    if not re.search(r"```", body):
        errors.append(
            "tip must contain at least one fenced code block (```). "
            "Include a concrete example: a command, code snippet, or before/after comparison."
        )
    return errors


def validate_guide(body: str) -> list[str]:
    """Validate guide body structure."""
    errors = []
    clean = _strip_html_comments(body)
    # Guides must have at least 2 ## section headings (beyond the implicit intro).
    headings = re.findall(r"^##\s+\S", clean, re.MULTILINE)
    if len(headings) < 2:
        errors.append(
            f"guide has {len(headings)} ## section(s); expected at least 2. "
            "A guide needs enough structure to be followable (e.g., ## Overview + ## Steps)."
        )
    return errors


VALIDATORS = {
    "gotcha": validate_gotcha,
    "tip": validate_tip,
    "guide": validate_guide,
    # setup and resource are not content-validated beyond frontmatter
}


def validate_file(path: str) -> tuple[bool, list[str]]:
    """Validate a single file. Returns (passed, errors)."""
    try:
        content = Path(path).read_text(encoding="utf-8-sig")
    except OSError as e:
        return False, [f"Cannot read file: {e}"]

    fm, body = extract_frontmatter_and_body(content)
    if fm is None:
        # No frontmatter — validate-frontmatter.py will catch this; skip here
        return True, []

    content_type = fm.get("content_type", "")
    if content_type not in VALIDATORS:
        # setup, resource, or unknown type — not content-validated here
        return True, []

    errors = VALIDATORS[content_type](body)
    return len(errors) == 0, errors


def main(paths: list[str]) -> int:
    """Validate all given paths. Returns exit code."""
    expanded = []
    for pattern in paths:
        matches = glob.glob(pattern, recursive=True)
        if matches:
            expanded.extend(matches)
        elif os.path.exists(pattern):
            expanded.append(pattern)

    if not expanded:
        print("No files to validate.")
        return 0

    failures = 0
    checked = 0
    for path in sorted(set(expanded)):
        if not path.endswith(".md"):
            continue
        if os.path.basename(path).startswith("."):
            continue

        if os.path.basename(path) == "_template.md":
            continue  # silently skip templates

        passed, errors = validate_file(path)
        checked += 1
        if passed:
            print(f"  PASS: {path}")
        else:
            print(f"  FAIL: {path}")
            for err in errors:
                print(f"        - {err}")
            failures += 1

    print()
    if failures == 0:
        print(f"All {checked} files passed content validation.")
        return 0
    else:
        print(f"{failures} of {checked} files failed content validation.")
        return 1


if __name__ == "__main__":
    sys.exit(main(sys.argv[1:]))
