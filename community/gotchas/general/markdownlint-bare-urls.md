---
title: "Markdownlint MD034: Bare URLs Must Be Wrapped in Angle Brackets"
author: Armando Guereca
date: 2026-04-15
last_verified: 2026-04-15
content_type: gotcha
maturity: draft
tags:
  - General
description: "URLs written as plain text in markdown prose trigger MD034 in CI — wrap them in angle brackets or format them as links"
---

# Markdownlint MD034: Bare URLs Must Be Wrapped in Angle Brackets

## What happened

A plain URL in `CLAUDE.md` prose triggered a CI failure:

```
CLAUDE.md:43:205  MD034/no-bare-urls  Bare URL used [Context: "http://127.0.0.1:8042"]
```

The line read: `serves at http://127.0.0.1:8042, opens browser automatically`

## The mechanism

`markdownlint-cli2` runs in CI against all Markdown files in this repo. MD034 fires on any URL that appears as raw text in prose — not wrapped in angle brackets and not formatted as a Markdown link. The rule exists because bare URLs are ambiguous: some renderers auto-link them, others don't, and the result is inconsistent across Bitbucket, MkDocs, and editors.

**Triggers the error:**

```markdown
The server runs at http://127.0.0.1:8042 by default.
```

**Passes:**

```markdown
The server runs at <http://127.0.0.1:8042> by default.
```

```markdown
The server runs at [http://127.0.0.1:8042](http://127.0.0.1:8042) by default.
```

For URLs that don't need to be clickable (local dev addresses, example URLs), angle brackets are the minimal fix. For real external links, use the full `[link text](https://example.com)` form.

## The rule

```
Never write bare URLs in markdown prose. Wrap them in angle brackets (<https://...>)
or format as links (`[link text](https://example.com)`). markdownlint-cli2 enforces MD034 in CI.
```
