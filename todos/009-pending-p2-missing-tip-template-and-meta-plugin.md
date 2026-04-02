---
status: pending
priority: p2
issue_id: "009"
tags: [code-review, community, mkdocs, contributor-experience]
---

# Missing community/tips/_template.md and mkdocs.yml missing meta plugin

## Problem Statement

Two related community contribution infrastructure gaps:

**1. CONTRIBUTING.md references a non-existent file**
`CONTRIBUTING.md` instructs new contributors:
```bash
cp community/tips/_template.md community/tips/<stack>/your-tip-name.md
```
This file does not exist. A contributor following the documented workflow hits `cp: community/tips/_template.md: No such file or directory` on day one.

**2. mkdocs.yml is missing the `meta` plugin**
All community subdirectories have `.meta.yml` files that set default tags (e.g., `community/tips/typescript/.meta.yml` sets `tags: [TypeScript]`). These files are inert without the Material `meta` plugin configured in `mkdocs.yml`. Currently the `plugins:` section does not include `meta`.

## Fix

**For _template.md**: Create `community/tips/_template.md` with the standard frontmatter block and section headers:
```markdown
---
title: ""
author: Your Name
date: YYYY-MM-DD
last_verified: YYYY-MM-DD
tags:
  - General
content_type: tip
maturity: draft
description: ""
---

# Title

## The problem

## The fix / rule

## CLAUDE.md rule

```markdown
...
```
```

**For meta plugin**: Add `- meta` to the `plugins:` list in `mkdocs.yml`. This is a built-in Material plugin and requires no additional installation.

## Acceptance Criteria

- [ ] `community/tips/_template.md` exists with valid frontmatter and section structure
- [ ] `mkdocs.yml` includes `- meta` in its `plugins:` list
- [ ] `.meta.yml` auto-tag inheritance works when building MkDocs locally
- [ ] CONTRIBUTING.md `cp` command succeeds
