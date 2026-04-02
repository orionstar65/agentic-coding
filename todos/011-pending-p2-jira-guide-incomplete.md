---
status: pending
priority: p2
issue_id: "011"
tags: [code-review, community, documentation]
---

# jira-claude-code-workflow.md is too thin for production use

## Problem Statement

`community/guides/jira-claude-code-workflow.md` (maturity: draft) references a `load-jira-context.sh` script that doesn't exist and has no worked example. Engineers following this guide cannot implement the workflow.

## Specific Gaps

1. **`load-jira-context.sh` is referenced twice but never provided.** This is the core SessionStart hook that loads Jira ticket context into the session. Without it, the entire automation doesn't work. The guide should either include the complete script or link to it in `pryon/claude-shared`.

2. **No end-to-end worked example.** Other guides use a concrete scenario throughout. This guide switches between generic patterns without a narrative thread.

3. **No guidance on Jira ticket update content.** The Stop hook asks "Update Jira ticket?" but the guide never says what to put in the update (which fields, what level of detail, what format).

4. **`additionalContext` output format unexplained.** Engineers unfamiliar with Claude Code's hook protocol won't know how this gets injected into the session.

5. **No error state coverage.** The `2>/dev/null || true` silences errors from the SessionStart hook. Engineers won't know when the integration is failing.

6. **Atlassian MCP setup is vague.** "Configure the MCP with your API token" doesn't explain where or in what format. Needs a pointer to a concrete config or to `pryon/claude-shared`'s mcp-configs.

## Acceptance Criteria

- [ ] A complete, working `load-jira-context.sh` is included in the guide or linked to with an actual file path
- [ ] End-to-end worked example: picks up a ticket, implements a feature, updates the ticket
- [ ] `additionalContext` output format explained with a concrete example
- [ ] Jira update guidance: what to write in the ticket at session end
- [ ] MCP setup either has specific steps or a clear pointer to `pryon/claude-shared`
- [ ] Maturity bumped from `draft` to `reviewed` after gaps are filled
