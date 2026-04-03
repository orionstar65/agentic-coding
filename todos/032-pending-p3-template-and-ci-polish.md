---
status: pending
priority: p3
issue_id: "032"
tags: [code-review, templates, ci, polish]
---

# Template and CI polish — 6 small items

## A: `base/AI_GUIDELINES.md.tmpl` — example gotcha is Go-specific in a base template

The example gotcha (`http.DefaultClient`, `internal/httpclient/client.go`) is Go-idiomatic. Engineers scaffolding TypeScript or Python projects will see an irrelevant Go example as their first gotcha. Change to a language-agnostic example — e.g., an agent behavior gotcha:

```markdown
### Agent doesn't see recently added files
**Context:** Asked Claude to update tests but it kept referencing old file structure.
**What went wrong:** Claude Code's context doesn't auto-refresh after file changes in the same session.
**Root cause:** Session context is built at start; new files require explicit mention.
**Rule:** After adding files, tell Claude: "I've added [path], please include it in your context."
```

---

## B: `base/install-hooks.sh.tmpl` — pre-commit CLAUDE.md check exits 0 (non-blocking)

The pre-commit hook checks that CLAUDE.md was modified alongside source code, but exits 0 even if it wasn't — it only prints a reminder. The CLAUDE.md template implies enforcement ("The pre-commit hook checks..."). Either:
- Change the hook to exit 1 (enforce), or
- Update CLAUDE.md template to say "reminds" not "checks"

---

## C: `typescript/install-hooks.js.tmpl` — hardcoded pre-commit-check.sh path at repo root

The script references `$(git rev-parse --show-toplevel)/pre-commit-check.sh`. If the CLI places `pre-commit-check.sh` in `.claude/hooks/` or another location, the hook silently does nothing (bash returns non-zero but that's not checked). Verify the CLI-installed path matches, or make the path configurable.

---

## D: `go/pre-commit-check.sh.tmpl` — regex false-positive risk

The pattern `, _ (=|:=)` may match variable-name `_` in comments or string literals. Add a comment: `# Note: may false-positive on code containing '_ =' in string literals or comments`.

---

## E: `base/gitignore-append.tmpl` — no guidance on `.claude/settings.json`

Some teams will want to commit `settings.json` (to share `allowedTools` config); others will want to gitignore it (to keep personal settings local). Add a comment: `# Uncomment the next line if you want to keep .claude/settings.json personal (not shared with team): # .claude/settings.json`

---

## F: `scripts/check-links.sh` — `--local-only` flag is a no-op

The script accepts `--local-only` as an argument but it has no effect — the script only checks local links regardless. Either remove the flag handling and update `ci.yml` to not pass it, or implement remote link checking as an opt-in. Currently misleading.

## Acceptance Criteria

Each item is independent. Apply all 6 items.
