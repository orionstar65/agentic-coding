---
title: "Recommended Plugins for Pryon Engineers"
author: Armando Guereca
date: 2026-04-02
last_verified: 2026-04-02
tags:
  - General
content_type: resource
maturity: reviewed
description: "Annotated plugin list with when-to-use guidance, token cost notes, and installation pointers"
---

# Recommended Plugins for Pryon Engineers

Plugin recommendations organized by tier. For installation instructions and the full vetted marketplace, see **pryoninc/claude-shared**.

## Tier 1: Recommended for most sessions

**pryon-baseline**
What: Pryon org defaults — standard hooks, commit conventions, security checks, CLAUDE.md conventions.
When to use: Always. This is the baseline.
Token cost: Minimal (~1K).
Install: `claude plugins install pryon-baseline` (after adding claude-shared marketplace)

**Superpowers** (~29K stars)
What: Structured development methodology — brainstorm → plan → execute → review → TDD enforcement.
When to use: Any implementation session where you want structured approach. Best for features that benefit from planning first.
Token cost: ~2K for core bootstrap.
Install: Via claude-shared marketplace.
Note: The TDD enforcement is particularly valuable — it catches the tendency to write code before thinking through tests.

**Context7** (~47K stars)
What: Injects version-specific library documentation to prevent hallucinated APIs.
When to use: Any session involving a library you haven't used recently, or where Claude is making API suggestions you can't immediately verify.
Token cost: Variable (5K-15K per library lookup). Don't enable for sessions where you're not using external libraries.
Note: Community-contributed documentation; brief the security team before org-wide deployment. We use an org-wide API key to avoid rate limits.
Install: Via claude-shared marketplace.

## Tier 2: For specific use cases

**Compound Engineering** (~10K stars)
What: 29 specialized agents, 22 commands, 20 skills. Brainstorm → Plan → Work → Review → Compound workflow.
When to use: Complex features where you want parallel multi-agent review. The "Compound" step (codifying learnings) is the genuinely novel contribution.
Token cost: ~36K just to load — roughly 18% of a 200K context window. Don't use for simple tasks.
Note: Heavily Rails-focused agents. Pryon teams should disable the Rails-specific reviewers. The philosophy document is worth reading regardless of plugin adoption.
Install: Via claude-shared marketplace.
Caution: See the context budget gotcha in community/gotchas/general/agent-context-window-management.md.

**Beads** (~20K stars)
What: AI-native distributed issue tracker with dependency graphs and session-persistent memory.
When to use: Complex multi-session features where you need to track sub-tasks and dependencies across sessions. Overkill for single-session work.
Token cost: ~1.5K (efficient).
Note: Alpha-quality Jira integration — use Atlassian MCP for Jira sync, use Beads for agent execution layer. Default to stealth mode (`bd init --stealth`).
Install: Via claude-shared marketplace.

**Atlassian MCP** (official)
What: Connects Claude Code to Jira and Confluence.
When to use: Sessions where you want ticket context loaded automatically, or where you'll be updating Jira based on session outcomes.
Setup: API token auth required (OAuth times out). See community/guides/jira-claude-code-workflow.md.
Note: Covers Jira + Confluence, not Bitbucket. For Bitbucket: `aashari/mcp-server-atlassian-bitbucket`.

## Tier 3: Specialized tools

**code-review** (Anthropic official)
What: 5 parallel Sonnet agents for comprehensive PR review.
When to use: Before merging complex PRs. Best for changes with multiple concerns (security, performance, correctness).
Note: Higher cost due to parallel agents. Worth it for significant PRs.

**skill-creator** (Anthropic official)
What: Guidance for creating new Claude Code skills and slash commands.
When to use: If you're authoring new skills for the org. Irrelevant otherwise.

**Claude-Mem** (~36K stars)
What: Passive session memory that accumulates context across sessions.
When to use: If you find yourself re-explaining the same project context frequently and CLAUDE.md alone isn't solving it.
Note: Complementary to Beads, not a replacement — different memory model.

## Unverified / not recommended

**Stringer** — Referenced in some external sources but could not be verified. Do not install until vetted.

## Context budget management

Don't install all plugins simultaneously. See community/gotchas/general/agent-context-window-management.md for specific session configurations.

Rough rule: 2-3 plugins per session, chosen for the session type.
