---
status: pending
priority: p3
issue_id: "012"
tags: [code-review, polish, quality]
---

# Miscellaneous polish items — P3

## A: promptStarterPack reads no input despite printing [y/N]

`cli/cmd/init.go` lines 250-257 print a `[y/N]` prompt but immediately print the manual steps without reading stdin. Confusing UX.

**Fix:** Either implement actual stdin reading (accept y/n), or change the text to "If you'd like the Pryon starter pack, run:" (no fake prompt).

---

## B: \n literals in detector tests (not real newlines)

`cli/detector/detector_test.go` lines ~94, 112, 130 use raw string literals like `"flask==3.0.0\nrequests==2.31.0"` where `\n` is a literal two-character sequence, not a newline. The tests pass coincidentally because substring checks still find the content, but the files written to temp dirs don't have the format they're intended to simulate.

**Fix:** Use backtick strings with real newlines:
```go
"flask==3.0.0\nrequests==2.31.0"
// →
`flask==3.0.0
requests==2.31.0`
```

---

## C: CI has no push trigger on main

`.github/workflows/ci.yml` only triggers on `pull_request`. Direct pushes to main bypass all checks.

**Fix:** Add `push: branches: [main]` trigger.

---

## D: Philosophy.md missing CLI-to-model mapping

`docs/philosophy.md` explains the three-layer model (Capture → Enforce → Activate) well but never maps it to the concrete CLI commands that install each layer. Engineers reading to understand what they're building don't get the connection.

**Fix:** Add one paragraph or table mapping: `agentic-coding init` → installs all three layers; install-hooks.sh → Enforce layer; first-run.sh → Activate layer; CLAUDE.md + AI_GUIDELINES.md → Capture layer.

---

## E: FAQ missing cost and security-approval questions

`docs/faq.md` is strong but missing two FAQs that will be among the first questions engineers and managers ask:
- "What does this cost?" (Claude Max subscription, API pricing, Enterprise plan)
- "Is this approved by security / do we have compliance concerns?"

**Fix:** Add both as short, honest FAQs. For cost: link to Anthropic pricing. For security: reference the security posture doc and the fact that Claude Code Enterprise is already procured (D-15 from the manifest).

---

## F: mkdocs-material requirements.txt missing

`docs.yml` workflow runs `mkdocs gh-deploy` but no `requirements.txt` or `pip install` step exists. If the workflow ever needs to run, it will fail.

**Fix:** Either add a `requirements.txt` at repo root with `mkdocs-material>=9.5`, `mkdocs-git-revision-date-localized`, or add an explicit pip install step in `docs.yml`.

---

## G: goreleaser.yml — gitignore-append.tmpl naming

The gitignore template is `templates/base/gitignore.tmpl` but the spec calls it `gitignore-append.tmpl`. Minor naming inconsistency. Update the filename to match the spec or confirm the deviation is intentional.

## Acceptance Criteria

Each item above is independent. Work them in any order. Each is a small, bounded change.