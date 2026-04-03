---
status: pending
priority: p2
issue_id: "018"
tags: [code-review, cli, spec-compliance]
---

# upgrade command has three spec compliance gaps

## A: Verbose flag wired but never used (diff is never shown)

The master prompt requires: "compare manifest version, **show diff** of what would change." `upgradeVerbose` is declared as a flag (`cli/cmd/upgrade.go:27`) and assigned to `flagVerbose`, but is never read in the function body. The `upgrade` command shows no diff regardless of `--verbose`. Engineers cannot preview what will change before running upgrade.

**Fix:** Implement diff output — for each managed file, print the before/after of the managed region when `--verbose` or `--dry-run` is active.

---

## B: Only 2 managed files upgraded; slash commands and stack partials excluded

The current `managedTemplates` map in `upgrade.go:96` only includes `install-hooks.sh` and `first-run.sh`. The spec says "only update managed files (between markers)" — the slash command files (`.claude/commands/onboard.md`, `.claude/commands/sync-docs.md`) and stack-specific additions are not in scope for managed re-render, which is correct behavior IF they never change. However if CLI version adds new functionality to onboard.md or sync-docs.md, upgrade silently does nothing about them.

**Fix:** Document in upgrade.go and in cli-reference.md which files are "managed" and why slash command files are excluded. If they should be upgradeable, add OpManaged markers to their templates.

---

## C: All `os.ReadFile` errors swallowed — partial failure is invisible

`cli/cmd/upgrade.go:109`:
```go
content, err := os.ReadFile(filePath)
if err != nil {
    continue // file doesn't exist, skip
}
```
A permissions error, disk error, or any other I/O failure silently continues. Only "file doesn't exist" is a valid skip. Other errors should surface.

**Fix:**
```go
content, err := os.ReadFile(filePath)
if err != nil {
    if os.IsNotExist(err) {
        continue
    }
    return fmt.Errorf("read managed file %s: %w", filePath, err)
}
```

## Acceptance Criteria

- [ ] `--verbose` flag on `upgrade` prints before/after diff of managed regions
- [ ] `--dry-run` flag on `upgrade` shows what would change without writing
- [ ] Non-exist errors skip silently; all other read errors are returned
- [ ] `upgrade` command's managed file scope is documented in code and CLI reference
