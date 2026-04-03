---
status: pending
priority: p1
issue_id: "017"
tags: [code-review, documentation, cli]
---

# cli-reference.md upgrade command is incomplete and misleading

## Problem Statement

`docs/cli-reference.md` documents the `init` command well (with flags, example output, next steps) but the `upgrade` command section is missing critical information. An engineer reading the reference before running `upgrade` on their repo cannot understand what it does or what output to expect.

## Specific Gaps

### A: upgrade command flags not documented
The `upgrade` command section (lines ~93–111) only documents `--dry-run` and `--verbose`. It is unclear whether `--stack` and `--force` apply to upgrade. The doc should either:
- Document them if they apply, or
- Explicitly state "the `upgrade` command does not accept `--stack` or `--force`"

### B: No example output for upgrade
The `init` command has 25 lines of example output showing exactly what the user sees. The `upgrade` command has no example. For a command that shows diffs and managed regions, engineers need to understand what output looks like before running it on their repo.

### C: No documentation of global flags / top-level help
There is no `agentic-coding --help` section, no documentation of whether `--version` is a global flag, and no list of available subcommands at the top of the reference. Engineers cannot discover commands without trial and error.

### D: `first-run.sh` created by `init` but never explained
The `init` command creates `first-run.sh` but the reference only explains `install-hooks.sh` in next steps. `first-run.sh` is undescribed — engineers will see it created and not know what it does.

## Acceptance Criteria

- [ ] `upgrade` section clarifies which flags apply (or explicitly states which don't)
- [ ] `upgrade` section has example output showing the managed region diff
- [ ] Top-level section shows `agentic-coding --help` output listing all subcommands
- [ ] `first-run.sh` is described in the `init` next-steps section
