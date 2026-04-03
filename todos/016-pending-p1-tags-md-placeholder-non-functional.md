---
status: pending
priority: p1
issue_id: "016"
tags: [code-review, documentation, mkdocs]
---

# docs/tags.md is a placeholder — linked from index but non-functional

## Problem Statement

`docs/tags.md` contains only a heading and a single `[TAGS]` placeholder (4 lines total). `docs/index.md` links to it as a live tag browser ("Browse by tag: Tags"). For an org-visible repo, a broken/empty tags page linked from the entry point is a credibility issue — engineers who click the link find nothing.

## Fix Options

**Option A (recommended):** Use MkDocs Material's built-in tags page. MkDocs Material with the `tags` plugin generates the tags index automatically. The correct content for `tags.md` is:

```markdown
# Tags

<!-- material/tags -->
```

The `<!-- material/tags -->` tag is replaced at build time by a generated index of all tagged pages. This is the standard MkDocs Material approach.

**Option B:** Remove the link from `index.md` and leave a note that the tag browser is auto-generated at the docs site URL.

## Acceptance Criteria

- [ ] `docs/tags.md` renders as a functional tag browser when `mkdocs serve` or `mkdocs gh-deploy` is run
- [ ] The link from `docs/index.md` resolves to a page with actual content
- [ ] Tags from `community/**/*.md` frontmatter appear in the browser
