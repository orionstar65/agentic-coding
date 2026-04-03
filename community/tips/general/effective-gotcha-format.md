---
title: "How to Write an Effective Gotcha Entry"
author: Armando Guereca
date: 2026-04-02
last_verified: 2026-04-02
tags:
  - General
content_type: tip
maturity: reviewed
description: "The 4-part format for gotcha entries that actually change agent behavior"
---

# How to Write an Effective Gotcha Entry

The correction loop is the most valuable habit in agentic coding: Claude gets something wrong, you correct it, you document the rule. The documentation is what makes the correction persist across sessions.

A gotcha entry that doesn't change agent behavior is wasted documentation. This format produces entries that work.

## The 4-part format

```markdown
### [Short title: what went wrong in 5-8 words]

**Context:** What were you doing? What task, what files, what state?
Be specific — "working on authentication" is too vague; "adding OAuth2 callback handler in handlers/auth.go" is useful.

**What went wrong:** The specific error or incorrect behavior. Paste the error message or describe the output exactly.
"Claude gave wrong output" is useless. "Claude generated a route handler that called services.UserService{} directly instead of using the injected dependency" is useful.

**Root cause:** Why did it happen? What was missing from context?
"Claude didn't know" isn't a root cause. "Claude defaulted to direct instantiation because CLAUDE.md didn't specify the dependency injection pattern" is a root cause.

**Rule:** What should Claude do differently? Write this as a directive, not a description.
Bad: "Claude should use dependency injection."
Good: "Always use injected dependencies passed to the handler constructor. Never instantiate service structs directly (e.g., services.UserService{}) inside handlers. See internal/handlers/handler.go for the constructor pattern."
```

## Speed over polish

Capture immediately, improve later. A rough gotcha entry written five minutes after the correction is 10x more valuable than a polished one written three days later — when you've already re-explained the same constraint twice.

Minimum viable gotcha: the rule. Even if you can't fill in context and root cause, document what Claude should do differently. You can fill in the rest during the next session when you have time.

## Good vs bad examples

**Bad gotcha:**

```
### Error handling
Claude doesn't handle errors correctly. Make sure to handle errors properly.
```

This tells Claude nothing specific. "Handle errors properly" doesn't change any behavior.

**Good gotcha:**

```
### Always wrap errors with fmt.Errorf, never return bare errors

**Context:** Reviewing a PR where Claude generated several new service functions.

**What went wrong:** Every error return was a bare error (`return err`), losing call-stack context.
In production debugging, we couldn't trace where in the call chain errors originated.

**Root cause:** CLAUDE.md mentioned error handling in passing but didn't specify the wrapping pattern.

**Rule:** Always wrap errors with context: `fmt.Errorf("functionName: %w", err)`.
Never return bare `err` from functions in internal/. The %w verb preserves the error chain for `errors.Is()` and `errors.As()`. See internal/service/user.go for examples.
```

## When to use a gotcha vs a CLAUDE.md architecture rule

**CLAUDE.md** is for rules that apply globally and should shape every session:

- Core patterns (dependency injection, error wrapping)
- Things Claude should never do
- Project-level constraints

**AI_GUIDELINES.md gotchas** are for specific situations that produced a specific failure:

- "When doing X, don't do Y because Z"
- Cases where the general rule doesn't obviously cover the specific situation
- Failures that happened in a specific file or module context

A gotcha that fires every session is probably a CLAUDE.md rule. A gotcha that fires when working in a specific part of the codebase belongs in AI_GUIDELINES.md.
