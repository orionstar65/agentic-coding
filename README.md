# pryoninc/agentic-coding

Agentic coding is the practice of directing AI agents to implement software while you focus on architecture, specification, and review. This repository is Pryon's onboarding hub, bootstrap CLI, template library, and community knowledge base for making that practice work in production — not just in demos. It contains opinionated tooling, hard-won gotchas, and the documentation conventions that determine whether AI assistance compresses your cycle time or creates a new category of technical debt.

## Install

Requires Go ≥ 1.21 and git access to the pryoninc Bitbucket workspace.

```bash
GOPRIVATE=bitbucket.org/pryoninc go install bitbucket.org/pryoninc/agentic-coding/cli/cmd/agentic-coding@latest
```

If you get `command not found` after installing, add Go's bin directory to your PATH (one-time setup):

```bash
echo 'export PATH=$PATH:$(go env GOPATH)/bin' >> ~/.zshrc && source ~/.zshrc
```

If you need SSH access to the Bitbucket workspace set up, contact `#agentic-coding` on Slack.

Then run it in any repo:

```bash
cd your-repo
agentic-coding init
```

`agentic-coding init` detects your stack, scaffolds `CLAUDE.md` and `AI_GUIDELINES.md`, installs pre-commit hooks, and adds the slash commands you'll use every session.

## Getting started

Where you go next depends on where you are now:

- **New to Claude Code** — Read [docs/getting-started.md](docs/getting-started.md#im-new-to-claude-code) for installation, your first session, and the mental model shift that makes this work.
- **Coming from Cursor** — Read [docs/cursor-migration.md](docs/cursor-migration.md) for what transfers and what you'll need to relearn.
- **Already using Claude Code** — Run `agentic-coding init` in your repo and read [docs/philosophy.md](docs/philosophy.md) to understand the system you're building.
- **Engineering manager** — Read [docs/for-engineering-managers.md](docs/for-engineering-managers.md) for how to create space for adoption without mandating it.

## Browse the documentation locally

This repo is a full documentation site — not just a collection of Markdown files. It has search, tag-based browsing, dark mode, structured navigation, and syntax-highlighted code blocks. The rendered site is meaningfully better than reading raw files in Bitbucket, especially for the community content which spans dozens of files organized by type and stack.

If you've cloned the repo, run:

```bash
./serve-docs.sh
```

Dependencies install automatically on first run. Your browser opens at `http://127.0.0.1:8042`. Press `Ctrl+C` to stop.

Cloning is recommended — the community content, gotchas, and guides are the most useful part of this repo, and they're much easier to navigate in the rendered site.

![Pryon Agentic Coding docs site](docs/assets/site-preview.png)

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

Browse by stack: [TypeScript](community/tips/typescript/index.md) · [Python](community/tips/python/index.md) · [Go](community/tips/go/index.md) · [Terraform](community/tips/terraform/index.md)

Browse by type: [Tips](community/tips/general/index.md) · [Gotchas](community/gotchas/general/index.md) · [Guides](community/guides/index.md) · [Resources](community/resources/index.md)

To contribute, see [CONTRIBUTING.md](CONTRIBUTING.md). A tip takes about 5 minutes.

## CLI reference

```
agentic-coding init      Scaffold agentic coding setup in the current repo
agentic-coding upgrade   Update managed files to the latest templates
```

See [docs/cli-reference.md](docs/cli-reference.md) for flags and options.

## Related

- **pryoninc/claude-shared** — The vetted plugin marketplace, org-wide CLAUDE.md baseline, and shared MCP configuration for Pryon engineers. Start here for plugin installation.

---

Built by the Pryon engineering community.
