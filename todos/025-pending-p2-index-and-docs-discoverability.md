---
status: pending
priority: p2
issue_id: "025"
tags: [code-review, documentation, ux]
---

# docs/index.md only links 4 of 13 docs — managers and new engineers can't find key content

## Problem Statement

`docs/index.md` is the entry point for the org-visible docs site. Its "Start here" section links to only 4 documents: Philosophy, Getting Started, CLI Reference, FAQ. Nine key documents are not linked from the index at all:

- `first-contact-session.md` — the facilitator guide for the 60-minute first experience
- `for-engineering-managers.md` — the guide managers need to support their teams
- `demo-day-guide.md` — how to run knowledge-sharing sessions
- `anti-patterns.md` — what to avoid
- `cursor-migration.md` — for engineers coming from Cursor
- `graduation-criteria.md` — the path for content to reach claude-shared
- `why-documentation-matters.md` — the documentation-as-directive argument
- `tags.md` — linked but non-functional (see todo 016)

For a manager landing on this site for the first time, `for-engineering-managers.md` is the most relevant document — but it's invisible from the index.

## Fix

Add a structured "For teams" section to `docs/index.md`:

```markdown
## For Teams

| Audience | Start here |
|---|---|
| Engineering managers | [For Engineering Managers](for-engineering-managers.md) |
| Facilitators / Champions | [First Contact Session Guide](first-contact-session.md) |
| Engineers coming from Cursor | [Cursor Migration](cursor-migration.md) |
| Everyone | [Why Documentation Matters](why-documentation-matters.md) |

## Further Reading
- [Demo Day Guide](demo-day-guide.md) — weekly knowledge sharing format
- [Anti-Patterns](anti-patterns.md) — what to avoid
- [Graduation Criteria](graduation-criteria.md) — how content reaches pryon/claude-shared
```

## Acceptance Criteria

- [ ] `index.md` links to all 13 documents in the docs/ directory (or explicitly scopes what's linked)
- [ ] `for-engineering-managers.md` and `first-contact-session.md` are reachable from the index
- [ ] The entry point is useful for both engineers and managers landing on it cold
