---
status: pending
priority: p1
issue_id: "014"
tags: [code-review, cli, correctness, detector]
---

# Detector has two correctness bugs: wrong confidence score and dual-key file map

## A: `package.json + typescript devDep` returns 0.9, spec requires 0.8

`cli/detector/signals.go:29` — the TypeScript signal's ContentCheck returns 0.9 when `typescript` is found in devDependencies. The master prompt specification is explicit: `package.json with typescript in devDeps = 0.8`. The comment in the code even says "bumped to 0.9" — a deliberate deviation from spec.

**Fix:** Change the ContentCheck return value from `0.9` to `0.8`.

Also: `tsconfig.json` alone should yield confidence `1.0`. `cli/detector/detector_test.go:23` asserts `>= 0.9`, which would pass even if score degraded to 0.9. Fix assertion to `== 1.0`.

---

## B: Both basename and relpath stored in file map — overly broad exact-match signals

`cli/detector/detector.go:233–236` — `collectFiles` stores both `filepath.Base(path)` and the relative path `rel` in the same `map[string]bool`. This means file signals that check for "requirements.txt" fire if **any** `requirements.txt` exists anywhere in the tree, not just at meaningful locations. For shallow repos this is fine, but for monorepos or deeply nested projects it can cause false positives.

The deeper issue: exact-match signals intended to match root-level files (e.g., `go.mod` at the module root) will also match identically-named files in subdirectories (e.g., `vendor/some-lib/go.mod`).

**Fix:** Document the intended semantics and add a `pathParts` threshold to exact-match signals, or separate the basename and relpath maps so signals can declare which they want to match against.

## Acceptance Criteria

- [ ] TypeScript ContentCheck for `package.json + typescript devDep` returns `0.8`
- [ ] `tsconfig.json`-only confidence asserted `== 1.0` in test
- [ ] Dual-key map behavior is either fixed with a semantic separation or documented as intentional with a test asserting expected behavior
