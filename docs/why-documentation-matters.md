# Why Documentation Matters (Differently Now)

Most developers have a reasonable position on documentation: it's valuable in principle, frequently neglected in practice, and the gap between the two is explained by the fact that writing documentation has delayed, diffuse payoffs that compete poorly with shipping features.

This analysis is correct for traditional documentation. It breaks down for agentic documentation.

---

## The reader problem, solved

Traditional documentation suffers from a fundamental reader problem. You write a README, an ADR, a runbook. Who reads it? Future engineers, maybe. Developers onboarding to the project, sometimes. You yourself, six months later, once you've forgotten the context. The reader is hypothetical, the timing is uncertain, and the connection between "I wrote documentation" and "this helped someone" is attenuated to the point of being invisible.

When Claude Code is your development environment, documentation has a reader that shows up every session, reads everything you've written, and acts on it immediately. The reader problem is solved. The documentation you write for `CLAUDE.md` is read every time you open Claude in that repository. The gotcha entries in `AI_GUIDELINES.md` are read before Claude touches any file.

This changes the psychology of writing documentation. You're not writing for a hypothetical future engineer. You're writing instructions that execute now.

---

## The correction loop

Here is the pattern that makes agentic documentation compound:

Claude produces something wrong — it uses a pattern you've ruled out, misses a constraint that isn't obvious from the code, suggests something that would have worked six months ago but doesn't fit the current architecture. You correct it in the session.

That correction disappears when the session ends, unless you do one more thing: document the rule.

A gotcha entry takes three minutes. It captures: what Claude was doing, what was wrong about it, what rule should govern this decision. That entry is present in every future session. Claude doesn't make that mistake again — not because it "learned," but because the rule is now in its context.

The math is straightforward. Three minutes of documentation prevents thirty minutes of re-explanation (or re-debugging) in every subsequent session. In a week of sessions, the entry has paid for itself several times over. In a month, the compounding is significant.

---

## Why this is different from code comments

Code comments are for future-you. You write `// This looks weird but it handles the edge case in Safari` because you'll forget why you wrote it that way, and the next developer won't know. This is valuable. It's also easy to skip when you're in a hurry, because the reader (future-you, future-colleague) isn't present to notice the omission.

CLAUDE.md gotchas are for Claude-right-now. The agent will encounter the same situation you just corrected, probably in the next session. If the gotcha isn't there, Claude will make the same mistake. This is visible, immediate, and attributable.

The stakes are different because the feedback loop is different. A missing code comment means the next developer is confused. A missing gotcha entry means Claude reproduces the mistake you just fixed.

---

## The decay problem, inverted

Traditional documentation suffers from decay: it describes the system as it was when written, drifting further from reality with every change that goes undocumented. The decay is slow, invisible, and only discovered when someone follows stale docs and wastes a day.

Agentic documentation has the opposite problem — and it's actually a feature. When your CLAUDE.md describes the project as it was before a refactor, Claude follows the old rules, suggests the old patterns, and fails in immediately visible ways. The staleness is exposed the moment Claude encounters the situation that rule was meant to govern.

This means agentic documentation has a self-correcting mechanism that traditional documentation lacks. Stale docs fail loudly and immediately, creating a forcing function for maintenance that traditional documentation never had.

The habit this creates: when a session produces unexpected Claude behavior — when it suggests something that used to be right but isn't anymore — the question is "what changed, and what rule needs to change in CLAUDE.md?" The maintenance work is triggered by visible failure rather than periodic audits.

---

## What this means for how you work

The documentation that matters most in agentic coding is not the documentation you'd write in traditional development:

- Not READMEs (though those matter too)
- Not API docs (though those matter too)
- Not architecture diagrams (though those matter too)

The documentation that matters most is:

- **Constraints Claude can't infer from the code.** Business rules, performance requirements, security constraints, patterns that were considered and rejected.
- **Corrections you've already made.** Every time you correct Claude, you've identified something it didn't know. That's a gotcha entry.
- **Architectural decisions.** When you decide to use library A instead of library B, document why. When you decide on a pattern, document what it is and when to use it. Claude will follow patterns it understands and invent patterns it doesn't.

The discipline is not in writing more documentation. It's in writing it immediately, at the moment of correction, when the context is clear and the three-minute investment is most valuable.

---

## The team implication

In traditional development, documentation quality is primarily an individual discipline. Some engineers write good docs; most don't; the repo docs reflect whoever happened to care.

In agentic coding, documentation quality is a team outcome. The CLAUDE.md your team maintains becomes the institutional memory that every agent session draws on. A team that runs the correction loop consistently for six months has accumulated a specification of its codebase's constraints that no individual carries in their head.

This changes the value proposition: maintaining CLAUDE.md is no longer an individual act of goodwill toward future engineers. It's infrastructure that improves every engineer's sessions, every day.

That's a different conversation. And it's the right one to have.

---

See [philosophy.md](philosophy.md) for the three-layer model (Capture → Enforce → Activate) that structures this practice, and [getting-started.md](getting-started.md) to begin implementing it.
