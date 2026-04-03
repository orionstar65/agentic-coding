---
status: pending
priority: p1
issue_id: "013"
tags: [code-review, cli, correctness]
---

# upgrade command has three correctness bugs

## A: `filepath.Base(cwd)` double-applied to `NewRenderContext`

`cli/cmd/upgrade.go:101` calls `renderer.NewRenderContext(filepath.Base(cwd), ...)`.
`NewRenderContext` internally calls `filepath.Base(rootPath)` to extract project name — so `filepath.Base` is applied twice. For paths ending in `/`, the result becomes `.`.

**Fix:** Pass `cwd` directly (not pre-basened): `renderer.NewRenderContext(cwd, ...)`.

---

## B: Dual `version`/`cli_version` manifest fields cause mismatch for old manifests

`cli/cmd/upgrade.go:63–66` — the up-to-date check compares `m.CLIVersion == version` but `writeManifest` also writes a `version` key. Manifests written by older CLI versions that only had `version` will have `CLIVersion == ""`, causing the check to never match and forcing a re-upgrade every time.

**Fix:** Check `m.CLIVersion == version || m.Version == version` as a fallback for backwards compatibility, or normalise on one field.

---

## C: Manifest written before managed-file updates complete

`cli/cmd/upgrade.go:84–90` — the manifest is written first, then managed files are updated via `r.ExecuteAll`. If a file operation fails, the manifest permanently records the new CLI version while the files are stale. On the next run, `m.CLIVersion == version` is true and the command reports "Already up to date."

**Fix:** Move `os.WriteFile(manifestPath, ...)` to after `r.ExecuteAll` succeeds. Or write manifest atomically only if all operations succeed.

## Acceptance Criteria

- [ ] `NewRenderContext` in upgrade.go receives the full `cwd` path
- [ ] Version comparison falls back to `m.Version` for pre-dual-field manifests
- [ ] Manifest is only written after all managed file operations succeed
