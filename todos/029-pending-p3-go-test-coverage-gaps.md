---
status: pending
priority: p3
issue_id: "029"
tags: [code-review, testing, go]
---

# Go test coverage has multiple gaps in detector, renderer, and cmd packages

## A: cmd package has zero tests

`cli/cmd/` has no `*_test.go` files. The `init` and `upgrade` flows are entirely untested. Key untested behaviors:
- `--dry-run` never writes files
- `--force` overwrites existing files
- `--stack` override bypasses detection and parses comma-separated values
- Existing `.agentic-coding.json` causes early exit
- `writeManifest` produces valid JSON with all required fields
- Init twice on same dir produces no changes (idempotency)

These are integration tests more than unit tests — use `os.MkdirTemp` + filesystem scaffolding per the detector test pattern.

---

## B: Detector tests have four gaps

1. **Zero ML stack tests** — `StackML` is defined with signals but never tested. Missing:
   - ML detected from `requirements.txt` with `torch`/`pandas` (≥0.7 threshold)
   - ML detected from `*.ipynb` alone (0.8 confidence)
   - ML NOT detected from plain `requirements.txt` without ML deps
   - ML + Python both detected (polyglot)

2. **No `.nvmrc`-only test** — `.nvmrc` = 0.3 confidence, should not reach 0.7 threshold. No test asserts this.

3. **`tsconfig.json` confidence asserted `>= 0.9` instead of `== 1.0`** (`detector_test.go:23`) — would pass even if confidence degraded to 0.9.

4. **No test for `tsconfig.json` + `package.json` combination** — spec says this should yield 1.0 TypeScript confidence. Not tested.

---

## C: Renderer tests have two gaps

1. **`OpManaged` new-file path not tested** — `renderer.go:172` handles `os.IsNotExist` (creates new file with markers). No test covers this path.

2. **`OpInject` with non-existent target file not tested** — `executeInject` creates the file if it doesn't exist. No test covers this path.

---

## Acceptance Criteria

- [ ] `cli/cmd/` has at least one test file covering dry-run, force, and manifest writing
- [ ] ML stack detection has ≥3 tests (detected, not detected, polyglot)
- [ ] `.nvmrc`-only detection test added (should be below threshold)
- [ ] `tsconfig.json` confidence assertion changed to `== 1.0`
- [ ] `tsconfig.json + package.json` combination test added
- [ ] `OpManaged` new-file path has a test
- [ ] `OpInject` with non-existent file has a test
