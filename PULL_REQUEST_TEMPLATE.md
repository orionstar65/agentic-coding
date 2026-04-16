# Pull Request

**What type of contribution is this?** (check one)

- [ ] Tip or gotcha (`community/tips/` or `community/gotchas/`)
- [ ] Guide (`community/guides/`)
- [ ] Resource (`community/resources/`)
- [ ] CLI / template / infrastructure change

---

## Frontmatter checklist (community content only)

- [ ] `title` — descriptive, specific
- [ ] `author` — your Bitbucket username
- [ ] `date` — today's date (YYYY-MM-DD)
- [ ] `last_verified` — same as date for new content
- [ ] `tags` — at least one from: General, TypeScript, Python, Go, Terraform, ML
- [ ] `content_type` — one of: tip, gotcha, guide, setup, resource
- [ ] `maturity` — `draft` (all new content starts here)
- [ ] `description` — one sentence for the catalog

## Content quality checklist

**For tips and gotchas:**

- [ ] Specific enough to act on immediately (not abstract advice)
- [ ] Includes a concrete example
- [ ] Tested on a real project (not hypothetical)
- [ ] For gotchas: follows 4-part format (Context / What went wrong / Root cause / Rule)

**For guides:**

- [ ] Complete end-to-end (reader can follow without gaps)
- [ ] Prerequisites listed explicitly at the top
- [ ] Tested by the author on a real project
- [ ] Includes expected output so readers know when they've succeeded
- [ ] Links to related docs where relevant

**For all content:**

- [ ] No internal Pryon details, PII, or credentials

## Review requirements

- Tips / gotchas: CI validates, 1 approval required
- Guides: 1 trusted committer approval
- CLI / templates / schemas: 2 trusted committer approvals

## Notes

_Anything reviewers should know about context, limitations, or what feedback you'd find most useful:_
