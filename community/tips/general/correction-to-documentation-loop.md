---
title: "The Correction-to-Documentation Loop"
author: Armando Guereca
date: 2026-04-02
last_verified: 2026-04-02
tags:
  - General
content_type: tip
maturity: reviewed
description: "Turn every Claude correction into a rule that prevents the same mistake forever"
---

# The Correction-to-Documentation Loop

Every time you correct Claude, you've identified something it didn't know about your codebase. That knowledge disappears when the session ends — unless you write it down.

The correction loop turns one-time corrections into permanent rules.

## The 3 steps

**1. Claude errs.** It produces something wrong — uses a pattern you've ruled out, misses a constraint that isn't obvious from the code, suggests something that would have worked six months ago.

**2. You correct.** You tell Claude what's wrong and what to do instead.

**3. You document.** Before you close the session, add the rule to `docs/AI_GUIDELINES.md`. Three minutes.

Done. In every future session, Claude starts with that constraint already known.

## How to phrase corrections as rules

A correction in session: "No, don't use `http.DefaultClient`. Create an `http.Client` with an explicit timeout."

Translated to a rule in AI_GUIDELINES.md:

```
### Always set explicit HTTP client timeouts

**Context:** Writing API client code or handlers that call external services.

**What went wrong:** Claude used http.DefaultClient with no timeout, causing indefinite hangs on unresponsive services.

**Root cause:** CLAUDE.md didn't specify the HTTP client pattern.

**Rule:** Always create an http.Client with a timeout. Never use http.DefaultClient.
Use the factory in internal/httpclient/client.go. Default timeout: 30s for user-facing, 10s for health checks.
```

The rule is more specific than the correction. It includes the location of the right implementation, specific timeout values, and the context where it applies. This is what makes the rule actually work.

## Why documentation is more durable than in-context correction

In-context correction lasts for the current session. A rule in AI_GUIDELINES.md lasts indefinitely — or until you explicitly remove it because the underlying constraint changed.

In a session, Claude can drift from a correction you made earlier as context fills up and the correction gets further from the active window. A rule in CLAUDE.md is always in the active window.

## When the loop is working

Signs the correction loop is working:

- Your AI_GUIDELINES.md has more than 5 entries after a month of real usage
- You can't remember the last time Claude made the same mistake twice
- When a new engineer runs `/onboard`, the gotcha list reads like a useful orientation

Signs it isn't working:

- You find yourself saying "Claude, I told you about this last session" more than once a week
- Your AI_GUIDELINES.md looks the same as when `agentic-coding init` created it
- The same architectural mistake appears in multiple PRs

## Minimum viable loop

You don't need to write a complete gotcha entry immediately. The minimum is:

```markdown
### [date] — Don't use http.DefaultClient, use internal/httpclient/client.go
```

That's it. One line. You can come back and fill in the full format later. The rule is captured. The loop ran.
