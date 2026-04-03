---
status: pending
priority: p3
issue_id: "030"
tags: [code-review, quality, go]
---

# Go code quality: dead code, misleading comments, missing ml capitalize case

## A: `renderer.go:251` — `logf` is dead code, verbose flag has no effect on renderer

`cli/renderer/renderer.go:251–255` defines `logf(format string, args ...any)` that checks `r.Verbose`. No call site in the renderer uses it — all output goes directly through `fmt.Fprintf(r.Out, ...)`. The `--verbose` flag is wired up in `cmd/init.go:112` but has no observable effect on renderer output (only on summary printing).

**Fix:** Either call `logf` in appropriate places within `executeCreate`, `executeInject`, `executeManaged` to emit per-operation detail, or remove it and document that verbose is handled at the command level.

---

## B: `cmd/init.go:269–282` — `capitalize()` missing `"ml"` case

The `capitalize` switch handles known stacks (`typescript`, `python`, `go`, `terraform`) for proper casing in SkipIf sentinels. `"ml"` is missing. If ML stack is detected, `capitalize("ml")` falls through to the default (`strings.ToUpper(s[:1]) + s[1:]`) and returns `"Ml"`, producing `SkipIf: "## Ml Rules"` — which won't match `"## ML Rules"` or any reasonable human-written sentinel.

**Fix:** Add `case "ml": return "ML"` to the capitalize switch.

---

## C: `signals.go:124` — ML `Pipfile` signal weight comment is misleading

The `Pipfile` signal for ML has `Weight: 0.3` in the struct but also has a `ContentCheck` that returns `0.0` when no ML deps are found. The `Weight` field is only used when `ContentCheck == nil` — when ContentCheck is set, Weight is irrelevant. The comment "only if ML deps present" implies the 0.3 weight is conditionally applied, which is wrong. The ContentCheck approach returns 0.0 (no match) or a weighted value when ML deps are found, making the `Weight: 0.3` a dead field.

**Fix:** Add a comment clarifying that `Weight` is ignored when `ContentCheck` is non-nil: `// Weight unused when ContentCheck is set; ContentCheck returns 0.0 or scored value`

---

## D: `cmd/init.go:191` — dead `_ = targetDir` parameter

`buildOperations` accepts `targetDir string` but does `_ = targetDir` on line 191. Either remove the parameter or add a comment explaining the intent.

## Acceptance Criteria

- [ ] `logf` is either used for verbose per-operation output or removed
- [ ] `capitalize` handles `"ml"` → `"ML"`
- [ ] ML `Pipfile` signal has a clarifying comment about Weight being unused
- [ ] `targetDir` parameter is removed or documented
