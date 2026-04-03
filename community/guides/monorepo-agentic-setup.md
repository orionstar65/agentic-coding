---
title: "Setting Up Agentic Coding in a Monorepo"
author: Armando Guereca
date: 2026-04-02
last_verified: 2026-04-02
tags:
  - General
content_type: guide
maturity: draft
description: "How to structure CLAUDE.md, gotchas, and slash commands across a monorepo"
---

# Setting Up Agentic Coding in a Monorepo

Monorepos have two levels of context: the organization-level constraints that apply everywhere, and the package-level constraints specific to each service or library. Structure your agentic setup to match.

## The two-level CLAUDE.md model

**Root CLAUDE.md** — organization-level rules:

- Technology standards that apply across all packages
- Cross-cutting constraints (security, data handling, deployment)
- How the monorepo is organized and how packages relate
- Pointer to package-level CLAUDE.md for package-specific rules

**Package-level CLAUDE.md** — package-specific rules:

- Architecture patterns specific to this package
- Dependencies and how to use them
- Testing conventions for this package
- Gotchas that only apply here

```
monorepo/
├── CLAUDE.md           ← org-level rules
├── docs/
│   └── AI_GUIDELINES.md  ← org-level gotchas
├── packages/
│   ├── auth-service/
│   │   ├── CLAUDE.md   ← auth-specific rules
│   │   └── docs/
│   │       └── AI_GUIDELINES.md  ← auth-specific gotchas
│   └── event-processor/
│       ├── CLAUDE.md   ← event-processor-specific rules
│       └── docs/
│           └── AI_GUIDELINES.md
```

## What goes where

**Root CLAUDE.md:**

```markdown
## Organization Standards

TypeScript: All packages use ESM. Always import with .js extensions.
Testing: Jest with ts-jest/default-esm preset for all TypeScript packages.
Error handling: Always use typed error classes; never throw plain Error objects.
API contracts: OpenAPI specs live in api/ directories and are authoritative.

## Package-specific rules
See each package's CLAUDE.md for package-specific architecture constraints.
```

**Package CLAUDE.md:**

```markdown
## auth-service

## Project Overview
OAuth2 + API key authentication service. Issues and validates tokens for all Pryon products.

## Architecture Rules
- Session tokens are JWTs signed with the private key in internal/keys/. Never generate or validate tokens elsewhere.
- Always use the TokenFactory in internal/token/factory.go. Never construct token payloads directly.
- Token validation is synchronous. Never make external calls during token validation (latency).
```

## The `--monorepo` flag

`agentic-coding init --monorepo` enables recursive stack detection. Instead of detecting the stack at the root, it walks subdirectories looking for package manifests and scaffolds a CLAUDE.md at the root plus detection for each sub-package.

The root CLAUDE.md gets org-level boilerplate. You fill in the cross-cutting standards. Individual package CLAUDE.md files get stack-specific partials based on what's detected in each subdirectory.

## Session context in a monorepo

When working in a specific package, start your session from the package directory — or use `/onboard` with a path argument to focus on a specific package.

The challenge in large monorepos: Claude reads CLAUDE.md from the current directory and walks up to find parent CLAUDE.md files. If you're working in `packages/auth-service/`, Claude reads both the auth-service CLAUDE.md and the root CLAUDE.md.

This is the behavior you want — org rules + package rules — but it consumes context. For very large monorepos with many packages, keep CLAUDE.md files focused on the rules that actually change Claude's behavior. A 5,000-word CLAUDE.md consumes significant context budget.

## Shared gotchas vs package-specific gotchas

**Root AI_GUIDELINES.md** — gotchas that apply across the whole repo:

- Cross-package import mistakes
- Build system gotchas
- Deployment and infrastructure errors
- Security patterns that apply everywhere

**Package AI_GUIDELINES.md** — gotchas specific to that package:

- Third-party library-specific issues
- Patterns specific to this package's domain
- Mistakes specific to this package's architecture

When a gotcha happens in a specific package and might be relevant elsewhere, copy it up to the root AI_GUIDELINES.md with more context. "The auth-service has this constraint" → "Any service that handles tokens has this constraint."

## Slash commands in monorepos

A root-level `/onboard` can orient Claude to the whole monorepo. Each package can also have its own `/onboard` for deep-dives:

```
monorepo/
├── .claude/commands/
│   ├── onboard.md          ← root onboard: whole monorepo
│   └── sync-docs.md
├── packages/auth-service/
│   └── .claude/commands/
│       └── onboard.md      ← package onboard: auth service deep-dive
```

The package-level `/onboard` is more useful for day-to-day work in that package — it focuses on the specific architecture, key files, and gotchas without surveying the whole monorepo.
