---
title: "Official Claude Code Documentation"
author: Armando Guereca
date: 2026-04-02
last_verified: 2026-04-02
tags:
  - General
content_type: resource
maturity: reviewed
description: "Curated links to the most useful Anthropic and Claude Code documentation"
---

# Official Claude Code Documentation

These links are to the official Anthropic documentation. Capabilities evolve frequently — check these when something seems different from what you remember.

## Core documentation

**Claude Code overview** — What Claude Code is, how it works, the core interaction model. Start here if you're new.
[docs.anthropic.com/en/docs/claude-code/overview](https://docs.anthropic.com/en/docs/claude-code/overview)

**Getting started** — Installation, authentication, first session.
[docs.anthropic.com/en/docs/claude-code/getting-started](https://docs.anthropic.com/en/docs/claude-code/getting-started)

**CLAUDE.md reference** — The full specification for the context file Claude reads at session start.
[docs.anthropic.com/en/docs/claude-code/claude-md](https://docs.anthropic.com/en/docs/claude-code/claude-md)

**Slash commands** — How commands work, how to create them, the `.claude/commands/` convention.
[docs.anthropic.com/en/docs/claude-code/slash-commands](https://docs.anthropic.com/en/docs/claude-code/slash-commands)

## Plugin system

**Plugin system overview** — How the Claude Code plugin system works: skills, agents, hooks, MCP servers.
[docs.anthropic.com/en/docs/claude-code/plugins](https://docs.anthropic.com/en/docs/claude-code/plugins)

**Hooks reference** — SessionStart, Stop, PreToolUse, PostToolUse — what each does and when to use it.
[docs.anthropic.com/en/docs/claude-code/hooks](https://docs.anthropic.com/en/docs/claude-code/hooks)

**MCP server integration** — How to add Model Context Protocol servers and what they enable.
[docs.anthropic.com/en/docs/claude-code/mcp](https://docs.anthropic.com/en/docs/claude-code/mcp)

**Official marketplace** — The official Anthropic plugin marketplace.
[docs.anthropic.com/en/docs/claude-code/marketplace](https://docs.anthropic.com/en/docs/claude-code/marketplace)

## Settings and configuration

**Settings reference** — `.claude/settings.json` schema, all available settings, managed settings for enterprise.
[docs.anthropic.com/en/docs/claude-code/settings](https://docs.anthropic.com/en/docs/claude-code/settings)

**Enterprise configuration** — Managed settings, admin console, `strictKnownMarketplaces`, `enabledPlugins`.
[docs.anthropic.com/en/docs/claude-code/enterprise](https://docs.anthropic.com/en/docs/claude-code/enterprise)

## API reference (for integrations)

**Claude API** — Full API reference for direct integration (not needed for Claude Code use, but useful for hook scripts and automation).
[docs.anthropic.com/en/api](https://docs.anthropic.com/en/api)

## Most useful for specific needs

**New to Claude Code:** Start with Overview + Getting Started.

**Setting up hooks:** Hooks reference + Settings reference.

**Building plugins or skills:** Plugin system overview + Slash commands.

**Enterprise admin:** Enterprise configuration + Settings reference.

**Understanding context:** CLAUDE.md reference.

Note: These URLs follow the current documentation structure. Anthropic reorganizes docs periodically — if a link is broken, search the docs site for the topic.
