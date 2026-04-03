---
status: complete
priority: p3
issue_id: "040"
tags:
  - code-review
  - documentation
  - quality
dependencies: []
---

# Voice guidance lacks worked example from community domain; missing exemplar pointer

## Problem Statement

CLAUDE.md's voice section provides anti-pattern examples from the agentic-coding philosophy domain ("Claude Code supercharges your productivity" → "The correction loop compounds..."). An agent writing a technical gotcha about, say, Python async context managers has two negative examples and two positive examples — all about paradigm shifts and METR studies. The transfer from philosophy-domain examples to a technical gotcha domain is not guaranteed.

Additionally, the existing `community/gotchas/general/stale-documentation-compounds.md` is a near-perfect exemplar of the right voice applied to a real gotcha. Neither CLAUDE.md nor `dev-docs/design.md` point to it explicitly. An agent would have to discover it by reading community files.

## Findings

Source: Agent-Native Reviewer (Finding 4, Severity: Medium).

- CLAUDE.md voice section: 4 examples (2 ❌, 2 ✅) all from philosophy/paradigm domain
- design.md voice section: comparison table with 4 more examples (Vague/hyped vs. Direct/honest), all from the same general domain
- `community/gotchas/general/stale-documentation-compounds.md`: 4.5 stars for voice — specific failure, named mechanism, imperative rule, no hype
- Neither CLAUDE.md nor design.md references this file as a voice exemplar

## Proposed Solutions

### Option A — Add one pointer sentence to CLAUDE.md (Recommended)
Append to the voice section:
```markdown
For the right voice applied to a real gotcha, see
`community/gotchas/general/stale-documentation-compounds.md`.
```
No new text needed — just a reference. The agent reads the exemplar and transfers the pattern.
- **Effort:** Tiny | **Risk:** None

### Option B — Add domain-crossing examples to CLAUDE.md
Add one ✅ technical gotcha voice example:
```markdown
✅ "pytest's default test discovery walks the current directory. A conftest.py at the wrong level loads fixtures before pytest.ini is read, silently changing test isolation. Never place conftest.py above the tests/ directory."
```
- **Pros:** In-document, no external reference needed
- **Cons:** More text in CLAUDE.md; exemplar reference is simpler
- **Effort:** Small

## Recommended Action

Option A — one pointer to `stale-documentation-compounds.md`. Minimal and effective.

## Acceptance Criteria

- [ ] CLAUDE.md voice section references at least one community file as a worked example
- [ ] An agent writing a technical gotcha can find a domain-appropriate voice model without exploring community files independently

## Work Log

- 2026-04-03: Created from agent-native-reviewer findings on contributor alignment commit (5d7ff4b)
