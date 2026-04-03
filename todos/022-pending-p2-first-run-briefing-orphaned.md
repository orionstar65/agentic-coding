---
status: pending
priority: p2
issue_id: "022"
tags: [code-review, templates, architecture]
---

# first-run-briefing.md.tmpl is orphaned — its content is unreachable

## Problem Statement

`cli/templates/base/first-run-briefing.md.tmpl` exists with good content: it uses `{{.ProjectName}}`, describes the correction-to-documentation loop, and provides useful onboarding guidance. However, `first-run.sh.tmpl` never references it. The shell script contains its own duplicate (and inferior) inline briefing text.

This creates two sources of truth:
1. `first-run-briefing.md.tmpl` — richer, parameterized, maintainable — never used
2. Inline text in `first-run.sh.tmpl` — simpler, not parameterized — actually used

The intent of having a separate briefing template is to allow it to be rendered to `.claude/first-run-briefing.md` and then cat'd by the script for the `additionalContext` output — but that wiring is absent.

## Fix

**Option A (recommended):** Wire the two files together:
1. Render `first-run-briefing.md.tmpl` to `.claude/first-run-briefing.md` as part of `baseOperations()` in `init.go`
2. In `first-run.sh.tmpl`, cat the rendered file and JSON-encode it:
   ```bash
   BRIEFING=$(cat "$(git rev-parse --show-toplevel)/.claude/first-run-briefing.md")
   python3 -c "import json, sys; print(json.dumps({'additionalContext': sys.stdin.read()}))" <<< "$BRIEFING"
   ```
3. Remove the duplicate inline text from `first-run.sh.tmpl`

**Option B:** Delete `first-run-briefing.md.tmpl` and improve the inline text in `first-run.sh.tmpl` with the `{{.ProjectName}}` variable and better content. (This pairs with todo 015 which must be resolved first.)

## Acceptance Criteria

- [ ] `first-run-briefing.md.tmpl` content is accessible via the first-run mechanism
- [ ] There is a single source of truth for the first-run briefing text
- [ ] `init` command includes the rendered briefing in the list of created files
