---
title: "Jira + Claude Code: The End-to-End Workflow"
author: Armando Guereca
date: 2026-04-02
last_verified: 2026-04-02
tags:
  - General
content_type: guide
maturity: draft
description: "How to wire Jira tickets to Claude Code sessions for a complete pick-up-to-update workflow"
---

# Jira + Claude Code: The End-to-End Workflow

The goal: pick up a Jira ticket, work on it with Claude Code through to completion, and have the ticket update reflect what happened — with minimal manual overhead.

This guide covers the full workflow, how to write agent-ready tickets, and how Beads fits in for complex multi-session features.

## The full workflow

```
Jira ticket → [SessionStart hook] → Claude reads ticket → implements → [Stop hook prompt] → update Jira
```

**1. SessionStart hook pulls ticket context**

When you start a session, the SessionStart hook can inject the current Jira ticket details into Claude's context using the Atlassian MCP.

In `.claude/settings.json`:
```json
{
  "hooks": {
    "SessionStart": [
      {
        "matcher": "",
        "hooks": [
          {
            "type": "command",
            "command": "bash .claude/scripts/load-jira-context.sh 2>/dev/null || true"
          }
        ]
      }
    ]
  }
}
```

`load-jira-context.sh` reads the current git branch name (which should include the ticket ID), fetches the ticket from Jira via the Atlassian MCP, and outputs the ticket details as `additionalContext`.

**2. Claude implements against the ticket**

Claude has the ticket description, acceptance criteria, and current status in context. It can reference specific ACs while implementing.

**3. Stop hook prompts for ticket update**

When the session ends:
```json
{
  "hooks": {
    "Stop": [
      {
        "hooks": [
          {
            "type": "command",
            "command": "echo 'Session complete. Update Jira ticket? Run: mcp__atlassian__update_issue'"
          }
        ]
      }
    ]
  }
}
```

Or more aggressively, use the Atlassian MCP directly to update the ticket status.

## Writing agent-ready Jira tickets

Most Jira tickets are written for human engineers. Agent-ready tickets require three things:

**Explicit acceptance criteria.** Not "the feature should work correctly" — specific, verifiable conditions:
```
Acceptance Criteria:
- POST /users returns 422 if email field is missing
- POST /users returns 422 if email is not valid format (missing @)
- POST /users returns 422 if name is empty string or null
- Each 422 response includes { "error": "validation_error", "fields": [...] }
- All cases have integration tests
```

**Bounded scope.** Tickets that describe a complete feature end-to-end are harder to implement in a single session and harder to verify. Break features into tickets that describe one change to one part of the system.

**Programmatically verifiable success.** "The feature feels right" is not verifiable. "All acceptance criteria pass and CI is green" is verifiable. Design ACs so Claude (and you) can check them explicitly.

## Atlassian MCP setup

Use the official Atlassian Rovo MCP for Jira and Confluence access.

**Important: Use API token authentication, not OAuth.**

OAuth sessions time out after 1-4 hours, which means your SessionStart hook will fail partway through a work session. API token authentication persists indefinitely.

Setup:
1. Generate an Atlassian API token at id.atlassian.com/manage-profile/security/api-tokens
2. Configure the MCP with your API token (not your password)
3. Add to `.mcp.json` in your repository (see `mcp-configs/atlassian.json` in pryon/claude-shared)

**Note on Bitbucket:** The official Atlassian MCP covers Jira and Confluence but not Bitbucket. For Bitbucket integration, use the community `aashari/mcp-server-atlassian-bitbucket` MCP server until Atlassian adds native support.

## Beads as the execution layer

For complex features that span multiple sessions — features with sub-tasks, dependencies between pieces of work, or work that needs to pause and resume — Beads adds structure that plain Jira + Claude doesn't provide.

The pattern:
- Jira ticket = the business requirement
- Beads issues = the execution plan for Claude to work through

Create a Beads issue that mirrors the Jira ticket but broken into implementation tasks:
```bash
bd create --title "Add user input validation" --description "POST /users validation, 422 responses, tests"
bd create --title "Validation: email format check" --parent agentic-coding-xxx
bd create --title "Validation: name null check" --parent agentic-coding-xxx
bd create --title "Validation: integration tests" --parent agentic-coding-xxx --blocked-by agentic-coding-yyy,agentic-coding-zzz
```

Claude works through `bd ready --json` tasks in order. When you resume a session, Claude picks up where it left off.

For straightforward tickets (single session, clear implementation), Beads adds more overhead than value. Use it for multi-session work.

## Sample branch naming convention

A convention that works well with the SessionStart ticket-loading hook:

```
feature/AC-1234-add-user-validation
```

The hook extracts `AC-1234` from the branch name and fetches the ticket:

```bash
BRANCH=$(git rev-parse --abbrev-ref HEAD 2>/dev/null || echo "")
TICKET=$(echo "$BRANCH" | grep -oP '[A-Z]+-[0-9]+' | head -1)

if [ -n "$TICKET" ]; then
    echo "additionalContext: Loading Jira ticket $TICKET..."
    # Use Atlassian MCP to fetch ticket details
fi
```
