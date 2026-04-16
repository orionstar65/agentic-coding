---
title: "Markdownlint MD032: Lists Must Be Surrounded by Blank Lines"
author: Armando Guereca
date: 2026-04-15
last_verified: 2026-04-15
content_type: gotcha
maturity: draft
tags:
  - General
description: "The most common markdownlint CI failure in this repo — a bold label or paragraph immediately followed by a list with no blank line in between"
---

# Markdownlint MD032: Lists Must Be Surrounded by Blank Lines

## What happened

A new documentation file (`docs/security-posture.md`) was written with bold section labels immediately followed by list items — a pattern that looks fine in any editor but triggers MD032 in CI:

```
docs/security-posture.md:68  MD032/blanks-around-lists  Lists should be surrounded by blank lines
docs/security-posture.md:97  MD032/blanks-around-lists  Lists should be surrounded by blank lines
[12 more identical errors across the same file]
```

Fourteen errors from one file. All from the same pattern: bold label on one line, list item starting the next line.

## The mechanism

`markdownlint-cli2` runs in CI against `*.md docs/**/*.md community/**/*.md`. MD032 requires a blank line before any list (ordered or unordered) and after any list before continuing non-list content. The rule exists because some parsers misinterpret lists that start immediately after an inline element.

**Triggers the error:**

```markdown
**What this controls:**
- Setting one
- Setting two

Next paragraph here.
```

**Passes:**

```markdown
**What this controls:**

- Setting one
- Setting two

Next paragraph here.
```

The blank line must appear both before the first list item and after the last one (before any following paragraph). The after-blank is easy to get right since paragraphs naturally start with one. The before-blank — especially after a bold label — is where this consistently gets missed.

## The rule

```
Always add a blank line before and after every list (ordered or unordered), including
when the list immediately follows a bold label or colon-terminated phrase.
markdownlint-cli2 runs in CI and fails on MD032 with no grace period.
```
