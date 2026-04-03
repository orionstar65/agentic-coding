---
title: "Plugin Token Costs and Context Budget Management"
author: Armando Guereca
date: 2026-04-02
last_verified: 2026-04-02
tags:
  - General
content_type: gotcha
maturity: proven
description: "Why loading all plugins simultaneously degrades Claude's output quality, and how to choose per session"
---

# Plugin Token Costs and Context Budget Management

**Context:** Running a moderately complex session with Compound Engineering, Superpowers, Beads, and Context7 all enabled simultaneously.

**What went wrong:** Sessions started to feel sluggish. Claude was giving shorter responses. References to earlier parts of the conversation were getting cut off or wrong. Claude started completing tasks with less depth than in earlier sessions.

The symptom that made it obvious: Claude said something clearly incorrect about code it had written earlier in the same session, as if it had forgotten.

**Root cause:** Context window saturation. Loading Compound Engineering (~36,000 tokens), Superpowers (~2,000 tokens), Beads (~1,500 tokens), and Context7 (variable, but significant on library lookups) consumes a substantial portion of the context window before any project content loads.

In a Claude 200K context window:

- Compound Engineering: ~36,000 tokens (18% of window)
- Superpowers: ~2,000 tokens (1%)
- Beads: ~1,500 tokens (0.75%)
- Context7 per library lookup: ~5,000-15,000 tokens (2.5-7.5%)
- CLAUDE.md + AI_GUIDELINES.md: ~2,000-5,000 tokens (1-2.5%)
- Your project files and conversation: the remainder

When four plugins plus Context7 lookups plus CLAUDE.md plus a non-trivial codebase all load simultaneously, you're consuming 25-30%+ of the window before any actual work happens. As the session grows, old context falls off — and that's where the degradation comes from.

**Rule:** Choose 2-3 plugins per session type based on what you're doing. Don't load everything every session.

Recommended session configurations:

| Session type | Plugins |
|---|---|
| Routine feature work | CE (for workflow) + Superpowers (for TDD) |
| Research / library evaluation | CE + Context7 |
| Multi-session feature (complex) | CE + Beads |
| Architecture / design | CE (brainstorm first) |
| Quick fixes / small changes | Just CLAUDE.md — no plugins needed |

Disable plugins you're not using for a given session. The overhead of loading them is real and compounds as the session grows.

For Compound Engineering specifically: the full plugin loads all 29 agents even if you never use them. If you're only using the workflow structure and not the specialized reviewers, consider whether you can use Superpowers alone for lighter overhead.

**Longer-term fix:** When a session is going to require both library research (Context7) and multi-session tracking (Beads), consider splitting the work: research session with Context7, then implementation session with Beads.
