---
status: complete
priority: p2
issue_id: "037"
tags:
  - code-review
  - quality
  - refactor
dependencies: []
---

# Code quality cleanup: duplication, dead code, docstring bug

## Problem Statement

Five small but concrete issues identified across `validate-content.py`, `CLAUDE.md`, and `dev-docs/design.md`. These are not blocking but each creates a drift surface or correctness confusion that will compound over time.

## Findings

Source: Code Simplicity Reviewer analysis of contributor alignment commit (5d7ff4b).

### Issue 1 — validate-content.py docstring says 25 words, constant is 15
`validate-content.py` line 10 docstring: `"## What went wrong" must have at least 25 words`. Line 41 constant: `MIN_WHAT_WENT_WRONG_WORDS = 15`. Comment at line 41 correctly says 15. The docstring is wrong. The most-read part of the script (the docstring) states the wrong threshold.

### Issue 2 — validate-content.py: dead .meta.yml guard in validate_file()
`validate_file()` lines 135–138 check for `.meta.yml` before returning early:
```python
if path.endswith(".meta.yml"):
    return True, []
```
`main()` at line 177 filters to `path.endswith(".md")` before calling `validate_file()`. A `.meta.yml` file can never reach `validate_file()`. This is dead defensive code copied from `validate-frontmatter.py` without checking whether `main()` already handles it.

### Issue 3 — validate-content.py: template skip logic split across two functions
`validate_file()` returns early for `_template.md` (line 135). `main()` also checks for `_template.md` at line 182 to suppress PASS output. The skip logic is in `validate_file()` but the output suppression is in `main()` — the two places express the same intent (templates are invisible) but in split locations. When `validate_file()` returns `(True, [])` for a template, `main()` still counts it in `checked` before reaching the suppression check at line 182.

### Issue 4 — CLAUDE.md / design.md voice section is near-duplicated
CLAUDE.md "Voice and editorial standard" (lines 44–59) and `dev-docs/design.md` "Voice and editorial standard" (lines 49–67) both state the same editorial rules and include anti-pattern examples. CLAUDE.md is more complete (5 examples including ✅ positives) while design.md has a different bad/good table. These will drift independently. CLAUDE.md is the right home for behavioral rules (Claude needs them during work). design.md should provide only the rationale ("why this voice, what it's derived from") and reference CLAUDE.md.

### Issue 5 — CLAUDE.md signal weights duplicated in design.md
`CLAUDE.md` lines 67–68 list signal weight values (`tsconfig.json=1.0`, `package.json+typescript=0.8`, etc.). `dev-docs/design.md` lines 80–92 has the same values in a more complete table. The authoritative source is `cli/detector/signals.go`. Two documentation copies will drift from the code. CLAUDE.md should keep the behavioral rule ("do not change weights without testing polyglot detection") and reference design.md for the table.

### Issue 6 — CLAUDE.md lines 58–59: contributor-addressed commentary, not a Claude instruction
"This voice is intentional and derived from the original research foundation. Contributions that drift toward enthusiasm over evidence will be asked to revise." — this is addressed to human contributors, not to Claude Code. It has no behavioral effect on a Claude Code session. It belongs in CONTRIBUTING.md or design.md.

## Proposed Solutions

### Option A — Fix all 6 issues in one focused cleanup PR (Recommended)
1. Fix docstring: change `25` to `15` in line 10 of validate-content.py
2. Remove dead `.meta.yml` guard: delete lines 135–138 from validate-content.py (`.meta.yml` check in validate_file)
3. Consolidate template skip: move skip logic to main() before calling validate_file(), remove early return from validate_file()
4. Collapse design.md voice section: replace 19-line restatement with 3-line rationale + reference to CLAUDE.md
5. Remove signal weights from CLAUDE.md: keep behavioral rule, add "see design.md for the full table" reference
6. Remove lines 58–59 from CLAUDE.md: move to CONTRIBUTING.md if desired

- **Effort:** Small | **Risk:** None (these are documentation/minor script changes, no logic changes)

## Recommended Action

Option A — all fixes in one PR. Small effort, eliminates multiple drift surfaces.

## Technical Details

| Issue | File | Lines | Change |
|---|---|---|---|
| Docstring word count | `scripts/validate-content.py` | 10 | `25` → `15` |
| Dead .meta.yml guard | `scripts/validate-content.py` | 135–138 | Remove |
| Template skip split | `scripts/validate-content.py` | 135–136, 182–183 | Consolidate to main() |
| Voice duplication | `dev-docs/design.md` | 49–67 | Replace 19 lines with 3 + reference |
| Signal weights dupe | `CLAUDE.md` | 67–68 | Keep rule, remove values, reference design.md |
| Contributor commentary | `CLAUDE.md` | 58–59 | Remove or move to CONTRIBUTING.md |

**Net change: ~28 lines removed, ~9 added = ~19 LOC reduction**

## Acceptance Criteria

- [ ] validate-content.py docstring matches the actual MIN_WHAT_WENT_WRONG_WORDS constant (15)
- [ ] Dead .meta.yml guard removed from validate_file() in validate-content.py
- [ ] Template skip logic is in one place (either all in validate_file() or all in main())
- [ ] dev-docs/design.md voice section references CLAUDE.md rather than restating the rules
- [ ] CLAUDE.md signal weights section references design.md for the full table rather than listing values inline
- [ ] `go test ./cli/...` still passes
- [ ] validate-content.py still correctly skips _template.md files after the consolidation

## Work Log

- 2026-04-03: Created from code-simplicity-reviewer findings on contributor alignment commit (5d7ff4b)
