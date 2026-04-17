---
title: "Getting Started with Agentic Coding: Your First Week"
author: Armando Guereca
date: 2026-04-02
last_verified: 2026-04-02
tags:
  - General
content_type: guide
maturity: reviewed
description: "Hands-on walkthrough from zero to productive agentic coding practice in your real codebase"
---

# Getting Started with Agentic Coding: Your First Week

This guide walks you through the first week — not the ideal first week, but a realistic one. Expect things to go wrong. That's the point.

## Prerequisites

- Claude Code installed and authenticated (`npm install -g @anthropic-ai/claude-code && claude auth login`)
- One real codebase you work in regularly
- 60 minutes for the first session

## Day 1: Bootstrap and first session

**Install the CLI and initialize your repo:**

```bash
GOPRIVATE=bitbucket.org/pryoninc go install bitbucket.org/pryoninc/agentic-coding/cli/cmd/agentic-coding@latest
cd your-repo
agentic-coding init
```

This creates `CLAUDE.md`, `docs/AI_GUIDELINES.md`, and `.claude/commands/` with `/onboard` and `/sync-docs`.

**Fill in CLAUDE.md immediately** (before your first session):

Open CLAUDE.md and fill in the Project Overview section with 2-4 sentences about what this project does. This is the single most important thing you can do before starting.

You don't need perfect architecture rules yet. Start with what you know:

- What is this project? (2 sentences)
- What's the most important architectural constraint? (1 rule)
- What pattern do people typically get wrong? (1 rule)

That's enough for day one.

**Your first session:**

Open Claude Code: `claude` in your terminal.

Run `/onboard`. Read what Claude produces. Is it accurate? If it describes something incorrectly, note it — that's your first CLAUDE.md improvement.

Pick a real task. Scope it to something you could complete in 30 minutes manually. Tell Claude what you want to accomplish.

## What to expect in the first session

Claude will get some things right. It will probably get some things wrong.

When it gets something wrong:

1. Correct it in context: "That's not right because [reason]. Do [alternative] instead."
2. After the session: add that constraint to CLAUDE.md or AI_GUIDELINES.md.

This is the correction loop. Running it consistently is the whole practice.

If Claude gets everything right in the first session, your task was probably too simple. Pick harder tasks.

## Day 1 end-of-session ritual

Before you close Claude:

1. Did Claude get anything wrong? Write one gotcha entry in `docs/AI_GUIDELINES.md`.
2. Is there an architecture rule missing from CLAUDE.md? Add it.
3. Commit the changes. Both the code change and the CLAUDE.md update in the same commit.

This takes 5 minutes. It's the most important 5 minutes of the session.

## Days 2-3: Build the loop

Repeat the pattern:

- Start with `/onboard` or just describe the task
- Do real work
- End with documentation updates if anything needed correction

By day three, you should have at least 3 gotcha entries and at least 5 CLAUDE.md architecture rules.

**Signs the loop is working:**

- Claude makes fewer corrections in day 3 than day 1
- You find yourself writing "Claude doesn't know that..." less
- The session starts feeling more like delegation than direction

**Signs it isn't working:**

- You're still correcting the same things you corrected on day 1
- Claude is making mistakes that aren't in AI_GUIDELINES.md
- You haven't updated CLAUDE.md or AI_GUIDELINES.md since init

If the same correction is needed twice, it should be in CLAUDE.md by now.

## Days 4-5: Harder tasks and review

Push the scope of what you delegate. Instead of "add input validation," try "implement the new user registration flow end-to-end, with tests for all the edge cases in the acceptance criteria."

This is where you'll discover the limits of what's in CLAUDE.md. Claude will make decisions you didn't anticipate — some correct, some not. Review the full output carefully before accepting it.

Review questions:

- Does this match my intent?
- Are the tests actually testing the right things?
- Is there anything here that violates a constraint not in CLAUDE.md?

If the answer to the last question is yes: that's a CLAUDE.md update.

## What to install

After your first week of real usage, consider the Pryon starter pack:

```bash
claude plugin marketplace add git@bitbucket.org:pryoninc/claude-shared.git
claude plugin install pryon-baseline
```

Wait until you have a week of experience first. Installing plugins before you know what you need adds cognitive overhead without corresponding value.

## Week 2 and beyond

The practice is now: do real work, close the correction loop, keep CLAUDE.md current.

Run `/sync-docs` after any significant architectural change to catch documentation drift.

Share what you learned in `community/` — a tip that would have helped you in week one is worth five minutes to write. That's the point of this repo.
