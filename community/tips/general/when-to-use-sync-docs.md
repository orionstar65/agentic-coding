---
title: "When (and When Not) to Use /sync-docs"
author: Armando Guereca
date: 2026-04-02
last_verified: 2026-04-02
tags:
  - General
content_type: tip
maturity: reviewed
description: "The three triggers for running /sync-docs and what it's actually good at catching"
---

# When (and When Not) to Use /sync-docs

`/sync-docs` finds semantic drift between your documentation and your current codebase. Used well, it keeps your CLAUDE.md and AI_GUIDELINES.md accurate. Used wrong, it's a lot of noise for little value.

## What /sync-docs does

It reads all documentation files (CLAUDE.md, AI_GUIDELINES.md, README, anything in docs/) and reads the current codebase structure, then looks for divergence:

- Forward-looking language that's now past-tense ("we will migrate X" when X is done)
- References to methods, modules, or files that no longer exist or have been renamed
- Architectural descriptions that describe a previous state
- Gotcha entries that describe problems solved at the structural level (so they can be removed or updated)
- Obvious documentation gaps for new patterns that emerged since the docs were written

## The three triggers

**1. After a significant refactor**

When you restructure the codebase — rename modules, change the layering pattern, migrate to a new framework — documentation drifts immediately. Run `/sync-docs` before the refactor PR merges.

**2. Before starting a major new feature**

If you haven't worked in a part of the codebase for a month or two, your documentation may describe it incorrectly. Run `/sync-docs` to catch drift before you give Claude stale rules to work with.

**3. When Claude starts making "old" suggestions**

If Claude keeps suggesting patterns you deprecated, mentions files that no longer exist, or cites constraints that no longer apply — that's a sign your documentation has drifted. `/sync-docs` will find what changed.

## What it doesn't catch

`/sync-docs` is not a semantic correctness checker. It looks for textual divergence, not logical correctness. It will catch "the function is named `CreateUser` but docs say `AddUser`" — it won't catch "this function's behavior has changed in a subtle way."

It also won't catch missing documentation for changes you haven't committed yet. It works on what's in the files, not what's in your head.

## When not to run it

Don't run `/sync-docs` every session. It consumes context and produces noise when there's nothing to find. A well-maintained CLAUDE.md that gets updated with architectural changes needs `/sync-docs` only after significant shifts.

If you're updating CLAUDE.md continuously (adding gotchas, updating architecture rules as they change), `/sync-docs` is a periodic backup check — not a primary maintenance mechanism.

Run it from the Claude Code terminal or as a slash command:

```
/sync-docs
```

`/sync-docs` will print a summary of what it found before making any changes. Review that summary — don't just accept all suggestions automatically.

## Responding to sync-docs output

When `/sync-docs` finds something:

- **Unambiguous stale reference** (function renamed, module moved): accept the fix
- **Architectural description that's outdated**: Claude will flag it and ask how to update — this is a judgment call you should make
- **Gotcha that might be resolved**: verify before removing — if Claude suggests removing a gotcha because the "underlying issue is fixed," confirm that the fix is at the structural level, not just that you haven't hit the bug lately
- **Missing documentation**: accept new entries Claude suggests, then review them for accuracy before committing
