---
title: "Building Custom Slash Commands for Your Workflow"
author: Armando Guereca
date: 2026-04-02
last_verified: 2026-04-02
tags:
  - General
content_type: guide
maturity: draft
description: "How to create project-specific slash commands that automate your most common multi-step workflows"
---

# Building Custom Slash Commands for Your Workflow

Slash commands are markdown files that Claude reads and executes. They're how you encode multi-step workflows that you run repeatedly — `/onboard`, `/sync-docs`, `/review-pr`, `/deploy-checklist`.

## How Claude discovers commands

Place a markdown file in `.claude/commands/` in your repository. Claude sees it as a slash command named after the file: `onboard.md` becomes `/onboard`.

```
.claude/
  commands/
    onboard.md      → /onboard
    sync-docs.md    → /sync-docs
    review-pr.md    → /review-pr
```

`agentic-coding init` creates `/onboard` and `/sync-docs` by default. Everything else is yours to build.

## Anatomy of a slash command

A slash command is a prompt, not code. Write it the way you'd brief Claude for a task:

```markdown
# /review-pr

Review the current PR for the following, in order:

1. Read the PR description and understand the intent
2. Read all changed files: `git diff main...HEAD`
3. Check for:
   - Missing error handling (always wrap with fmt.Errorf)
   - Database access outside the repository layer
   - Tests missing for new public functions
   - CLAUDE.md updates if architecture changed
4. For each issue found, note: file, line, what's wrong, what it should be
5. Summarize: approve, approve with minor comments, or request changes
```

## The $ARGUMENTS placeholder

Use `$ARGUMENTS` to pass parameters:

```markdown
# /explain

Explain the function or concept: $ARGUMENTS

1. Find the relevant code (search for $ARGUMENTS in the codebase if it's a function name)
2. Explain what it does in plain language
3. Note any non-obvious behavior or constraints
4. Give a usage example
```

Called as: `/explain UserAuthService.validateToken`

## The /onboard pattern: reading multiple files + synthesizing

The standard `/onboard` pattern is useful for any "orient me to this context" command:

```markdown
# /onboard

Survey the project and synthesize what you need for an effective session.

1. Read CLAUDE.md — extract: project overview, architecture rules, key constraints
2. Read docs/AI_GUIDELINES.md — extract: top 3 most important gotchas
3. Run `ls -la` and `ls -la src/` or `ls -la internal/` — understand the structure
4. Read the package manifest (package.json, go.mod, pyproject.toml, or equivalent)
5. Read README.md if it exists

Synthesize:
- What this project does (your understanding, not a quote)
- The tech stack
- The 3 architecture rules most relevant to coding
- The top 3 gotchas to avoid
- Any documentation gaps you noticed
```

A custom variant for a specific module:

```markdown
# /onboard-auth

Orient me to the authentication subsystem.

1. Read CLAUDE.md authentication section
2. Read internal/auth/ directory structure
3. Read internal/auth/service.go and internal/auth/token.go
4. Read the relevant sections of docs/AI_GUIDELINES.md
5. Check test coverage: what tests exist, what's missing

Summarize: how auth works, the session token format, the key functions,
and the top 3 things to be careful about when making changes here.
```

## The /sync-docs pattern: comparing documentation to code

```markdown
# /sync-docs

Find semantic drift between documentation and current codebase.

1. Read CLAUDE.md, docs/AI_GUIDELINES.md, and README.md
2. Read the directory structure and key source files
3. Find:
   - References to functions/modules that no longer exist
   - Architecture descriptions that don't match current patterns
   - Forward-looking language that's now past tense
   - Missing documentation for new patterns

For unambiguous issues (renamed function, moved module): fix directly and show what changed.
For judgment calls (whether a gotcha is resolved, how to describe new patterns): explain the issue and ask.

End with a list of what was fixed and what needs review.
```

## Tips for effective slash commands

**Keep them focused.** A command that does one thing well is used more often than a command that tries to do everything. `/onboard` for project orientation, `/review-pr` for PR review, `/deploy-checklist` for deployment — each distinct.

**Include output format instructions.** Tell Claude how to format the result. Unstructured output from multi-step commands is hard to parse. "Summarize as: 1. What was done, 2. Issues found, 3. Questions" produces consistently useful output.

**Reference specific files and patterns.** Instead of "check error handling," say "check that all errors are wrapped with `fmt.Errorf` and that no errors are returned as bare `err`." Specificity reduces noise.

**Build commands for the tasks you repeat.** If you've had to write the same multi-step prompt three times, it belongs in a slash command. The overhead of creating a command is five minutes; the benefit is every session where you use it.
