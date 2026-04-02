---
status: pending
priority: p1
issue_id: "005"
tags: [code-review, cli, bug]
---

# CLAUDE.md idempotency check falls through — init re-runs instead of stopping

## Problem Statement

In `cli/cmd/init.go`, the check for an existing `CLAUDE.md` file prints a warning but does not return. The init command continues executing all operations. This means running `agentic-coding init` in a repo that already has `CLAUDE.md` (but no `.agentic-coding.json`) produces a confusing result: a warning message followed by the init running normally.

## Findings

```go
// Lines 50-59 of cli/cmd/init.go:
if _, err := os.Stat(manifestPath); err == nil {
    fmt.Println("Found existing .agentic-coding.json — run 'agentic-coding upgrade'...")
    return nil   // ← correct: returns
}
claudeMDPath := filepath.Join(cwd, "CLAUDE.md")
if _, err := os.Stat(claudeMDPath); err == nil && !flagForce {
    fmt.Println("CLAUDE.md already exists. Use --force to overwrite...")
    // ← BUG: no return — falls through and runs init anyway
}
```

The manifest check is correct. The CLAUDE.md check is not.

## Fix

Add `return nil` after the CLAUDE.md warning, or rethink the flow:

```go
if _, err := os.Stat(claudeMDPath); err == nil && !flagForce {
    fmt.Println("CLAUDE.md already exists. Use --force to overwrite, or run 'agentic-coding upgrade'.")
    return nil
}
```

## Acceptance Criteria

- [ ] Running `agentic-coding init` in a repo with existing `CLAUDE.md` (no manifest) prints the warning and exits
- [ ] Running `agentic-coding init --force` in the same repo overwrites `CLAUDE.md`
- [ ] Test added to `cmd` package (or integration test) verifying idempotency
