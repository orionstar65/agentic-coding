---
status: pending
priority: p1
issue_id: "002"
tags: [code-review, cli, bug]
---

# Stack detector MaxDepth broken — filepath.SplitList misuse

## Problem Statement

`cli/detector/detector.go` uses `filepath.SplitList` to calculate directory depth, but that function splits on the OS path list separator (`:` on Unix), not on path separators (`/`). The result is that depth is always 1 regardless of nesting, making `MaxDepth` completely inoperative.

## Findings

- `detector.go` lines 215-222: `depth := len(filepath.SplitList(filepath.ToSlash(rel)))`
- `filepath.SplitList` is designed for `$PATH`-style strings like `/usr/bin:/usr/local/bin`
- For a path like `subdir/child/main.go`, `filepath.SplitList` returns `["subdir/child/main.go"]` (length 1) — never 3
- `MaxDepth: 3` in `DefaultDetectOptions()` is the intended guard for non-monorepo detection
- The bug means the detector always searches the entire directory tree regardless of depth setting
- This can cause false positives in repos with deep nested stacks (e.g., a test fixture `*.tf` file 5 levels deep)

## Fix

Replace line 217 with the correct path depth calculation:

```go
// Wrong:
depth := len(filepath.SplitList(filepath.ToSlash(rel)))

// Correct:
depth := len(strings.Split(filepath.ToSlash(rel), "/"))
```

## Acceptance Criteria

- [ ] Fix applied to `cli/detector/detector.go`
- [ ] Test added for `MaxDepth` limiting: a file at depth 4 is not detected when `MaxDepth: 3`
- [ ] Test added for monorepo mode (`MonoRepo: true`) bypassing the depth limit
- [ ] `go test ./...` passes
