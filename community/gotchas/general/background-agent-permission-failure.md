---
title: "Background Agents Fail Silently Without Pre-Approved Tools"
author: Armando Guereca
date: 2026-04-02
last_verified: 2026-04-02
tags:
  - General
content_type: gotcha
maturity: proven
description: "Background subagents can't receive interactive tool approval prompts and fail silently, causing work to collapse back into the main session and abandoning any structured tracking"
---

# Background Agents Fail Silently Without Pre-Approved Tools

## What went wrong

A multi-work-area session was planned with background subagents handling parallel work streams. Beads issues were created to track each area. The background agents were dispatched but all failed — each returned a message saying it needed Bash and Write permissions that couldn't be approved interactively. The work fell back to the main session. Once in the main session, the beads tracking was abandoned because the workflow had deviated from the plan and discipline broke down.

The result: all 12 beads issues stayed open despite everything being completed. They had to be bulk-closed retroactively with `bd close` at the end of the session.

## Why it happens

Claude Code's permission system is designed around interactive approval: when a tool requires permission, the user is prompted to allow or deny it. This works in the main session where there's a human watching. **Background agents run without a human in the loop** — they can't pause execution to request approval. If a tool isn't in `allowedTools`, the agent hits a permission wall and stops.

This failure is quiet. The agent reports a polite error and exits. There's no loud failure that forces a correction. The work just doesn't happen.

The second failure (beads tracking collapse) is a downstream effect. Once you're debugging why agents failed and manually executing work, the structured workflow is gone. Issue tracking requires discipline that's easy to skip when you're already off-script.

## The fix

**Part 1: Pre-approve tools before dispatching background agents.**

Add `allowedTools` to `.claude/settings.json`. Running `./install-hooks.sh` does this automatically:

```json
{
  "allowedTools": [
    "Read", "Write", "Edit", "MultiEdit",
    "Glob", "Grep", "Bash",
    "WebFetch", "TodoWrite", "TodoRead"
  ]
}
```

This applies to the entire project directory. Background agents inherit these permissions and can execute without prompts.

Security note: `allowedTools` pre-approves without asking. Review the list for your team's risk tolerance. `Read`, `Glob`, `Grep` are always safe. `Bash` is the broadest — it allows arbitrary shell commands. For tighter control, use `Bash(git *)` or `Bash(go *)` syntax to restrict to specific command patterns.

**Part 2: Close beads issues before deviating from the plan.**

If a workflow breaks down mid-session, run `bd list --status=in_progress` before switching approaches. Close anything that's actually done. Don't let the issue list drift. The beads session close protocol exists for exactly this reason.

## The rule

Before dispatching any background subagent, verify `.claude/settings.json` has `allowedTools` configured. If it doesn't, either run `./install-hooks.sh` or add the list manually. Never assume a background agent will work without pre-approved tools.

When a planned workflow breaks down and you switch to manual execution: **close the beads issues you complete as you complete them**, not retroactively at the end.
