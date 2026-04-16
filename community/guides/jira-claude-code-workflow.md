---
title: "Jira + Claude Code: The End-to-End Workflow"
author: Armando Guereca
date: 2026-04-02
last_verified: 2026-04-02
tags:
  - General
content_type: guide
maturity: reviewed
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
3. Add to `.mcp.json` in your repository (see `mcp-configs/atlassian.json` in pryoninc/claude-shared)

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

## Full `load-jira-context.sh` implementation

Here is the complete script to place at `.claude/scripts/load-jira-context.sh`:

```bash
#!/bin/bash
# load-jira-context.sh — SessionStart hook: loads Jira ticket context into session
# Requires: Atlassian MCP configured in .claude/settings.json
# Usage: Called automatically by Claude Code SessionStart hook

set -euo pipefail

# Extract ticket ID from current branch name (e.g., feature/PROJ-123-description → PROJ-123)
BRANCH=$(git rev-parse --abbrev-ref HEAD 2>/dev/null || echo "")
TICKET_ID=$(echo "$BRANCH" | grep -oE '[A-Z]+-[0-9]+' | head -1)

if [ -z "$TICKET_ID" ]; then
    exit 0  # No ticket ID found — silent exit, don't block session
fi

# Output additionalContext for Claude Code to inject into the session
cat <<EOF
additionalContext: |
  ## Active Jira Ticket: ${TICKET_ID}

  Branch: ${BRANCH}
  
  To load the full ticket context, run in this session:
    "Fetch the Jira ticket ${TICKET_ID} using the Atlassian MCP and summarize the acceptance criteria."
  
  Then implement against those criteria. When done, update the ticket via MCP.
EOF
```

> **What is `additionalContext`?**
> When a Claude Code hook outputs a line beginning with `additionalContext:`, the Claude Code runtime injects that content into the session context at startup. The agent reads it as if it were part of the initial prompt. This is how `first-run.sh` and `load-jira-context.sh` surface project context without using any of the user's token budget.

## Worked example

Here is the complete flow from branch creation to ticket update.

**1. Create a branch that encodes the ticket ID:**

```bash
git checkout -b feature/AC-4521-add-email-validation
```

**2. Start a Claude Code session.**

The SessionStart hook fires `load-jira-context.sh`. Because the branch name contains `AC-4521`, the hook outputs an `additionalContext` block. Claude Code injects it into the session. Claude opens knowing the active ticket ID and the instruction to fetch the full ticket.

**3. Claude fetches the ticket and reads acceptance criteria.**

At the top of the session, Claude runs (or you prompt it to run):

```
Fetch the Jira ticket AC-4521 using the Atlassian MCP and summarize the acceptance criteria.
```

Claude retrieves the ticket description, ACs, and status from Jira via the Atlassian MCP and reads them into working context.

**4. Claude implements against the ACs.**

Each acceptance criterion becomes a verifiable target. Claude references them explicitly while writing code and tests:

```
Implementing AC 3: POST /users returns 422 if name is empty string or null...
```

**5. Session ends — Stop hook fires.**

The Stop hook outputs a reminder:

```
Session complete. Update Jira ticket? Run: mcp__atlassian__update_issue
```

**6. You (or Claude) updates the ticket.**

Before closing, prompt Claude:

```
Update Jira ticket AC-4521 with a summary of what was built this session.
```

Claude calls `mcp__atlassian__update_issue` with a structured comment.

## Updating the Jira ticket at session end

A good ticket update comment covers four things:

**What was built.** Describe the implementation in one or two sentences — specific enough that another engineer can pick it up. Mention files changed, APIs added, or behaviors modified.

**PR link.** Always include the pull request URL. This ties the ticket to the code review and makes it easy to find the changeset later.

**AC status.** List which acceptance criteria were met this session and which (if any) were deferred. If all ACs are met, say so explicitly — this makes closing the ticket unambiguous.

**Open items.** Note anything incomplete, any edge cases that were not addressed, or any follow-up tickets that should be created.

Example comment structure:

```
## Session summary — 2026-04-02

**Built:** Added email and name validation to POST /users. Returns 422 with structured error body
for missing email, invalid email format, empty name, and null name. Validation logic lives in
src/users/validation.ts. Integration tests added in test/users/validation.test.ts.

**PR:** https://bitbucket.org/pryoninc/your-repo/pull/412

**AC status:**
- ✅ POST /users returns 422 if email field is missing
- ✅ POST /users returns 422 if email is not valid format
- ✅ POST /users returns 422 if name is empty string or null
- ✅ Each 422 response includes { "error": "validation_error", "fields": [...] }
- ✅ All cases have integration tests

**Open items:** None. Ready for review and close.
```
