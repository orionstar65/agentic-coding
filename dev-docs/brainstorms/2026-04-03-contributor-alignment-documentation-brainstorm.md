---
topic: contributor-alignment-documentation
date: 2026-04-03
status: resolved
---

# Brainstorm: Aligning Future Contributors Without the .claude/ Context

## What We're Solving

This repo was built with significant session context stored in `.claude/` (master prompt, research reports, completeness manifest) that will not be committed. When future contributors — human or AI agent — arrive, they lack:

- The **voice standard** for documentation ("direct, intellectually honest, not corporate")
- **Key decisions** explicitly marked "Do Not Revisit" in the master prompt
- **CLI architectural constraints** that aren't obvious from reading the code
- The **community content quality bar** (what separates a real gotcha from a vague observation)
- The **scope boundary** between this repo and `pryonai/claude-shared`

The primary risk isn't wrong formatting (CI catches that) — it's *locally-correct-but-structurally-wrong* contributions: an AI agent that helpfully adds content that passes CI but violates the editorial philosophy, or a contributor who adds a tip that is technically accurate but too obvious to have signal.

## Why This Approach

**Three-layer approach: enrich CLAUDE.md + richer templates + minimal CI validation**

Chosen over alternatives because:
- Documentation-only fails for AI agents that follow instructions literally but miss intent
- CI-only can't encode nuance, voice, or "why"
- Richer templates provide an *executable example* of the standard — the template itself demonstrates good quality, so a contributor copying it starts close to correct
- CI on section content (not just section existence) provides a hard floor that catches the worst violations mechanically

The mechanical layer protects against the lowest common denominator; the template layer sets the bar visually; CLAUDE.md gives the reasoning that makes both make sense.

## Key Decisions

### 1. What goes in CLAUDE.md vs. dev-docs/design.md

CLAUDE.md: **operational rules** — what to do, where to put things, constraints to follow right now.

`dev-docs/design.md`: **rationale** — why the rules exist, what was considered and rejected, how to reason about edge cases. Agents and contributors read this when they're making a decision that isn't covered by an explicit rule.

### 2. What the CLAUDE.md additions must cover

From the master prompt, these are the gaps between what currently exists and what contributors need:

**Voice standard (currently missing entirely):**
> "Direct, intellectually honest, respects engineering craft. Not corporate. Not hype. Earned confidence. The reader should finish thinking 'this is how I want to work' not 'my company is making me do this.'"

This applies to: docs/ files, community content prose, PR descriptions, commit messages.

**CLI architectural constraints (currently in code only, not in CLAUDE.md):**
- MinConfidence = 0.7 (hard floor — don't change without understanding the spec)
- Signal confidence values are spec-defined: tsconfig.json=1.0, package.json+typescript=0.8, .nvmrc=0.3 etc.
- Idempotency is a hard requirement: `agentic-coding init` twice = no changes the second time
- Three operations: OpCreate (write if absent), OpInject (sentinel-based append), OpManaged (BEGIN/END markers) — use the right one; never use Create for content that should be upgradeable
- Template variable: `{{.Version}}` not `{{.CLIVersion}}` for user-facing version strings

**Scope boundary (currently absent):**
- This repo: low-friction on-ramp + community knowledge base. Content must be *earned from real experience*.
- `pryonai/claude-shared`: structured plugin marketplace. Plugins, configurations, integrations.
- Graduation path: content validated across 3+ repos → promotion proposal → claude-shared
- Things that do NOT belong here: Pryon-specific tooling configs, unreproducible environment setups, hypothetical gotchas ("what if you run X")

**Key decisions not to revisit:**
- Go binary for CLI (not bash). Reason: universal binary, Claude Code writes the code.
- Cursor migration is best-effort in scope. Reason: detect and guide, don't automate conversion.
- All stack templates (TS/Python/Go/Terraform) ship in v1.0. Reason: committed scope.
- Maturity labels are exactly: draft, reviewed, proven, graduated, archived. Reason: enforced by CI.

### 3. What the richer templates must do

Each `_template.md` must:
- Show a **concrete bad example** and a **concrete good example** for the hardest section to get right
- Use HTML comments (`<!-- REQUIRED: ... -->`) for requirements, not prose
- Model the expected length and specificity in the template body itself (a one-sentence placeholder produces one-sentence contributions)

For gotchas specifically — the hardest to quality-control:
- "What went wrong" must describe a specific, real failure (not "Claude made a mistake")
- "Why it happens" must name the actual mechanism (not "it doesn't understand X")
- "The rule" must be imperative and specific enough to go directly into CLAUDE.md

For tips:
- Must describe an actionable behavior change (not just an observation)
- Must include at least one concrete example (command, code snippet, or before/after)

### 4. What CI validation should check

Add to `scripts/validate-frontmatter.py` or a new `scripts/validate-content.py`:

**Gotchas:**
- Required sections: `## What went wrong`, `## Why it happens`, `## The rule`
- "What went wrong" section: ≥50 words (prevents placeholder-level content)
- "The rule" section: must contain an imperative sentence (starts with verb like "Never", "Always", "When X, do Y")

**Tips:**
- Must contain at least one code block OR a specific command reference

**Guides:**
- Required sections: at least an intro + at least two `##` sections
- Minimum 300 words total

These are hard floors, not quality targets. A gotcha with 51 words in "What went wrong" can still be poor — but 0-word sections will be rejected.

### 5. dev-docs/design.md structure

The design document is the committed artifact that replaces `.claude/master-prompt-agentic-coding.md` for rationale purposes. It should contain:

1. **What this repo is and isn't** — the scope boundary, relationship to claude-shared
2. **Key decisions** — the "Do Not Revisit" list with brief rationale for each
3. **Voice and editorial standard** — the full prose description of the voice, with anti-examples
4. **CLI spec summary** — the non-obvious constraints, signal confidence values, operation types
5. **Community content philosophy** — what makes a gotcha/tip/guide valuable vs. noise
6. **Research foundation** — pointers to the original reports (still accessible at `.claude/` for the original author; documented so future contributors know they exist)

Length target: ~600-800 words. Dense but scannable. Not a design doc that reads like requirements — more like a "letter to the next maintainer."

## What This Does NOT Include

- Stack-specific content gaps (e.g., Python/Go gotchas community dirs are empty) — that's a content problem, not a structure problem. The right fix is the community contributing, not adding placeholder content.
- `promotion-proposal.yml` example — that's a CONTRIBUTING.md gap to fill separately.
- The `.claude/` reports themselves — they stay where they are, referenced but not committed.

## Open Questions

None — all resolved during the session.

## Resolved Questions

**Q: Should we commit `.claude/master-prompt-agentic-coding.md`?**
A: No. It's a session orchestration tool, not a developer reference. `dev-docs/design.md` extracts the durable decisions into a committed artifact.

**Q: Should we enrich CLAUDE.md only or create a design doc?**
A: Both. CLAUDE.md covers operational rules (what to do). `dev-docs/design.md` covers rationale (why it works this way). Agents read CLAUDE.md first and reach for design.md when making non-obvious decisions.

**Q: How much CI validation is appropriate without over-engineering?**
A: Hard floors on required sections + minimum content length. Not semantic validation. CI catches the worst violations; the template + CLAUDE.md catch the rest through guidance.
