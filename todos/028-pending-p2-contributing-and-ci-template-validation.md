---
status: pending
priority: p2
issue_id: "028"
tags: [code-review, ci, contributing, quality]
---

# CONTRIBUTING.md missing external tool path; CI fails on _template.md files

## A: CONTRIBUTING.md missing the "external tool" contribution path

The master prompt requires 6 contribution paths:
1. "I have a tip to share" ✓
2. "I want to write a guide" ✓
3. **"I found a useful external tool"** — missing
4. "I want to add a stack template" ✓
5. "My tip should become a plugin" (graduation path) — present as the maturity lifecycle section ✓
6. "I found a gotcha" — present ✓

The external tool path (add to `community/resources/`, include your assessment) is not documented. Engineers who find an MCP server, VSCode extension, or useful integration have no clear guidance on how to contribute it.

**Fix:** Add a "Found a useful external tool or integration?" section to `CONTRIBUTING.md`:

```markdown
## Found a useful external tool or integration?

Add it to `community/resources/` with a brief honest assessment:
- What it does and who it's for
- Your experience with it (brief: does it work as advertised?)
- Configuration notes, if any

Use the resources PR template. 1 approval required.
```

---

## B: CI frontmatter validation fails on `_template.md` files

`scripts/validate-frontmatter.py` is invoked by CI with glob `community/**/*.md`. This includes `community/tips/_template.md`, `community/gotchas/_template.md`, and `community/guides/_template.md`. These files have empty `title` (fails `minLength: 5`) and empty `description` (fails `minLength: 10`) fields that are intentional placeholders for contributors to fill in.

Result: CI fails on the templates that are supposed to help engineers contribute correctly.

**Fix Option A (recommended):** Add a skip rule to `validate-frontmatter.py`:
```python
if os.path.basename(filepath) == '_template.md':
    continue
```

**Fix Option B:** Give the template files placeholder strings that meet minimum lengths:
```yaml
title: "Replace with your tip title"
description: "Replace with a one-sentence description of your tip"
```

## Acceptance Criteria

- [ ] CONTRIBUTING.md includes a "found a useful tool" contribution path with explicit steps
- [ ] CI frontmatter validation skips `_template.md` files (or templates have valid placeholder content)
- [ ] CI passes on a PR that only adds a `_template.md` file
