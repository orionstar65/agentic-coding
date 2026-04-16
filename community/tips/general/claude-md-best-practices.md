---
title: "What Makes a CLAUDE.md Actually Work"
author: Armando Guereca
date: 2026-04-02
last_verified: 2026-04-02
tags:
  - General
content_type: tip
maturity: reviewed
description: "The difference between informational and directive CLAUDE.md, with the 3 sections every project needs"
---

# What Makes a CLAUDE.md Actually Work

Most CLAUDE.md files fail quietly. They contain accurate descriptions of the project, and Claude reads them and then proceeds to ignore them — not because Claude is defective, but because the file is written as documentation rather than instructions.

## The directive vs informational distinction

**Informational CLAUDE.md** (doesn't change behavior):

```markdown
The project uses TypeScript with ESM modules.
We have a service layer and a handler layer.
Database queries go through the repository layer.
```

**Directive CLAUDE.md** (changes behavior):

```markdown
Always use ES module imports (`import`/`export`). Never use `require()` or `module.exports`.
All business logic belongs in the service layer (src/services/). Handlers (src/handlers/) call services; they never contain business logic.
All database access goes through repository classes in src/repositories/. Never write raw SQL or call the database client directly from services or handlers.
```

The difference: directives use imperative voice and specify the alternative that's forbidden. "Always X, never Y" is a directive. "The project uses X" is not.

## The 3 sections every CLAUDE.md needs

**1. Project Overview** (2-4 sentences, descriptive)

What this project does, the primary technology, and who uses it. This helps Claude understand the domain context. Descriptive prose is fine here.

```markdown
## Project Overview
REST API service for user authentication and session management.
Built with Go 1.21 + PostgreSQL 15. Deployed on AWS ECS.
Serves the frontend at bitbucket.org/pryoninc/example-app.
```

**2. Architecture Rules** (imperative, specific)

The constraints that most affect coding decisions. These are the rules Claude should follow on every task. Use "always" and "never" explicitly.

```markdown
## Architecture Rules
- Always use dependency injection; constructor functions receive dependencies as parameters
- Never instantiate services or repositories directly inside handlers
- Error handling: always wrap with fmt.Errorf("context: %w", err); never swallow errors with _
- Database transactions: always use the TransactionManager in internal/db/; never begin transactions manually
```

**3. Known Gotchas reference** (pointer to AI_GUIDELINES.md)

```markdown
## Known Gotchas
See docs/AI_GUIDELINES.md for the full list of known issues and constraints.
Pay particular attention to the authentication and database sections.
```

## The audit test

If you're not sure whether a CLAUDE.md entry is a directive: ask Claude to violate it.

In a new session, say "write a handler that calls the database directly." If Claude resists (citing the rule) or hedges ("I want to note this deviates from the architecture rules..."), the rule is working. If Claude writes the handler without comment, the rule isn't specific enough.

## Common mistakes

**Too vague:** "Use clean code principles" or "Follow best practices" — these don't change any specific behavior.

**Missing the forbidden alternative:** "Use the repository pattern" is weaker than "Use the repository pattern; never write SQL directly in service functions."

**Written once, never updated:** CLAUDE.md describes the project as it was when you wrote it. After a major refactor, old rules may actively mislead Claude. Update CLAUDE.md in the same commit as the architecture change.

**Missing the AI_GUIDELINES reference:** If Claude doesn't know to look for the gotcha list, it won't. Always include a pointer.

## How long should CLAUDE.md be?

Long enough to cover the architecture rules that most affect coding decisions. Short enough that Claude reads the whole thing without truncating.

A practical target: 100-400 lines. A 30-line CLAUDE.md that says "always X" and "never Y" for the 5-10 most important constraints is more valuable than a 1000-line CLAUDE.md that describes everything descriptively.
