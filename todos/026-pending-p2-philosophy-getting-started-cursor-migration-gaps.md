---
status: pending
priority: p2
issue_id: "026"
tags: [code-review, documentation, content-quality]
---

# Three key docs have content gaps: philosophy, getting-started, cursor-migration

## A: philosophy.md — install-hooks.sh and first-run.sh not mapped to Enforce layer

The master prompt requires the three-layer model to call out explicit CLI-to-command mappings. The doc maps `agentic-coding init` to "all three layers" but does not individually call out:
- `install-hooks.sh` → **Enforce** layer (the pre-commit and session hook mechanism)
- `first-run.sh` → **Activate** layer (the SessionStart briefing that activates the agent at session start)

Engineers reading the philosophy doc should walk away knowing which script does what. The mapping is currently buried and incomplete.

**Fix:** Under the "Enforce" section header, add: "The `install-hooks.sh` script installs this layer: a pre-commit structural check and a Claude Code SessionStart hook that loads the session briefing." Under "Activate": "The `first-run.sh` script is the Activate layer: run by Claude Code's SessionStart hook, it injects a briefing into every new session."

---

## B: getting-started.md — "New to Claude Code" path missing "what to expect"

The spec requires: install → bootstrap CLI → first session → **what to expect**. The current "New to Claude Code" persona (lines ~37–48) tells engineers what to do in their first session but doesn't set expectations about the experience arc.

A first-time user should know:
- Early CLAUDE.md will be sparse; quality improves as they populate gotchas
- The first few sessions require more correction than later sessions
- The value compounds over weeks, not hours

**Fix:** Add a "What to expect" subsection under the "New to Claude Code" path with a brief 2–3 sentence expectation arc.

---

## C: cursor-migration.md — missing "what doesn't transfer" section

`getting-started.md` has a "What doesn't transfer" subsection covering: Cursor-specific completion behavior, IDE-specific settings, inline suggestion tuning. The dedicated `cursor-migration.md` guide does not have this section — engineers who go directly to the migration guide won't find this information.

**Fix:** Add a "What doesn't transfer from Cursor" section to `cursor-migration.md` mirroring the content from `getting-started.md`:
- Cursor's inline suggestion tuning (Claude Code works differently)
- IDE-specific keybindings
- `.cursorrules` file-glob patterns that have no equivalent (Cursor supports glob-based file rules that Claude Code doesn't)

## Acceptance Criteria

- [ ] philosophy.md explicitly names install-hooks.sh → Enforce and first-run.sh → Activate in the three-layer section
- [ ] getting-started.md "New to Claude Code" path has a "What to expect" section covering the compounding value arc
- [ ] cursor-migration.md has a "What doesn't transfer" section
