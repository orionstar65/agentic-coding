---
title: "Writing an Effective CLAUDE.md: A Practical Guide"
author: Armando Guereca
date: 2026-04-02
last_verified: 2026-04-02
tags:
  - General
content_type: guide
maturity: reviewed
description: "Step-by-step guide to writing CLAUDE.md that actually changes Claude's behavior"
---

# Writing an Effective CLAUDE.md: A Practical Guide

CLAUDE.md is read by Claude at the start of every session. It's not documentation for future engineers — it's instructions that execute immediately. This guide covers how to write one that actually works.

## Start with the architecture audit

Before writing a word, answer these questions about your project:

1. What are the 5-10 patterns that matter most in this codebase? (dependency injection, error handling, database access, test patterns...)
2. What mistakes does a new engineer typically make in week one?
3. What mistakes has Claude made in this codebase that you've had to correct?
4. What are the most important things NOT to do? (patterns that were tried and rejected)

These answers become your CLAUDE.md rules.

## The 5 components of a high-quality CLAUDE.md

**1. Project Overview (2-4 sentences)**

What this project does, who uses it, primary technology, where it lives. Descriptive prose. This helps Claude understand domain context.

```markdown
## Project Overview
Event processing service that ingests webhook events from Stripe, validates them,
and dispatches to downstream consumers. Built with Go 1.21 + Kafka + PostgreSQL.
Deployed on Kubernetes. Handles ~10M events/day at peak.
```

**2. Architecture Rules (imperative, specific)**

The core constraints. Write each rule with an "always" or "never" and the reason.

```markdown
## Architecture Rules

**Error handling:**
- Always wrap errors: `fmt.Errorf("functionName: %w", err)`. Never return bare errors.
- Never use panic() except in init() functions. Use errors with early returns.

**Service layer:**
- Business logic lives in internal/services/. Handlers call services; services call repositories.
- Services never write directly to the database. All DB access goes through repositories.

**Kafka:**
- Always use the typed consumer factory in internal/kafka/consumer.go, never create raw consumers.
- Message handlers must be idempotent. Kafka may deliver messages more than once.
```

**3. Documentation Alignment (workflow)**

```markdown
## Documentation Alignment
Update this file when architecture changes. Run /sync-docs after significant refactors.
The pre-commit hook will remind you when code files change without CLAUDE.md updates.
```

**4. Slash Command Reference (what's available)**

```markdown
## Slash Commands
- /onboard — survey the project and synthesize current state
- /sync-docs — find and fix semantic drift in documentation
```

**5. Gotchas Reference (pointer)**

```markdown
## Known Gotchas
See docs/AI_GUIDELINES.md. Pay particular attention to the Kafka section.
```

## Writing rules that work

The test: would this rule change behavior in a specific, observable way?

**Rules that don't work:**

- "Write clean code" — no specific behavior
- "Use good error handling" — no specific behavior
- "Follow Go conventions" — no specific behavior

**Rules that work:**

- "Always use `fmt.Errorf("context: %w", err)`. Never return bare `err`."
- "Never create raw http.Client instances. Use the factory in internal/httpclient/client.go."
- "Database transactions: use the TransactionManager in internal/db/transaction.go. Never call db.Begin() directly."

The difference: the working rules specify what to do, what not to do, and where the correct implementation lives.

## The evolution model

CLAUDE.md grows with the project. Start with:

- 3-5 architecture rules (the most important constraints)
- A pointer to AI_GUIDELINES.md
- The basic project description

Add rules when:

- Claude makes a mistake that reveals a missing constraint
- You're about to start on a complex part of the codebase that has specific requirements
- A PR review catches a pattern that shouldn't have been in the code

Remove rules when:

- The constraint no longer applies (you changed the pattern)
- The rule is too vague to actually change behavior
- The rule is covered more specifically by a gotcha in AI_GUIDELINES.md

## Versioning and reviewing

CLAUDE.md is code. Commit it with the same care as code:

- Include CLAUDE.md changes in the same commit as the architecture change they document
- PR description for a refactor should note what CLAUDE.md changes accompany it
- Code review should include a check that CLAUDE.md accurately reflects the new patterns

Run `git log --all --full-history -- CLAUDE.md` to see its history. A CLAUDE.md that hasn't changed in six months is almost certainly stale.

## Stack-specific guidance

The base CLAUDE.md from `agentic-coding init` includes stack-agnostic rules. The stack-specific partials add:

- **TypeScript**: ESM conventions, import paths, testing setup, type patterns
- **Python**: venv usage, import conventions, test runner, formatter
- **Go**: module structure, error handling, testing conventions
- **Terraform**: state management, module structure, naming conventions

After init, open CLAUDE.md and fill in the Project Overview and the most important architecture rules. The rest fills in as you encounter things Claude needs to know.
