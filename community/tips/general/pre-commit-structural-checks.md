---
title: "Pre-Commit Hooks: Check Structure, Not Semantics"
author: Armando Guereca
date: 2026-04-02
last_verified: 2026-04-02
tags:
  - General
content_type: tip
maturity: reviewed
description: "The principle that makes pre-commit hooks worth having in agentic coding workflows"
---

# Pre-Commit Hooks: Check Structure, Not Semantics

When Claude writes code, semantic correctness is Claude's job. Your test suite is the semantic check. But structural checks — does this file exist, does this pattern match conventions, is this config key present — can be encoded in pre-commit hooks with high reliability and low noise.

## The principle

Structure is deterministic. "Does this import start with the right prefix?" has an unambiguous answer. "Is this implementation correct?" does not.

Hooks that check structure fire reliably and have low false positive rates. Hooks that attempt semantic validation — "is this logic sound?" — are either too strict (blocking valid code) or too loose (missing the thing you care about).

Claude rarely breaks file structure by accident. When it does, a structural check catches it immediately, before the code reaches review.

## Effective structural checks

**Import conventions:**

```bash
# Ensure all internal packages use the correct module path
if git diff --cached --name-only | grep -q '\.go$'; then
    if git diff --cached | grep '^+.*import' | grep -v 'bitbucket.org/pryoninc/'; then
        echo "Warning: imports may be using incorrect module path"
    fi
fi
```

**Required files present:**

```bash
# Ensure new service directories have required files
for dir in $(git diff --cached --name-only | grep 'internal/services/' | xargs -I{} dirname {} | sort -u); do
    if [ ! -f "$dir/service.go" ]; then
        echo "Missing service.go in $dir"
        exit 1
    fi
done
```

**Config key validation:**

```bash
# Ensure required environment variables are documented
if git diff --cached --name-only | grep -q 'config\.go'; then
    if git diff --cached -- config.go | grep '^+.*os\.Getenv' | grep -v 'os.Getenv("TEST'; then
        echo "Note: new environment variable. Update .env.example if needed."
    fi
fi
```

**CLAUDE.md freshness reminder:**

```bash
# Remind developer to update CLAUDE.md when architecture files change
if git diff --cached --name-only | grep -qE '\.(go|ts|py|tf)$'; then
    if ! git diff --cached --name-only | grep -q 'CLAUDE.md'; then
        echo "Reminder: changed code files without updating CLAUDE.md."
        echo "If this was an architectural change, update CLAUDE.md."
        echo "To bypass: git commit --no-verify"
    fi
fi
```

## What to avoid

**Semantic checks that fail on valid code:**

```bash
# Too broad — will catch legitimate use cases
if git diff --cached | grep '^+.*\.unwrap()'; then
    echo "Error: don't use .unwrap()"
fi
```

If `.unwrap()` is valid in test code, this check creates friction every time.

**Checks that run slowly:**
Hooks that take more than a few seconds train developers to bypass them. Keep structural checks fast.

**Checks that block with no way to bypass:**
Always provide a `--no-verify` escape hatch for genuinely exceptional cases. The hook is a reminder, not an absolute gate.

## The agentic coding angle

Pre-commit hooks serve a specific function in agentic coding: they catch the structural mistakes Claude makes when it doesn't know your conventions well yet, or when a constraint wasn't in CLAUDE.md.

When a hook fires, the right response is usually:

1. Fix the structural issue (or confirm it's intentional)
2. Consider whether the convention should be in CLAUDE.md (so Claude catches it before commit)

The hook is a feedback mechanism. The goal is to drive conventions into CLAUDE.md so the hook fires less and less frequently as the documentation improves.
