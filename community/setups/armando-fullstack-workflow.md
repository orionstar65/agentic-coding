---
title: "Armando's Fullstack Agentic Workflow"
author: Armando Guereca
date: 2026-04-02
last_verified: 2026-04-02
tags:
  - General
content_type: setup
maturity: draft
description: "A personal workflow for TypeScript/Go fullstack development using Claude Code + CE + Superpowers"
---

# Armando's Fullstack Agentic Workflow

A personal setup for fullstack TypeScript (frontend) + Go (backend) development. Evolves as I learn what works.

## Tool stack

- **Claude Code** (Enterprise)
- **Compound Engineering** — for structured workflow and parallel review
- **Superpowers** — for TDD enforcement and plan execution
- **Beads** — for complex multi-session features
- **Context7** — for library documentation on research sessions

## Session types and plugin selection

Not every session needs every plugin. Context budget is real.

**Planning/Design session:**

- CE (brainstorming first, always)
- No Beads, no Context7
- Goal: a written plan or spec, not code

**Implementation session:**

- CE + Superpowers (TDD workflow)
- Add Beads if this is session 2+ on a multi-session feature
- Add Context7 if implementing against a library I haven't used recently
- Goal: working, tested code with CLAUDE.md updated

**Research session:**

- CE + Context7
- No Beads
- Goal: understanding a library/technology, not shipping code

**Quick fix / single-task session:**

- Just CLAUDE.md — no plugins
- Goal: fix the thing, update docs if a gotcha emerged, done

## CLAUDE.md structure

I keep CLAUDE.md at around 200-400 lines. Sections:

1. **Project Overview** — 3 sentences, what it does, who uses it, technology
2. **Architecture Rules** — 8-15 rules, imperative, specific
3. **Go-specific** — error handling, module conventions, testing
4. **TypeScript-specific** — ESM, testing setup, import conventions
5. **Documentation Alignment** — when to update, when to run /sync-docs
6. **Slash Commands** — what's available
7. **Known Gotchas** — pointer to AI_GUIDELINES.md, note the most critical section

The Go and TypeScript sections are injected by `agentic-coding init`; I customize them based on our specific patterns.

## Gotcha capture rhythm

I add to AI_GUIDELINES.md after every session that produced a correction. The rule I follow: if I said "that's wrong because..." more than once in a session, at least one of those corrections gets documented before I close the session.

Current AI_GUIDELINES.md has 23 entries after 4 months. Roughly 1-2 new entries per week. The compounding is real — I correct Claude on something new almost every week, but I almost never correct the same thing twice.

## The weekly /sync-docs habit

Every Friday afternoon (when I remember): run `/sync-docs` in any codebase I've made significant changes to that week. Takes 5-10 minutes, catches documentation drift before it compounds.

The weeks I skip this are the weeks I notice Claude making slightly wrong suggestions the following week.

## Multi-session features with Beads

For features that will take 3+ sessions:

1. Initialize Beads in stealth mode: `bd init --stealth`
2. Create a parent issue for the feature
3. Break it into sub-issues with dependencies
4. Each session: `bd ready --json` to see what's next, `bd update --status in_progress` when starting, `bd close` when done
5. Claude reads the open issues at session start via the SessionStart hook

This eliminates the "what was I working on?" overhead at session start for complex features. Worth the setup cost for anything that'll take more than a day.

## The biggest thing I changed

I used to write all my corrections in-context ("no, do it this way") and close the session. The corrections would recur next session.

Now I write every non-trivial correction into AI_GUIDELINES.md before I close the session. Takes 3-5 minutes. The compounding is immediately noticeable: in month three, Claude makes substantially fewer corrections in areas I've been working in than in areas I'm entering fresh.

The documentation is not overhead. It is the highest-leverage work in the session.
