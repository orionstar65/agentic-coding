#!/usr/bin/env python3
"""Generate README.md table-of-contents for each community subdirectory.

Walks community/ and writes a README.md in each subdirectory listing all
content files with their title, maturity badge, and description.

Usage:
    python scripts/generate-toc.py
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

REPO_ROOT = Path(__file__).parent.parent
COMMUNITY_DIR = REPO_ROOT / "community"

MATURITY_BADGES = {
    "draft":     "![draft](https://img.shields.io/badge/maturity-draft-lightgrey)",
    "reviewed":  "![reviewed](https://img.shields.io/badge/maturity-reviewed-blue)",
    "proven":    "![proven](https://img.shields.io/badge/maturity-proven-green)",
    "graduated": "![graduated](https://img.shields.io/badge/maturity-graduated-brightgreen)",
    "archived":  "![archived](https://img.shields.io/badge/maturity-archived-red)",
}


def extract_frontmatter(content: str) -> dict:
    """Extract YAML frontmatter. Returns empty dict if none found."""
    if not content.startswith("---"):
        return {}
    parts = content.split("---", 2)
    if len(parts) < 3:
        return {}
    try:
        return yaml.safe_load(parts[1]) or {}
    except yaml.YAMLError:
        return {}


def get_dir_title(dir_path: Path) -> str:
    """Generate a human-readable title from directory name."""
    name = dir_path.name
    return name.replace("-", " ").replace("_", " ").title()


def generate_toc(dir_path: Path) -> str:
    """Generate TOC content for a directory."""
    md_files = sorted(
        [f for f in dir_path.glob("*.md") if not f.name.startswith(".")],
        key=lambda f: f.name
    )

    if not md_files:
        return ""

    entries = []
    for md_file in md_files:
        if md_file.name == "README.md":
            continue

        content = md_file.read_text(encoding="utf-8")
        fm = extract_frontmatter(content)

        title = fm.get("title", md_file.stem.replace("-", " ").title())
        description = fm.get("description", "")
        maturity = fm.get("maturity", "draft")
        badge = MATURITY_BADGES.get(maturity, MATURITY_BADGES["draft"])

        entries.append(f"### [{title}]({md_file.name})\n\n{badge}\n\n{description}\n")

    if not entries:
        return ""

    dir_title = get_dir_title(dir_path)
    sections = [f"# {dir_title}\n"]
    sections.extend(entries)
    return "\n".join(sections)


def main() -> int:
    """Generate TOC files for all community subdirectories."""
    if not COMMUNITY_DIR.exists():
        print(f"community/ directory not found at {COMMUNITY_DIR}", file=sys.stderr)
        return 1

    updated = 0
    for dir_path in sorted(COMMUNITY_DIR.rglob("*")):
        if not dir_path.is_dir():
            continue
        if dir_path.name.startswith("."):
            continue

        toc_content = generate_toc(dir_path)
        if not toc_content:
            continue

        readme_path = dir_path / "README.md"
        if readme_path.exists():
            existing = readme_path.read_text(encoding="utf-8")
            if existing == toc_content:
                continue

        readme_path.write_text(toc_content, encoding="utf-8")
        print(f"  Updated: {readme_path.relative_to(REPO_ROOT)}")
        updated += 1

    if updated:
        print(f"\nUpdated {updated} TOC file(s).")
    else:
        print("All TOC files are up to date.")

    return 0


if __name__ == "__main__":
    sys.exit(main())
