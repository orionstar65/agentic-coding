---
status: complete
priority: p1
issue_id: "034"
tags:
  - code-review
  - documentation
  - quality
dependencies: []
---

# CLAUDE.md missing allowed tag vocabulary — agent's first PR will fail CI

## Problem Statement

CLAUDE.md tells agents that community contributions require `tags` in frontmatter, but does not list the allowed values. The allowed set is `General`, `TypeScript`, `Python`, `Go`, `Terraform`, `ML` — a non-obvious constraint enforced by `validate-frontmatter.py`. An AI agent generating a gotcha entry will invent tags based on context (e.g., `HTTP`, `API`, `Claude Code`, `Production`), fail CI with "invalid tags", and have no in-document explanation of why or what the valid values are.

This is the highest-impact documentation gap for agent contributors because it will happen on the very first PR an agent submits.

## Findings

- **Agent-Native Reviewer (Finding 1, Severity: High):** Tag vocabulary is documented in `CONTRIBUTING.md` and enforced in `validate-frontmatter.py` but absent from `CLAUDE.md`.
- `CLAUDE.md` line 40 states: "Community contributions require frontmatter: `title`, `author`, `date`, `content_type`, `maturity`, `tags`." — lists field names but not allowed values.
- `scripts/validate-frontmatter.py` line 26: `ALLOWED_TAGS = {"General", "TypeScript", "Python", "Go", "Terraform", "ML"}`
- `CONTRIBUTING.md` has the list but is not referenced from `CLAUDE.md` and is human-oriented.

**Secondary gap (same section):** CLAUDE.md doesn't explicitly state "all new contributions start at `maturity: draft`." Templates default to `draft`, so an agent copying the template gets it right — but an agent that knows maturity levels exist might set `maturity: reviewed` for content it believes is solid, which will confuse the review process.

## Proposed Solutions

### Option A — Add inline to CLAUDE.md (Recommended)
Expand the frontmatter documentation in CLAUDE.md's "Documentation site" section:

```markdown
Community contributions require frontmatter validated by CI (`scripts/validate-frontmatter.py`):
- `tags`: must be one or more of `General`, `TypeScript`, `Python`, `Go`, `Terraform`, `ML`
- `content_type`: one of `tip`, `gotcha`, `guide`, `setup`, `resource`
- `maturity`: always start at `draft` — reviewers advance it
- Other required fields: `title`, `author`, `date`, `last_verified`, `description`
```
- **Pros:** Self-contained; agent doesn't need to consult another file
- **Cons:** Needs updating if allowed values change (but CI is the authoritative source anyway)
- **Effort:** Small | **Risk:** None

### Option B — Reference CONTRIBUTING.md from CLAUDE.md
Add: "See `CONTRIBUTING.md` for the full frontmatter allowed-values table."
- **Pros:** Single source of truth
- **Cons:** CONTRIBUTING.md is a long human-oriented doc; agents may not follow the reference or may read the whole doc when they only need tag values
- **Effort:** Tiny | **Risk:** Low (agents may ignore indirect references)

### Option C — Inline a compact table in CLAUDE.md
```markdown
| Field | Allowed values |
|---|---|
| `tags` | General, TypeScript, Python, Go, Terraform, ML |
| `content_type` | tip, gotcha, guide, setup, resource |
| `maturity` | always `draft` for new submissions |
```
- **Pros:** Scannable, complete, authoritative for agents
- **Cons:** Slightly longer than Option A prose
- **Effort:** Small | **Risk:** None

## Recommended Action

Option C (compact table) — the most scannable and hardest to misread.

## Technical Details

- **Affected file:** `CLAUDE.md` "Documentation site" section (currently ~line 38–42)
- **Authoritative source:** `scripts/validate-frontmatter.py` lines 25–28 (REQUIRED_FIELDS, ALLOWED_TAGS, ALLOWED_CONTENT_TYPES, ALLOWED_MATURITY)
- **No code changes needed** — documentation only

## Acceptance Criteria

- [ ] CLAUDE.md lists all allowed tag values in the frontmatter documentation section
- [ ] CLAUDE.md states that new submissions must start at `maturity: draft`
- [ ] CLAUDE.md lists allowed `content_type` values
- [ ] An agent reading only CLAUDE.md can submit a valid frontmatter without consulting any other file

## Work Log

- 2026-04-03: Created from agent-native-reviewer findings on contributor alignment commit (5d7ff4b)
