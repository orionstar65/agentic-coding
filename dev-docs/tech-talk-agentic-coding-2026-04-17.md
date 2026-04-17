---
title: Agentic Coding at Pryon
sub_title: The practice, the tools, the community
author: Armando Guereca
theme:
  tokyonight-moon:
    slide_title:
      alignment: center
      font_size: 2
      bold: true
    default:
      margin:
        fixed: 2
      font_size: 2
options:
  end_slide_shorthand: true
---

<!--
  Running this presentation
  ─────────────────────────
  Requirements: presenterm 0.16+
    brew install presenterm

  Run from the repo root:
    presenterm dev-docs/tech-talk-agentic-coding-2026-04-17.md

  Navigation:
    space / → : next (respects pauses — each press reveals the next beat)
    ←         : previous
    q / Esc   : quit

  Best viewed in iTerm2, WezTerm, or Ghostty at 16pt+ font.
  Terminal.app works but won't render font_size scaling.
-->

# A question

<!-- pause -->

> How many of you have a README that's wrong right now?

<!-- pause -->

Don't raise your hand. Just think about it.

<!-- pause -->

It's been wrong for months. You know it.
You haven't fixed it because it doesn't feel urgent.

---

# The feedback loop problem

**January** — you write it

<!-- pause -->

**March** — it's wrong

<!-- pause -->

**July** — someone loses a day following it

<!-- pause -->

The connection is too distant. Nothing changes.

This has been true for **thirty years**.

---

# Documentation used to be passive

You write it → someone reads it *(maybe, someday)*

<!-- pause -->

**Now it's directive.**

<!-- pause -->

You write it → Claude reads it → Claude's next response changes.

**Today. This session.**

---

# The loop that closes

Claude gets something wrong

<!-- pause -->

↓

You write the rule — **3 minutes**

<!-- pause -->

↓

That mistake never happens again

---

# This is genuinely new

The feedback loop closes in **minutes, not months.**

<!-- pause -->

DevOps didn't have this.
TDD didn't have this.
Containers didn't have this.

<!-- pause -->

No prior practice shift created a mechanism where
documentation has an **immediate, visible consumer**
that acts on it.

---

# What the research actually says

**METR** (controlled study):

> *"Experienced developers were 19% slower in some scenarios."*

That result is in our docs. Not footnoted away.

<!-- pause -->

**DORA 2025:**

> *"AI is an amplifier. A mirror of your engineering culture."*

<!-- pause -->

Amplifiers don't change direction. They amplify it.

---

# The one thing

<!-- pause -->

**You're already teaching Claude.**

**You're just not writing it down.**

<!-- pause -->

Every correction you don't document —
you'll redo next session.

---

# What we built

<!-- column_layout: [1, 1] -->

<!-- column: 0 -->

## agentic-coding

The on-ramp.

- One command, any repo
- Community knowledge base
- CI-enforced quality
- Maturity: draft → proven

<!-- column: 1 -->

## claude-shared

The marketplace.

- SHA-pinned plugins
- Three tiers
- `pryon-baseline` — enforced
- InnerSource governance

<!-- reset_layout -->

---

# `agentic-coding init`

```bash
cd your-repo
agentic-coding init
```

<!-- pause -->

Creates:

- `CLAUDE.md` — context Claude reads every session
- `AI_GUIDELINES.md` — gotcha entries, architecture notes
- `/onboard` — orient Claude to your codebase
- `/sync-docs` — catch documentation drift
- `install-hooks.sh` — pre-commit + session hooks

---

# `pryon-baseline` — the floor

| Tier | Meaning |
|------|---------|
| **Enforced** | Force-installed. Cannot be disabled. |
| **Recommended** | Pre-vetted. Opt-in. |
| **Curated** | Reviewed. For specific workflows. |

<!-- pause -->

`pryon-baseline` is **Enforced** — every engineer, every session.

What it blocks: `.env` · credentials · destructive commands

---

# How knowledge accumulates

```
session → correction → gotcha (draft)
                              |
                 2+ people · 3+ repos
                              |
                    reviewed → proven
                              |
                   claude-shared (graduated)
```

<!-- pause -->

Low barrier to contribute.
High bar to become org infrastructure.

---

# Start today

```bash
cd your-repo
agentic-coding init
```

<!-- pause -->

```bash
claude plugin marketplace add \
  git@bitbucket.org:pryoninc/claude-shared.git

claude plugin install pryon-baseline
```

<!-- pause -->

Five minutes. Run `/onboard` in your first session.

---

# Live Demo

**Kevin** will show agentic coding in action.

Real session · real codebase · real corrections.

---

# What the community needs

Real failures from real sessions.

<!-- pause -->

A good gotcha:

- Specific observable behavior
- Names the mechanism — not "Claude got confused"
- Rule specific enough to paste into CLAUDE.md

<!-- pause -->

The CI validator enforces this. Vague submissions don't pass.

---

# One rule. Three minutes.

Next time Claude gets something wrong —

<!-- pause -->

**What rule was missing from CLAUDE.md?**

<!-- pause -->

Write it. Submit it. Three minutes.

<!-- pause -->

The gotcha you document today is the context
every engineer gets tomorrow.

**That compounds.**

---

# Questions

<!-- column_layout: [1, 1] -->

<!-- column: 0 -->

**Repos**

`pryoninc/agentic-coding`

`pryoninc/claude-shared`

**Docs**
```bash
./serve-docs.sh
```

<!-- column: 1 -->

**Start**
```bash
agentic-coding init
```

**Baseline**
```bash
claude plugin marketplace add \
  git@bitbucket.org:pryoninc/claude-shared.git

claude plugin install pryon-baseline
```

<!-- reset_layout -->
