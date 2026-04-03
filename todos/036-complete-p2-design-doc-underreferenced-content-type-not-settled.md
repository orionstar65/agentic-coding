---
status: complete
priority: p2
issue_id: "036"
tags:
  - code-review
  - documentation
  - quality
dependencies: []
---

# dev-docs/design.md under-referenced; content-type not in Key Decisions table

## Problem Statement

Two related gaps that affect agent behavior when making structural decisions:

**Gap A:** `dev-docs/design.md` is referenced from CLAUDE.md exactly once, narrowly scoped to CLI decisions. The design doc's own opening says "read this before making structural changes, adding new content types, or modifying the CLI" — but CLAUDE.md doesn't surface this instruction for structural decisions. An agent asked to "reorganize community/" or "add a new content type" would not be prompted to consult the design doc.

**Gap B:** The `content_type` vocabulary (`tip`, `gotcha`, `guide`, `setup`, `resource`) is not listed in the "Key Decisions — Do Not Revisit" table. The maturity labels are listed with "Adding labels requires a schema change and discussion" — but content types have the same constraint and are absent from the table. An agent asked to add `community/case-studies/` has no signal this is a settled scope decision.

## Findings

- **Agent-Native Reviewer (Finding 2, Severity: Medium):** The design doc's "read this before structural changes" instruction is not surfaced by CLAUDE.md.
- **Agent-Native Reviewer (Finding 3, Severity: Medium):** Content-type constraint is not in the Key Decisions table.
- **CLAUDE.md line 103:** Only reference: "For the 'why not' reasoning behind each decision, see `dev-docs/design.md`." — appears after the Key Decisions table, scoped to CLI decisions.

## Proposed Solutions

### Option A — Add two targeted additions to CLAUDE.md (Recommended)

**For Gap A:** Add a brief callout early in CLAUDE.md (e.g., after Project structure):
```markdown
> Before making structural changes (reorganizing directories, adding content types,
> changing community/ structure): read `dev-docs/design.md` first.
```

**For Gap B:** Add a row to the Key Decisions table:
```markdown
| Content types: tip / gotcha / guide / setup / resource | Enforced by CI (`validate-frontmatter.py`). Adding a type requires schema change, CI update, and discussion. |
```
- **Pros:** Minimal, targeted, directly addresses the failure modes
- **Effort:** Small | **Risk:** None

### Option B — Restructure Key Decisions table to include all schema-enforced constraints
Include content types, tag vocabulary, and maturity labels all in one "CI-enforced schema" section.
- **Pros:** Groups related constraints together
- **Cons:** More restructuring
- **Effort:** Medium

## Recommended Action

Option A — two small targeted additions.

## Technical Details

- **Affected file:** `CLAUDE.md`
- **Gap A location:** After "Project structure" section or at the top of "Key decisions — Do Not Revisit"
- **Gap B location:** "Key decisions — Do Not Revisit" table, new row

## Acceptance Criteria

- [ ] CLAUDE.md references `dev-docs/design.md` in the context of structural decisions (not just CLI decisions)
- [ ] "Key decisions" table includes content-type vocabulary as a settled, schema-enforced constraint
- [ ] An agent asked to "add a new content type" encounters the constraint before acting

## Work Log

- 2026-04-03: Created from agent-native-reviewer findings on contributor alignment commit (5d7ff4b)
