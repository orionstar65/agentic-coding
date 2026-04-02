---
title: "The Session Start Briefing Pattern"
author: Armando Guereca
date: 2026-04-02
last_verified: 2026-04-02
tags:
  - General
content_type: tip
maturity: reviewed
description: "How first-run.sh delivers project context once per developer without burning context on every session"
---

# The Session Start Briefing Pattern

One of the most effective patterns from production agentic coding setups: a script that delivers a project orientation briefing exactly once per developer, on first session start.

## The problem it solves

You want Claude to start every session in context. But loading full project context on every session burns a significant portion of the context window before you've typed anything.

The briefing pattern solves this: deliver orientation on first session, then trust the developer to orient themselves (or use `/onboard`) on subsequent sessions.

## How it works

`first-run.sh` (created by `agentic-coding init`) runs as a SessionStart hook. It:

1. Checks for a marker file: `.claude/.initialized`
2. If the marker doesn't exist: outputs a project briefing as `additionalContext` JSON, then creates the marker
3. If the marker exists: exits immediately (zero-cost)

```bash
#!/bin/bash
MARKER=".claude/.initialized"

if [ -f "$MARKER" ]; then
    exit 0
fi

mkdir -p "$(dirname "$MARKER")"
touch "$MARKER"

cat <<'EOF'
additionalContext:
  You are starting your first session in this repository.
  
  Key files to read for project context:
  - CLAUDE.md (project directives and architecture rules)
  - docs/AI_GUIDELINES.md (known gotchas and constraints)
  
  Run /onboard to get a full orientation to the current project state.
EOF
```

## The marker file

`.claude/.initialized` is created after the briefing runs. It's project-relative (not user-relative), so each developer gets the briefing when they first work in a cloned repo.

Add it to `.gitignore` so it doesn't clutter the repo:
```
.claude/.initialized
```

## Customizing the briefing

The default briefing points to CLAUDE.md and AI_GUIDELINES.md. Customize it for your project's specific onboarding needs:

```bash
cat <<'EOF'
additionalContext:
  Welcome to the authentication service. Key context:
  
  1. This service handles OAuth2 + API key auth for all Pryon products.
  2. Read CLAUDE.md before making any changes — the architecture rules are critical.
  3. The most common mistake: calling external auth providers directly. Always use internal/providers/.
  4. Current focus: migrating from v1 to v2 session tokens (see docs/v2-migration.md).
  
  Run /onboard for a complete project survey.
EOF
```

## The hook configuration

The SessionStart hook that runs first-run.sh lives in `.claude/settings.json`:

```json
{
  "hooks": {
    "SessionStart": [
      {
        "matcher": "",
        "hooks": [
          {
            "type": "command",
            "command": "bash .claude/first-run.sh 2>/dev/null || true"
          }
        ]
      }
    ]
  }
}
```

The `2>/dev/null || true` ensures the session starts even if the script errors.

## When to update the briefing

Update `first-run.sh` when there's something every new developer working in this repo should know immediately — onboarding priorities that change, major architecture shifts, current work context. 

If you want to re-run the briefing for yourself (after a long absence, major refactor), delete `.claude/.initialized` and start a new session.
