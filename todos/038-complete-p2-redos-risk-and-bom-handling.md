---
status: complete
priority: p2
issue_id: "038"
tags:
  - code-review
  - security
  - quality
dependencies: []
---

# ReDoS risk in section extraction regex + BOM handling inconsistency

## Problem Statement

Two correctness/security issues in `scripts/validate-content.py` found by security audit:

**Issue A — ReDoS:** The section extraction regex uses `.*?` with `re.DOTALL` and a lookahead. On a crafted input with a large whitespace blob inside `## What went wrong`, the regex engine can exhibit quadratic backtracking. Since this runs in CI on PR content (publicly submitted), a malicious contributor could craft a file that delays CI for tens of seconds.

**Issue B — BOM handling:** Files saved with a UTF-8 BOM (`\ufeff`) silently pass `validate-content.py` (treated as "no frontmatter, skip") but hard-fail `validate-frontmatter.py` ("no frontmatter found"). The two scripts are inconsistent. A Windows-editor-saved contribution would fail one CI job and silently pass the other, making the failure confusing.

## Findings

Source: Security Sentinel audit of contributor alignment commit (5d7ff4b).

### Issue A: ReDoS (Finding 3)
Regex at `validate-content.py` lines 80–84:
```python
r"^##\s+what went wrong\s*\n(.*?)(?=\n##|\Z)"
compiled with re.DOTALL | re.IGNORECASE | re.MULTILINE
```
The `(.*?)` with `re.DOTALL` plus `(?=\n##|\Z)` lookahead: on a file where `## What went wrong` is present but no subsequent `##` exists and the file body is very large, the engine must scan to `\Z`. With many newlines in the body before a final non-`##` character, backtracking can be quadratic.

**Practical severity:** GitHub Actions has a 6-hour job timeout. Python's `re` is not catastrophically slow on realistic inputs. But for a public repo accepting PRs, a 500KB whitespace blob can cause CI to run for tens of seconds per file. Degraded throughput, not a full hang.

### Issue B: BOM handling (Finding 5)
```python
Path(path).read_text(encoding="utf-8")  # does not strip BOM
```
File starting with `\ufeff---` does not match `if not content.startswith("---")`. `extract_frontmatter_and_body` returns `(None, content)`. `validate_content.py` returns `(True, [])` — silent pass. `validate_frontmatter.py` fails with "No frontmatter found". Same file, different outcomes.

## Proposed Solutions

### For Issue A — Replace regex with line-by-line scan (Recommended)

```python
def _extract_section(body: str, heading: str) -> str:
    """Extract content of a ## section by line scanning. No ReDoS risk."""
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
    return "\n".join(result)
```

Linear time, no backtracking, handles multiple `## What went wrong` headings correctly (uses first, stops at next `##`). Also eliminates Finding 7 (only first heading checked) for free.

- **Effort:** Small | **Risk:** None (pure refactor, same behavior for valid inputs)

### For Issue B — Use `utf-8-sig` encoding (one-line fix)

Change in both scripts:
```python
content = Path(path).read_text(encoding="utf-8-sig")  # strips BOM automatically
```
`utf-8-sig` strips the BOM if present and reads normally if absent. Both scripts become consistent.

- **Effort:** Tiny | **Risk:** None

## Recommended Action

Apply both fixes — the `utf-8-sig` fix is trivial and the line-scan refactor is straightforward.

## Technical Details

- **validate-content.py line 80–84:** Replace `re.search` section extraction with `_extract_section()` line-scanner
- **validate-content.py line 132** and **validate-frontmatter.py line 107:** Change `encoding="utf-8"` to `encoding="utf-8-sig"`
- Both fixes are internal to the scripts; no CI changes needed

## Acceptance Criteria

- [ ] Section extraction no longer uses `.*?` with `re.DOTALL` in a lookahead context
- [ ] A file with a 100KB whitespace blob in `## What went wrong` completes validation in <1s
- [ ] Both scripts use `encoding="utf-8-sig"` for consistent BOM handling
- [ ] A file saved with UTF-8 BOM either passes or fails consistently in both scripts
- [ ] Existing community files still pass validate-content.py after the refactor

## Work Log

- 2026-04-03: Created from security-sentinel findings on contributor alignment commit (5d7ff4b)
