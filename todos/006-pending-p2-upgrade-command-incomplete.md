---
status: pending
priority: p2
issue_id: "006"
tags: [code-review, cli, architecture]
---

# upgrade command only bumps manifest version — no files are actually updated

## Problem Statement

`agentic-coding upgrade` is documented as updating managed files when a new CLI version is available. The implementation only reads `.agentic-coding.json`, compares versions, and writes a new manifest with the updated `cli_version`. No files are re-rendered or updated. The `install-hooks.sh` managed block (between `BEGIN AGENTIC-CODING MANAGED` / `END AGENTIC-CODING MANAGED` markers) is never touched.

## Findings

- `cli/cmd/upgrade.go` lines 69-93: entire non-dry-run path only writes a new manifest
- The `OpManaged` operation type in `renderer/operations.go` was specifically designed for in-place upgrades
- `upgrade.go` never calls the renderer
- The `Long` description promises: *"Only updates managed sections (between AGENTIC-CODING markers). Never touches user files."*

## Proposed Solution

1. Read the list of managed files from the manifest (`files_created`)
2. For each file that contains `# BEGIN AGENTIC-CODING MANAGED`, re-render the managed section using the current template
3. Invoke `renderer.ExecuteAll` with `OpManaged` operations for those files
4. Write updated manifest with new version

## Acceptance Criteria

- [ ] `agentic-coding upgrade` updates the managed block in `install-hooks.sh` when the template changes
- [ ] `agentic-coding upgrade` never modifies `CLAUDE.md` or `docs/AI_GUIDELINES.md` (user files)
- [ ] `agentic-coding upgrade --dry-run` shows what would change without writing
- [ ] Test verifies that managed section replacement works end-to-end
