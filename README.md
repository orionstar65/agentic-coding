# pryonai/agentic-coding

Agentic coding is the practice of directing AI agents to implement software while you focus on architecture, specification, and review. This repository is Pryon's onboarding hub, bootstrap CLI, template library, and community knowledge base for making that practice work in production — not just in demos. It contains opinionated tooling, hard-won gotchas, and the documentation conventions that determine whether AI assistance compresses your cycle time or creates a new category of technical debt.

## Quickstart

**With Go** (recommended — requires Go ≥ 1.21 and git auth for the pryonai org):

```bash
GOPRIVATE=github.com/pryonai go install github.com/pryonai/agentic-coding/cli/cmd/agentic-coding@latest
agentic-coding init
```

**With GitHub CLI** (alternative — requires `gh` authenticated to the pryonai org):

```bash
gh release download --repo pryonai/agentic-coding --pattern "agentic-coding_$(uname -s | tr '[:upper:]' '[:lower:]')_$(uname -m | sed 's/x86_64/amd64/').tar.gz" && tar -xzf agentic-coding_*.tar.gz && mv agentic-coding ~/.local/bin/
agentic-coding init
```

Or use the installer script, which tries both methods automatically:

```bash
curl -fsSL https://raw.githubusercontent.com/pryonai/agentic-coding/main/install.sh | bash
agentic-coding init
```

This detects your stack, scaffolds `CLAUDE.md` and `AI_GUIDELINES.md`, installs pre-commit hooks, and adds the slash commands you'll use every session.

## Getting started

Where you go next depends on where you are now:

- **New to Claude Code** — Read [docs/getting-started.md](docs/getting-started.md#new-to-claude-code) for installation, your first session, and the mental model shift that makes this work.
- **Coming from Cursor** — Read [docs/cursor-migration.md](docs/cursor-migration.md) for what transfers and what you'll need to relearn.
- **Already using Claude Code** — Run `agentic-coding init` in your repo and read [docs/philosophy.md](docs/philosophy.md) to understand the system you're building.
- **Engineering manager** — Read [docs/for-engineering-managers.md](docs/for-engineering-managers.md) for how to create space for adoption without mandating it.

## What's in this repo

```
docs/           Philosophy, guides, and reference documentation
community/      Tips, gotchas, guides, and resources contributed by Pryon engineers
  tips/         Short, specific techniques by stack
  gotchas/      Failure patterns with CLAUDE.md rules to prevent them
  guides/       Longer workflows for specific use cases
  resources/    Curated external links and reading
cli/            Source for the agentic-coding CLI (Go)
templates/      CLAUDE.md, AI_GUIDELINES.md, hooks, and slash command templates
schemas/        JSON schemas for manifest and community content frontmatter
scripts/        CI validation scripts
```

## Community content

The `community/` directory is where Pryon engineers share what works and what doesn't. Content is organized by type and maturity level (draft → reviewed → proven → graduated).

Browse by stack: [TypeScript](community/tips/typescript/) · [Python](community/tips/python/) · [Go](community/tips/go/) · [Terraform](community/tips/terraform/)

Browse by type: [Tips](community/tips/) · [Gotchas](community/gotchas/) · [Guides](community/guides/) · [Resources](community/resources/)

To contribute, see [CONTRIBUTING.md](CONTRIBUTING.md). A tip takes about 5 minutes.

## CLI reference

```
agentic-coding init      Scaffold agentic coding setup in the current repo
agentic-coding upgrade   Update managed files to the latest templates
```

See [docs/cli-reference.md](docs/cli-reference.md) for flags and options.

## Related

- **pryonai/claude-shared** — The vetted plugin marketplace, org-wide CLAUDE.md baseline, and shared MCP configuration for Pryon engineers. Start here for plugin installation.

---

Built by the Pryon engineering community.
