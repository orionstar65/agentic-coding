---
title: "Updating a URL or Command? Search the Whole Repo First"
author: Armando Guereca
date: 2026-04-15
last_verified: 2026-04-15
content_type: gotcha
maturity: draft
tags:
  - General
description: "A canonical install command updated in README.md survived unchanged in four other docs files — documentation repos distribute the same content across multiple pages with no DRY mechanism"
---

# Updating a URL or Command? Search the Whole Repo First

## What happened

After migrating this repo from GitHub to Bitbucket, the `README.md` install section was updated to use `go install`. The old curl-pipe command — pointing at a GitHub URL that no longer resolves — survived unchanged in four other files:

- `docs/index.md`
- `docs/getting-started.md` (in two separate sections)
- `docs/cli-reference.md`
- `community/guides/getting-started-with-agentic-coding.md`

The README was correct. The documentation site — the primary interface for most readers — was not.

## The mechanism

Documentation repos distribute the same canonical commands and URLs across multiple pages: the home page quick start, the getting-started guide, the CLI reference, community guides. Each file is authored independently; there is no DRY mechanism for prose content. When the most prominent instance (README) is updated, it is easy to assume the change is complete.

The gap is invisible until someone follows the published instructions and hits a 404 or a "command not found."

## The fix

Before marking any URL, command, or canonical reference as updated, search for all occurrences:

```bash
grep -r "old-string" docs/ community/ *.md
```

Every instance must be updated. One file fixed does not mean the change is complete.

For install commands and URLs especially, check:

- `README.md`
- `docs/index.md` (site home page)
- `docs/getting-started.md`
- `docs/cli-reference.md`
- Any community guides that demonstrate the workflow

## The rule

```
Before marking any URL, command, or install instruction as updated, run:
grep -r "old-string" docs/ community/ *.md
Documentation repos repeat the same canonical content across multiple pages.
One file fixed does not mean the change is complete.
```
