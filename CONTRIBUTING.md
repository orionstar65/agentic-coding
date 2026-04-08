# Contributing

Contributions to `pryonai/agentic-coding` come in several forms. Most contributions are community content — tips, gotchas, guides, and resources. The fastest path is a tip, which takes about 5 minutes.

## Content contribution paths

### Tip (5 minutes)

A tip is a short, specific technique — one problem, one solution, one CLAUDE.md rule. It lives in `community/tips/<stack>/`.

1. Copy the template:

   ```bash
   cp community/tips/_template.md community/tips/<stack>/your-tip-name.md
   ```

2. Fill in the frontmatter and write the tip. Required fields: `title`, `author`, `date`, `last_verified`, `tags`, `content_type: tip`, `maturity: draft`, `description`.
3. Open a PR using the [tip PR template](.github/PULL_REQUEST_TEMPLATE/tip.md).
4. CI validates the frontmatter automatically. Fix any failures.
5. One approval from a `@pryonai/trusted-committers` member merges it.

### Gotcha (10 minutes)

A gotcha documents a failure pattern with a CLAUDE.md rule that prevents recurrence. It lives in `community/gotchas/<stack>/`. Same process as a tip, with `content_type: gotcha`.

The gotcha format has three required sections: what went wrong, why it happened, and the CLAUDE.md rule that prevents it. See existing gotchas for examples.

### Guide (30 minutes)

A guide covers a longer workflow, integration, or decision process. It lives in `community/guides/`. Use the [guide PR template](.github/PULL_REQUEST_TEMPLATE/guide.md). Guides require two approvals.

### Resource

A resource is a curated external link with annotation — why it matters, what it contributes, what to watch out for. It lives in `community/resources/`. Same process as a tip.

### External tool or integration (5 minutes)

If you've found a useful MCP server, VSCode extension, Claude Code plugin, or external integration that works well for agentic coding:

1. Add it to `community/resources/` (e.g., `community/resources/your-tool-name.md`)
2. Include:
   - What the tool does and who it's for
   - Your honest assessment: does it work as advertised?
   - Any configuration notes, caveats, or gotchas
3. Use `content_type: resource` in frontmatter
4. One approval required

Don't just link it — your annotation is the value. "This MCP server works great for X but has a known issue with Y" is more useful than a bare link.

## Frontmatter requirements

All community content requires valid YAML frontmatter. CI validates this on every PR.

```yaml
---
title: "Title of the content"
author: Your Full Name
date: YYYY-MM-DD
last_verified: YYYY-MM-DD
tags:
  - General        # allowed: General, TypeScript, Python, Go, Terraform, ML
content_type: tip  # allowed: tip, gotcha, guide, setup, resource
maturity: draft    # always start at draft
description: "One-sentence description of what this teaches"
---
```

Tags must be from the allowed vocabulary. Content type must match the content's purpose. All new contributions start at `maturity: draft`.

## Maturity lifecycle

Content moves through maturity levels as it accumulates real-world validation:

- **draft** — Initial contribution. Technically valid, not yet tested by others.
- **reviewed** — One or more engineers confirmed it worked in their repo.
- **proven** — Consistently useful across multiple teams and stacks.
- **graduated** — Promoted to `pryonai/claude-shared` as an org-wide default.
- **archived** — No longer applicable (tool version changed, approach superseded).

To promote content to a higher maturity level, open a PR that updates the `maturity` field and adds a note about what validated it.

## Stack template contributions

Adding support for a new stack (e.g., Ruby, Rust, Java) requires changes to:

1. `cli/detector/signals.go` — Add detection signals
2. `cli/cmd/init.go` — Add stack-specific template operations
3. `templates/<stack>/` — Add template files
4. `community/tips/<stack>/` and `community/gotchas/<stack>/` — Add a `.meta.yml` file

New stack templates require two approvals from `@pryonai/trusted-committers`.

## CLI development

To test the CLI locally:

```bash
cd cli
go build -o agentic-coding .
./agentic-coding init --dry-run
```

Run tests:

```bash
cd cli
go test ./...
```

The CLI uses [Cobra](https://github.com/spf13/cobra) for command parsing and `embed.FS` for template embedding. See `cli/detector/` for stack detection and `cli/renderer/` for file operations.

## What makes a good contribution

**Tips and gotchas** should be specific enough that an engineer reading it knows exactly what to add to their CLAUDE.md. Vague advice ("be careful with imports") is not a useful gotcha. A CLAUDE.md rule that prevents the failure is.

**Guides** should reflect something you actually did, not something you think would work. The most valuable guides document the parts that weren't obvious.

**Resources** should explain why you're recommending the link, not just what it is. The annotation is the contribution.

## Code of Conduct

This project follows the [Contributor Covenant](CODE_OF_CONDUCT.md). By contributing, you agree to its terms.
