---
tags: []
---

# Pryon Agentic Coding

Make any repository AI-ready with one command. Share what you learn.

## Quick start

```bash
GOPRIVATE=bitbucket.org/pryoninc go install bitbucket.org/pryoninc/agentic-coding/cli/cmd/agentic-coding@latest
cd your-repo
agentic-coding init
```

This creates `CLAUDE.md`, `AI_GUIDELINES.md`, and the slash commands that make agentic coding compound over time.

## What this is

Two things in one repository:

**Bootstrap CLI** — `agentic-coding init` detects your tech stack and scaffolds the files that make every Claude Code session start oriented. CLAUDE.md as project directives. AI_GUIDELINES.md as your growing gotcha list. `/onboard` and `/sync-docs` as the commands that use your documentation.

**Community knowledge base** — Tips, gotchas, guides, and setups from engineers at Pryon who use agentic coding in real work. Low friction to contribute (five minutes for a tip), structured enough to find things.

## Start here

- [Philosophy](philosophy.md) — Why this is a paradigm shift, not a productivity tool
- [Getting Started](getting-started.md) — Choose your path based on where you're coming from
- [CLI Reference](cli-reference.md) — `agentic-coding init` usage and flags
- [FAQ](faq.md) — Honest answers to common objections

## For teams

| Audience | Start here |
|---|---|
| Engineering managers | [For Engineering Managers](for-engineering-managers.md) |
| Facilitators and champions | [First Contact Session Guide](first-contact-session.md) |
| Coming from Cursor | [Cursor Migration](cursor-migration.md) |
| Everyone | [Why Documentation Matters](why-documentation-matters.md) |

## Further reading

- [Demo Day Guide](demo-day-guide.md) — Weekly knowledge-sharing format that works
- [Anti-Patterns](anti-patterns.md) — Common mistakes and how to avoid them
- [Graduation Criteria](graduation-criteria.md) — How community content reaches pryoninc/claude-shared
- [Tags](tags.md) — Browse all content by stack or topic

## Community content

Browse what other engineers have learned:

- [**Tips**](../community/tips/general/index.md) — Quick, actionable advice on using Claude Code effectively
- [**Gotchas**](../community/gotchas/general/index.md) — Real mistakes, documented so they don't recur
- [**Guides**](../community/guides/index.md) — Step-by-step walkthroughs for specific workflows
- [**Setups**](../community/setups/index.md) — How engineers have configured their personal workflows
- [**Resources**](../community/resources/index.md) — Curated links, research, and plugin recommendations

Browse by tag: [Tags](tags.md)

## Contributing

The five-minute path: fork, add a file to `community/tips/{stack}/` with frontmatter, open a PR. CI validates the format. Tips auto-merge on pass.

See [CONTRIBUTING.md](../CONTRIBUTING.md) for the full guide.

## The plugin marketplace

This repo is the low-friction on-ramp. For structured plugins, shared CLAUDE.md conventions, and validated tools, see **pryoninc/claude-shared**.

Ready for plugins? Run:

```bash
claude plugin marketplace add git@bitbucket.org:pryoninc/claude-shared.git
claude plugin install pryon-baseline
```
