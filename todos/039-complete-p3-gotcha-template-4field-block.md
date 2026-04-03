---
status: complete
priority: p3
issue_id: "039"
tags:
  - code-review
  - quality
  - documentation
dependencies: []
---

# Orphaned 4-field structured block in gotcha template — validate or remove

## Problem Statement

The `community/gotchas/_template.md` "The rule" section contains a 4-field structured block (`**Context:**`, `**What went wrong:**`, `**Root cause:**`, `**Rule:**`) that is:
- Not described in the HTML comment requirements above it
- Not validated by `validate_gotcha()` in `validate-content.py`
- Not consistent with the tip/guide templates (which use plain prose placeholders)

Contributors don't know if this format is required, suggested, or just an example. The existing gotcha files use it inconsistently: `stale-documentation-compounds.md` uses it as the primary format (no `##` headings), `background-agent-permission-failure.md` uses `##` headings, `compound-engineering-docs-path-conflict.md` is mixed.

## Findings

Source: Code Simplicity Reviewer (Finding 7).
- `community/gotchas/_template.md` lines 52–59: the 4-field block
- `validate-content.py` `validate_gotcha()`: only checks for Rule marker, not the 4-field structure

## Proposed Solutions

### Option A — Remove the 4-field block, use plain prose (Recommended)
Replace the structured block with a single plain placeholder:
```markdown
## The rule

<!-- REQUIRED: ... (keep existing comment) -->

Never [do X] in [context Y]. [Specific consequence Z].
```
Consistent with the tip/guide template style. Simpler for contributors who will fill in the section their own way.
- **Effort:** Tiny | **Risk:** None

### Option B — Document the 4-field format as required and validate it
Update the HTML comment to say "Use this format exactly" and add a check in `validate_gotcha()` for each of the 4 bold markers.
- **Pros:** Consistent structure across all gotchas
- **Cons:** Retro-breaks existing gotchas that don't use the format; increases CI strictness
- **Effort:** Medium | **Risk:** Medium (existing content fails)

### Option C — Keep the block but label it as optional
Change the bold fields to italic: `*Context (optional):*` etc.
- **Effort:** Tiny | **Risk:** None

## Recommended Action

Option A — remove the 4-field block, use a plain placeholder line. The `## What went wrong`, `## Why it happens`, `## The rule` section headings (with their HTML comments) already provide sufficient structure.

## Acceptance Criteria

- [ ] Gotcha template "The rule" section has a clear, consistent placeholder
- [ ] The placeholder matches the style of the tip and guide templates
- [ ] validate_gotcha() behavior unchanged (Rule marker check is sufficient)
- [ ] Existing community gotcha files do not need to be reformatted

## Work Log

- 2026-04-03: Created from code-simplicity-reviewer findings on contributor alignment commit (5d7ff4b)
