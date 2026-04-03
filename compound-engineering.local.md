---
review_agents:
  - security-sentinel
  - architecture-strategist
  - agent-native-reviewer
  - code-simplicity-reviewer
---

## Project-specific instructions for Compound Engineering commands

This is a **Go CLI + MkDocs documentation repo**, not an application. Keep this in mind when reviewing:

- The Go CLI (`cli/`) is the primary code artifact. Reviews should focus on Go idioms, Cobra command patterns, template correctness, and detector/renderer logic.
- The documentation site (`docs/`, `community/`) is Markdown + YAML. Reviews should check factual accuracy, internal link integrity, and frontmatter schema compliance.
- There is no database, no API layer, no Rails app. Skip Rails/DB/migration review agents.
- Security reviews should focus on: template injection patterns in `cli/templates/`, shell script safety in generated hooks, and `embed.FS` usage.
- Performance reviews are not applicable to this repo — skip or note N/A.

## Path overrides — REQUIRED

**This repo uses `docs/` as the MkDocs published source** (deployed to GitHub Pages on every merge to `main`). Do NOT write brainstorms or plans there.

When executing `/ce:brainstorm` or `/ce:plan`:

- Write brainstorms to `dev-docs/brainstorms/YYYY-MM-DD-<topic>-brainstorm.md`
- Write plans to `dev-docs/plans/YYYY-MM-DD-<type>-<name>-plan.md`
- Create `dev-docs/brainstorms/` or `dev-docs/plans/` if they don't exist
- Never use `docs/brainstorms/` or `docs/plans/` — those paths must not exist
