---
status: complete
priority: p1
issue_id: "033"
tags:
  - code-review
  - ci
  - quality
dependencies: []
---

# CI shell glob `community/**/*.md` silently skips deeply nested files

## Problem Statement

The `validate-frontmatter` and `validate-content` jobs in `ci.yml` pass `community/**/*.md` unquoted to the shell. On GitHub Actions `ubuntu-latest` (bash), `**` glob expansion is NOT recursive unless `shopt -s globstar` is enabled, which is not the default. The shell expands `community/**/*.md` to only one level of nesting — equivalent to `community/*/*.md`. Any `.md` file at three or more levels deep (e.g., `community/go/database/gotcha.md`) is silently excluded from validation. CI passes. The file ships unvalidated.

The Python scripts' `glob.glob(pattern, recursive=True)` would handle `**` correctly if they received the literal string — but by the time Python sees it, bash has already expanded it. Python's recursive logic is never invoked.

**Why it matters for agent contributors:** An AI agent that creates `community/go/some-topic/gotcha.md` will have its frontmatter silently bypass CI. No red flag, no failure — the validation gap is invisible.

## Findings

- **Security Sentinel (Finding 4):** Confirmed via bash behavior analysis. `ubuntu-latest` default shell does not enable `globstar`.
- Affects: `.github/workflows/ci.yml` lines 20 (`validate-frontmatter`) and 32 (`validate-content` job)
- Both scripts (`validate-frontmatter.py`, `validate-content.py`) use `glob.glob(..., recursive=True)` which would work correctly if given the literal pattern.

## Proposed Solutions

### Option A — Quote the glob (Recommended)
Wrap the pattern in single quotes in `ci.yml` so bash does not expand it:
```yaml
run: python scripts/validate-frontmatter.py 'community/**/*.md'
run: python scripts/validate-content.py 'community/**/*.md'
```
Python's `glob.glob('community/**/*.md', recursive=True)` then handles the expansion correctly. Simple, no shell dependencies.
- **Pros:** Minimal change, uses existing Python recursive logic, no CI setup overhead
- **Cons:** None
- **Effort:** Small | **Risk:** None

### Option B — Add `shopt -s globstar`
```yaml
run: |
  shopt -s globstar
  python scripts/validate-frontmatter.py community/**/*.md
```
- **Pros:** Explicit about the shell behavior
- **Cons:** Bash-specific; less portable if runner ever changes
- **Effort:** Small | **Risk:** Low

### Option C — Use `find` to enumerate files
```yaml
run: find community -name '*.md' | xargs python scripts/validate-frontmatter.py
```
- **Pros:** 100% reliable across any shell
- **Cons:** More verbose; doesn't match existing pattern
- **Effort:** Small | **Risk:** None

## Recommended Action

Option A — quote the glob in both ci.yml job invocations.

## Technical Details

- **Affected files:** `.github/workflows/ci.yml` lines 20, 32 (two separate job `run:` lines)
- **Root cause:** Shell glob expansion vs. Python glob expansion mismatch; unquoted `**` in bash without `globstar`
- **Current community structure:** Only 2-level nesting exists today (`community/gotchas/general/`), so no files are currently affected. But the next contributor adding a third level will silently bypass validation.

## Acceptance Criteria

- [ ] `community/**/*.md` pattern is quoted in ci.yml for both validation jobs
- [ ] A test file created at `community/go/database/test-gotcha.md` (3 levels) would be caught by CI (manual verification or test PR)
- [ ] `go test ./cli/...` still passes (no CLI changes)

## Work Log

- 2026-04-03: Created from security-sentinel review of contributor alignment commit (5d7ff4b)
