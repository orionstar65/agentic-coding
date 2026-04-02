---
status: pending
priority: p2
issue_id: "007"
tags: [code-review, cli, bug]
---

# File write errors never propagate — CLI always exits 0

## Problem Statement

`renderer.ExecuteAll` returns `[]OperationResult` where each result has an `Error` field. `init.go` calls `r.PrintSummary(results)` which prints error counts but then returns `nil` regardless. The CLI always exits 0 even if no files were written due to permission errors.

## Impact

CI pipelines (e.g., pre-commit hooks or bootstrap scripts) that run `agentic-coding init` and check the exit code will report success on a failed init.

## Fix

After `r.ExecuteAll`, check for errors:

```go
results := r.ExecuteAll(ops2)
r.PrintSummary(results)

var errCount int
for _, res := range results {
    if res.Error != nil {
        errCount++
    }
}
if errCount > 0 {
    return fmt.Errorf("%d file operation(s) failed", errCount)
}
```

## Acceptance Criteria

- [ ] `agentic-coding init` exits non-zero when any file operation fails
- [ ] Error message is clear and actionable (e.g., includes the failing file path)
- [ ] Dry-run mode is not affected (dry-run never writes, so never fails)
