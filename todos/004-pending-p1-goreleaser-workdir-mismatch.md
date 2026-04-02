---
status: pending
priority: p1
issue_id: "004"
tags: [code-review, ci, release, bug]
---

# GoReleaser workdir/config path mismatch breaks every release

## Problem Statement

`.github/workflows/release.yml` sets `workdir: cli` which makes GoReleaser run from `cli/`. But `.goreleaser.yml` lives at the repo root. GoReleaser looks for its config in the workdir and will fail with "config file not found."

## Findings

- `release.yml`: `with: workdir: cli`
- `.goreleaser.yml` location: repo root `/Users/.../agentic-coding/.goreleaser.yml`
- GoReleaser when run from `cli/` searches for `.goreleaser.yml` in `cli/` — not found

## Fix

Move `.goreleaser.yml` into `cli/`. Update any relative path references within it (`../LICENSE`, `../README.md` if present — though the current config doesn't include extra files, so this may be clean).

## Acceptance Criteria

- [ ] `.goreleaser.yml` moved to `cli/.goreleaser.yml`
- [ ] `release.yml` `workdir: cli` continues to work
- [ ] `goreleaser check` (or `goreleaser --skip-validate`) runs without error from `cli/`
- [ ] All 6 build targets (linux/darwin/windows × amd64/arm64) are correct in the config
