---
title: "Compound Engineering writes brainstorms and plans into docs/ — which publishes them"
author: Armando Guereca
date: 2026-04-03
last_verified: 2026-04-03
tags:
  - General
content_type: gotcha
maturity: proven
description: "CE's /ce:brainstorm and /ce:plan hardcode output to docs/brainstorms/ and docs/plans/. In repos where docs/ is a published static site, those files ship to users unless you override the behavior."
---

# Compound Engineering writes brainstorms and plans into docs/ — which publishes them

**Context:** Running `/ce:brainstorm` or `/ce:plan` in a repo where `docs/` is the source directory for MkDocs, Docusaurus, VitePress, Sphinx, or any other static site generator.

**What went wrong:** After running `/ce:brainstorm`, a new file appeared at `docs/brainstorms/2026-04-03-my-topic-brainstorm.md`. On the next `git push`, CI ran `mkdocs build` and deployed it to GitHub Pages. An internal planning artifact — including draft thinking, rejected ideas, and open questions — was now publicly visible on the documentation site.

The same happens with `/ce:plan`: `docs/plans/` gets created and published.

## Why it happens

The Compound Engineering plugin hardcodes its output paths:

| Command | Hardcoded output |
|---|---|
| `/ce:brainstorm` | `docs/brainstorms/YYYY-MM-DD-<topic>-brainstorm.md` |
| `/ce:plan` | `docs/plans/YYYY-MM-DD-<type>-<name>-plan.md` |

These paths are literal strings in the CE skill markdown files. There is no environment variable, `plugin.json` setting, or config file that changes them. The CE plugin's own repository (EveryInc/compound-engineering-plugin) keeps `plans/` at the repo root entirely separate from `docs/` — the authors themselves don't mix the two.

## The rule

**Context:** Any repo where `docs/` is a static site source directory.

**What went wrong:** CE hardcodes artifact output to `docs/brainstorms/` and `docs/plans/`, which MkDocs/Docusaurus picks up and publishes.

**Root cause:** No configuration mechanism exists in CE to change the output path. The fix lives entirely in your repo's Claude Code context.

**Rule:** Add a three-layer override to any repo where `docs/` is published.

### Layer 1 — CLAUDE.md (highest-priority override)

Add this section to your project's `CLAUDE.md`:

```markdown
## AI planning artifacts — docs/ vs dev-docs/

`docs/` is exclusively for published documentation. Never write CE brainstorms or plans there.

When using `/ce:brainstorm` or `/ce:plan`:
- Write brainstorms to `dev-docs/brainstorms/YYYY-MM-DD-<topic>-brainstorm.md`
- Write plans to `dev-docs/plans/YYYY-MM-DD-<type>-<name>-plan.md`
- Create `dev-docs/brainstorms/` or `dev-docs/plans/` if they don't exist
- **Never write to `docs/brainstorms/` or `docs/plans/`**
```

Claude Code loads CLAUDE.md as the highest-priority instruction source. This overrides the CE skill's hardcoded path because CLAUDE.md instructions take precedence over plugin skill defaults.

### Layer 2 — compound-engineering.local.md (CE-native override)

Create `compound-engineering.local.md` at the repo root. The CE plugin reads this file before every `/ce:brainstorm`, `/ce:plan`, and `/ce:review` and passes its body as additional context to the executing agent. This is the CE-native per-project configuration mechanism — most engineers don't know it exists.

```markdown
---
review_agents:
  - security-sentinel
  - architecture-strategist
  - agent-native-reviewer
---

## Path overrides — REQUIRED

The `docs/` folder is published. Do NOT write brainstorms or plans there.

When executing `/ce:brainstorm` or `/ce:plan`:
- Write brainstorms to `dev-docs/brainstorms/YYYY-MM-DD-<topic>-brainstorm.md`
- Write plans to `dev-docs/plans/YYYY-MM-DD-<type>-<name>-plan.md`
- Never use `docs/brainstorms/` or `docs/plans/`
```

The `review_agents` frontmatter also lets you tune which agents run for `/ce:review` — useful for repos that aren't Rails apps (skip `kieran-rails-reviewer`) or that need specific security posture (add `security-sentinel`).

### Layer 3 — exclude_docs safety net (MkDocs)

Add to `mkdocs.yml` as defense-in-depth:

```yaml
exclude_docs: |
  dev-docs/
  docs/brainstorms/
  docs/plans/
```

Even if the paths are accidentally recreated (engineer on a different machine without CLAUDE.md context, or a direct prompt that bypasses the instruction), MkDocs will not publish those files. For Docusaurus, use `excludePatterns` in `docusaurus.config.js`; for VitePress, add to `.vitepress/config.ts`'s `srcExclude`.

### Move existing files if needed

If you already have files in `docs/brainstorms/` or `docs/plans/`, move them with `git mv` to preserve history:

```bash
mkdir -p dev-docs/brainstorms dev-docs/plans
git mv docs/brainstorms/* dev-docs/brainstorms/ 2>/dev/null || true
git mv docs/plans/* dev-docs/plans/ 2>/dev/null || true
rmdir docs/brainstorms docs/plans 2>/dev/null || true
```

## The key discovery

`compound-engineering.local.md` is the most important thing to know about. It's the CE-native mechanism for per-project configuration — not just for path overrides but also for:

- Selecting which review agents run for `/ce:review`
- Providing repo context to reviewers (e.g., "this is not a Rails app")
- Any other per-project customization the CE plugin supports

The separation between `docs/` (published) and `dev-docs/` (development artifacts) is a deliberate design choice, not a workaround. `docs/` is for what gets shipped to readers; `dev-docs/` is for what helps you build it.
