---
status: pending
priority: p2
issue_id: "008"
tags: [code-review, templates, completeness]
---

# Missing template files: pre-commit scripts, install-hooks.js, first-run-briefing.md

## Problem Statement

Several template files required by the spec (AC-065, AC-070, AC-071, AC-074, AC-077) are absent. Additionally, all stack-specific templates have the wrong naming convention.

## Missing Files

| AC-ID | Expected Path | Status |
|-------|--------------|--------|
| AC-065 | `templates/base/first-run-briefing.md.tmpl` | Missing — content is embedded in first-run.sh.tmpl as heredoc |
| AC-070 | `templates/typescript/pre-commit-check.sh.tmpl` | Missing entirely |
| AC-071 | `templates/typescript/install-hooks.js.tmpl` | Missing entirely |
| AC-074 | `templates/python/pre-commit-check.sh.tmpl` | Missing entirely |
| AC-077 | `templates/go/pre-commit-check.sh.tmpl` | Missing entirely |

## Wrong Names (naming scheme diverged)

| AC-ID | Spec Name | Actual Name |
|-------|-----------|-------------|
| AC-067 | `gitignore-append.tmpl` | `gitignore.tmpl` |
| AC-068 | `typescript/CLAUDE.md.partial.tmpl` | `typescript/rules.md.tmpl` |
| AC-069 | `typescript/AI_GUIDELINES.md.partial.tmpl` | `typescript/gotchas.md.tmpl` |
| AC-072 | `python/CLAUDE.md.partial.tmpl` | `python/rules.md.tmpl` |
| AC-073 | `python/AI_GUIDELINES.md.partial.tmpl` | `python/gotchas.md.tmpl` |
| AC-075 | `go/CLAUDE.md.partial.tmpl` | `go/rules.md.tmpl` |
| AC-076 | `go/AI_GUIDELINES.md.partial.tmpl` | `go/gotchas.md.tmpl` |
| AC-078 | `terraform/CLAUDE.md.partial.tmpl` | `terraform/rules.md.tmpl` |
| AC-079 | `terraform/AI_GUIDELINES.md.partial.tmpl` | `terraform/gotchas.md.tmpl` |

## Proposed Solution

1. Create the 5 missing template files with appropriate content
2. Either rename the 9 misnamed files to spec convention, OR update the spec reference (CONTRIBUTING.md) to use the actual names — decide which is authoritative
3. Extract `first-run-briefing.md.tmpl` from the heredoc in `first-run.sh.tmpl`

## Acceptance Criteria

- [ ] All AC-060 through AC-079 template files exist with correct names or naming deviation documented
- [ ] `pre-commit-check.sh.tmpl` templates exist for TypeScript, Python, and Go with structural checks
- [ ] TypeScript `install-hooks.js.tmpl` exists as Node-based hook installer
- [ ] `first-run-briefing.md.tmpl` exists as a standalone template
