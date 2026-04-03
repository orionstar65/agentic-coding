---
title: "Remediate All Code Review Gaps"
type: feat
status: active
date: 2026-04-02
---

# Remediate All Code Review Gaps

## Overview

Address all findings from the exhaustive review in `todos/`. 11 actionable todos (001-012, excluding 003 which is a false alarm — `schemas/.agentic-coding-manifest.json` does exist). Organized into 6 phases by dependency order and risk. Phases 1, 4, and 5 can be parallelized; Phases 2 and 3 are sequential by dependency.

**One pre-condition confirmed:** `todos/003` is **CLOSED** — the CI `validate-schema` job correctly references `schemas/.agentic-coding-manifest.json` which exists.

---

## Technical Context

### embed.FS hard constraint
`cli/go.mod` module root is `cli/`. Go's `//go:embed` directive cannot reference paths outside the module directory (`../templates/` is forbidden). **Solution:** move `templates/` inside `cli/` → `cli/templates/`. All 15 existing `.tmpl` files relocate; CONTRIBUTING.md references update accordingly.

### Stack template injection
`stackOperations()` in `cli/cmd/init.go:213` returns `nil`. Base templates have `{{/* STACK_SPECIFIC_RULES */}}` which is a Go template **comment** (no output). After embed.FS is wired, stack partials will be loaded and injected via `OpInject` operations appending to CLAUDE.md and AI_GUIDELINES.md.

### Depth detection bug
`detector.go:220` uses `filepath.SplitList(filepath.ToSlash(rel))` — splits on `:` (OS path list separator), not `/`. For any nested path, depth is always 1. Fix: `strings.Count(filepath.ToSlash(rel), "/") + 1`.

---

## Implementation Phases

### Phase 1 — P1 Quick Fixes (parallel, no dependencies)

Three independent one-file fixes. Can be dispatched as parallel subagents.

#### Task 1.A — Fix MaxDepth detection bug (todo 002)

**File:** `cli/detector/detector.go:220`

**Change:**
```go
// Before:
depth := len(filepath.SplitList(filepath.ToSlash(rel)))

// After:
depth := strings.Count(filepath.ToSlash(rel), "/") + 1
```

Add `"strings"` to imports if not present.

**Tests to add** in `cli/detector/detector_test.go`:
- `TestDetectMaxDepthRespected`: create a `.tf` file at depth 4 in a temp dir; with default `MaxDepth: 3`, Terraform should NOT be detected
- `TestDetectMonoRepoBypassesMaxDepth`: same setup with `MonoRepo: true` should detect Terraform

**Verification:** `go test ./cli/detector/... -run TestDetectMaxDepth -v`

---

#### Task 1.B — Fix init idempotency fallthrough (todo 005)

**File:** `cli/cmd/init.go:55-59`

**Change:** Add `return nil` after the CLAUDE.md warning:
```go
if _, err := os.Stat(claudeMDPath); err == nil && !flagForce {
    fmt.Println("CLAUDE.md already exists. Use --force to overwrite, or run 'agentic-coding upgrade'.")
    return nil  // ← ADD THIS
}
```

**Verification:** Manual test — create an empty `CLAUDE.md` in a temp dir, run `agentic-coding init`, confirm it exits cleanly with the message. With `--force`, confirm it overwrites.

---

#### Task 1.C — Fix GoReleaser workdir/config mismatch (todo 004)

**File to move:** `.goreleaser.yml` → `cli/.goreleaser.yml`

The `builds[0].main: .` path is already correct for running from `cli/`. No relative paths in the config reference the parent directory. Simple file move.

**After move:** Run `goreleaser check` from `cli/` to verify config is valid.

**Verify:** Confirm `release.yml` `workdir: cli` now finds the config at `cli/.goreleaser.yml`.

---

### Phase 2 — embed.FS Architecture (sequential, blocks Phase 3)

This is the largest change. Must complete before Phase 3.

#### Task 2 — Wire embed.FS and move templates into cli/ (todo 001)

**Step 1: Move template directory**
```
templates/ (repo root) → cli/templates/
```
This places all `.tmpl` files within the `cli/` Go module boundary where `//go:embed` can reach them.

**Step 2: Add embed directive in `cli/cmd/init.go`**

Add at top of file (after `package cmd`):
```go
import "embed"

//go:embed templates
var templateFS embed.FS
```

**Step 3: Update `renderer.New()` call**

In `cli/cmd/init.go` line 93, replace `fs.FS(nil)` with:
```go
r := renderer.New(templateFS, cwd, os.Stdout)
```

**Step 4: Add `loadTemplate()` helper**

In `cli/cmd/init.go`, add a helper that reads from the embedded FS:
```go
func loadTemplate(name string) string {
    data, err := templateFS.ReadFile("templates/" + name)
    if err != nil {
        panic(fmt.Sprintf("missing embedded template %s: %v", name, err))
    }
    return string(data)
}
```

**Step 5: Replace inline string constants with `loadTemplate()` calls**

In `baseOperations()`, replace each `Content: claudeMDTemplate` etc. with:
```go
Content: loadTemplate("base/CLAUDE.md.tmpl"),
Content: loadTemplate("base/AI_GUIDELINES.md.tmpl"),
// etc.
```

**Step 6: Delete the inline template string constants** (lines 259-526 in current `init.go`).

**Step 7: Update CONTRIBUTING.md and README.md**

Any references to `templates/` as a top-level directory should update to `cli/templates/`. The CONTRIBUTING.md section on "Stack template contributions" mentions `templates/<stack>/`.

**Verification:**
```bash
cd cli
go build ./...   # must compile with embedded templates
./agentic-coding init --dry-run  # must render templates from embedded FS
go test ./...
```

**Regression check:** `go test ./cli/renderer/... -v` — all 9 existing tests must pass.

---

### Phase 3 — Stack Template Injection (depends on Phase 2)

#### Task 3 — Implement stackOperations() and stack partial injection (todo 010)

**Step 1: Add stack-specific template files** (see also Phase 5, Task 5.A for missing files)

Ensure these files exist in `cli/templates/`:
```
cli/templates/typescript/CLAUDE.md.partial.tmpl
cli/templates/typescript/AI_GUIDELINES.md.partial.tmpl
cli/templates/python/CLAUDE.md.partial.tmpl
cli/templates/python/AI_GUIDELINES.md.partial.tmpl
cli/templates/go/CLAUDE.md.partial.tmpl
cli/templates/go/AI_GUIDELINES.md.partial.tmpl
cli/templates/terraform/CLAUDE.md.partial.tmpl
cli/templates/terraform/AI_GUIDELINES.md.partial.tmpl
```

**Decision on naming:** Rename existing `rules.md.tmpl` → `CLAUDE.md.partial.tmpl` and `gotchas.md.tmpl` → `AI_GUIDELINES.md.partial.tmpl` to match the spec convention. The content is already correct.

**Step 2: Implement `stackOperations()`**

```go
func stackOperations(s detector.Stack) []renderer.FileOperation {
    stack := string(s)
    claudePartial := "templates/" + stack + "/CLAUDE.md.partial.tmpl"
    guidelinesPartial := "templates/" + stack + "/AI_GUIDELINES.md.partial.tmpl"
    
    var ops []renderer.FileOperation
    
    if data, err := templateFS.ReadFile(claudePartial); err == nil {
        ops = append(ops, renderer.FileOperation{
            Type:    renderer.OpInject,
            Path:    "CLAUDE.md",
            Content: "\n" + string(data),
            SkipIf:  "## " + stack + " Rules",  // idempotent guard
        })
    }
    if data, err := templateFS.ReadFile(guidelinesPartial); err == nil {
        ops = append(ops, renderer.FileOperation{
            Type:    renderer.OpInject,
            Path:    "docs/AI_GUIDELINES.md",
            Content: "\n" + string(data),
            SkipIf:  "## " + stack + " Gotchas",  // idempotent guard
        })
    }
    return ops
}
```

**Step 3: Update base templates** — remove the `{{/* STACK_SPECIFIC_RULES */}}` comment placeholders from `CLAUDE.md.tmpl` and `AI_GUIDELINES.md.tmpl` (they're inert Go comments now; injection happens via `OpInject`).

**Tests to add:**
- `TestInitTypeScriptStackIncludesRules`: run init in a TypeScript temp dir, verify CLAUDE.md contains "TypeScript Rules"
- `TestInitGoStackIncludesRules`: same for Go
- `TestInitPolyglotHasBothStacks`: both TypeScript and Go rules appear in output

**Verification:**
```bash
cd /tmp && mkdir ts-test && cd ts-test && touch tsconfig.json
agentic-coding init --dry-run  # CLAUDE.md output must contain TypeScript Rules section
```

---

### Phase 4 — CLI Improvements (parallel, no dependency on Phases 2-3)

#### Task 4.A — Propagate file errors to exit code (todo 007)

**File:** `cli/cmd/init.go`

After line 116 (`results := r.ExecuteAll(ops2)`), add:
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
    return fmt.Errorf("%d file operation(s) failed — check permissions and retry", errCount)
}
```

Remove the standalone `r.PrintSummary(results)` call (it's now inline above).

**Verification:** Create a read-only file in a temp dir, attempt to overwrite it with `OpCreate --force`, confirm non-zero exit.

---

#### Task 4.B — Implement upgrade command file rendering (todo 006)

**File:** `cli/cmd/upgrade.go`

Replace the stub upgrade body with actual managed-block re-rendering:

```go
// After version comparison, re-render managed files:
if currentVersion == cliVersion {
    fmt.Println("Already up to date.")
    return nil
}

// Load managed file paths from manifest
managedFiles := manifest["files_created"].([]interface{})

// Re-render each file that contains managed markers
for _, f := range managedFiles {
    filePath := filepath.Join(cwd, f.(string))
    // Check if file contains managed markers
    content, _ := os.ReadFile(filePath)
    if !strings.Contains(string(content), "# BEGIN AGENTIC-CODING MANAGED") {
        continue
    }
    // Derive which template to use from filename
    templateName := managedTemplateFor(f.(string))
    if templateName == "" {
        continue
    }
    op := renderer.FileOperation{
        Type:    renderer.OpManaged,
        Path:    f.(string),
        Content: loadTemplate(templateName),
    }
    ctx := renderer.NewRenderContext(filepath.Base(cwd), nil, false, version)
    rendered, _ := r.RenderTemplate(op.Content, ctx)
    op.Content = rendered
    r.ExecuteAll([]renderer.FileOperation{op})
}
```

Add a `managedTemplateFor(filename string) string` helper that maps known managed filenames to their template paths (e.g., `"install-hooks.sh"` → `"base/install-hooks.sh.tmpl"`).

**Verification:** Modify `cli/templates/base/install-hooks.sh.tmpl`, rebuild CLI, run `agentic-coding upgrade` in a repo with an existing `install-hooks.sh`, confirm the managed block is updated.

---

### Phase 5 — Content and Template Gaps (parallel)

#### Task 5.A — Create missing template files (todo 008)

Create these files in `cli/templates/` (after Phase 2 moves templates inside cli/):

**`cli/templates/base/first-run-briefing.md.tmpl`**
Extract the heredoc content from `install-hooks.sh.tmpl` into a standalone template. This is the session-start welcome message. Content:
```markdown
# First Session Briefing — {{.ProjectName}}

You are starting your first session in this repository.

Key files to read for project context:
- `CLAUDE.md` — project directives and architecture rules
- `docs/AI_GUIDELINES.md` — known gotchas and architecture notes

Run `/onboard` to get a full orientation to the current project state.

When you encounter something Claude gets wrong, document it in `docs/AI_GUIDELINES.md`.
Three minutes of documentation prevents thirty minutes of re-explanation in every future session.
```

**`cli/templates/typescript/pre-commit-check.sh.tmpl`**
A structural pre-commit check for TypeScript projects (generalized from Connectors pattern — check structure, not semantics):
```bash
#!/bin/bash
# TypeScript structural check — runs on pre-commit
# Checks that TypeScript files use ESM imports, not require()

STAGED=$(git diff --cached --name-only --diff-filter=ACM | grep '\.tsx\?$')
if [ -z "$STAGED" ]; then exit 0; fi

VIOLATIONS=$(echo "$STAGED" | xargs grep -l "require(" 2>/dev/null | head -5)
if [ -n "$VIOLATIONS" ]; then
    echo "Pre-commit: CommonJS require() found in staged TypeScript files:"
    echo "$VIOLATIONS"
    echo "This project uses ESM. Use import/export instead."
    exit 1
fi
```

**`cli/templates/python/pre-commit-check.sh.tmpl`**
```bash
#!/bin/bash
# Python structural check — runs on pre-commit
# Checks for mutable default arguments (common Claude gotcha)

STAGED=$(git diff --cached --name-only --diff-filter=ACM | grep '\.py$')
if [ -z "$STAGED" ]; then exit 0; fi

if echo "$STAGED" | xargs grep -l "def .*=\[\]\|def .*={}" 2>/dev/null | grep -q .; then
    echo "Pre-commit: Possible mutable default argument in staged Python files."
    echo "Use None as default and initialize inside the function."
    exit 1
fi
```

**`cli/templates/go/pre-commit-check.sh.tmpl`**
```bash
#!/bin/bash
# Go structural check — runs on pre-commit
# Checks that errors are not silently discarded

STAGED=$(git diff --cached --name-only --diff-filter=ACM | grep '\.go$')
if [ -z "$STAGED" ]; then exit 0; fi

if echo "$STAGED" | xargs grep -l ", _ =" 2>/dev/null | grep -q .; then
    echo "Pre-commit: Error discarded with '_, =' in staged Go files."
    echo "Always handle errors explicitly."
    exit 1
fi
```

**`cli/templates/typescript/install-hooks.js.tmpl`**
Node-based hook installer for TypeScript projects (generalized from Connectors install-hooks.js):
```javascript
#!/usr/bin/env node
// install-hooks.js — TypeScript/Node hook installer
// Generated by agentic-coding {{.CLIVersion}}

const fs = require('fs');
const path = require('path');
const { execSync } = require('child_process');

const gitRoot = execSync('git rev-parse --show-toplevel', { encoding: 'utf8' }).trim();
const hooksDir = path.join(gitRoot, '.git', 'hooks');
const preCommitPath = path.join(hooksDir, 'pre-commit');
const marker = '# agentic-coding-ts-check';

// Install pre-commit structural check
const hookContent = fs.existsSync(preCommitPath)
  ? fs.readFileSync(preCommitPath, 'utf8')
  : '#!/bin/bash\n';

if (hookContent.includes(marker)) {
  console.log('  SKIPPED: TypeScript pre-commit hook already installed');
} else {
  const addition = `\n${marker}\nbash "$(git rev-parse --show-toplevel)/pre-commit-check.sh"\n`;
  fs.writeFileSync(preCommitPath, hookContent + addition);
  fs.chmodSync(preCommitPath, '755');
  console.log('  ✓ TypeScript pre-commit hook installed');
}
```

**Rename existing files** (post-Phase-2 move, renaming within `cli/templates/`):
```
typescript/rules.md.tmpl    → typescript/CLAUDE.md.partial.tmpl
typescript/gotchas.md.tmpl  → typescript/AI_GUIDELINES.md.partial.tmpl
python/rules.md.tmpl        → python/CLAUDE.md.partial.tmpl
python/gotchas.md.tmpl      → python/AI_GUIDELINES.md.partial.tmpl
go/rules.md.tmpl            → go/CLAUDE.md.partial.tmpl
go/gotchas.md.tmpl          → go/AI_GUIDELINES.md.partial.tmpl
terraform/rules.md.tmpl     → terraform/CLAUDE.md.partial.tmpl
terraform/gotchas.md.tmpl   → terraform/AI_GUIDELINES.md.partial.tmpl
base/gitignore.tmpl         → base/gitignore-append.tmpl
```

---

#### Task 5.B — Community contribution template + meta plugin (todo 009)

**Create `community/tips/_template.md`:**
```markdown
---
title: ""
author: Your Full Name
date: YYYY-MM-DD
last_verified: YYYY-MM-DD
tags:
  - General
content_type: tip
maturity: draft
description: ""
---

# Title

One-sentence summary of what this tip teaches.

## The problem

What scenario does this address? What did Claude do wrong, or what pattern do engineers miss?

## The fix

The specific technique, command, or configuration that resolves it.

## CLAUDE.md rule

If this tip maps to a CLAUDE.md rule, include it here as a code block:

```markdown
## [Section Name]

[Rule text in imperative voice]
```

## When this applies

Optional: stack versions, specific conditions, or caveats.
```

Also create equivalents for gotchas (`community/gotchas/_template.md`) and guides (`community/guides/_template.md`), and update CONTRIBUTING.md to reference them.

**Add `meta` plugin to `mkdocs.yml`:**
```yaml
plugins:
  - search
  - meta           # ← ADD THIS — enables .meta.yml auto-tagging
  - tags:
      # ... rest unchanged
```

**Verification:** Build MkDocs locally with `mkdocs build --strict` and confirm no errors. Verify that a file in `community/tips/typescript/` inherits the `TypeScript` tag from `.meta.yml`.

---

#### Task 5.C — Expand Jira guide (todo 011)

**File:** `community/guides/jira-claude-code-workflow.md`

Expand to include:

1. **Complete `load-jira-context.sh` script** — include the full working implementation using the Atlassian MCP via Claude Code's hook protocol. The script should:
   - Parse the current branch name for a ticket ID (e.g., `PROJ-123`)
   - Call the Atlassian MCP to fetch ticket summary and acceptance criteria
   - Output as `additionalContext:` for Claude Code's SessionStart hook
   - Explain the `additionalContext:` format with a concrete example

2. **End-to-end worked example** — narrate a complete session: pick up `PROJ-456`, implement a feature, Claude updates the ticket. Use a realistic ticket description.

3. **Jira ticket update guidance** — what to write at session end: summary of what was implemented, any outstanding items, link to the PR or commit.

4. **`additionalContext` explanation** — a short box explaining what it is and how Claude Code injects it.

5. **Error state coverage** — what to do when: ticket not found, MCP auth expired, branch name has no ticket ID.

Bump `maturity` from `draft` to `reviewed` after expansion.

---

### Phase 6 — Polish (todo 012)

Small independent items, can be done in any order:

| Item | File | Change |
|------|------|--------|
| Fix `promptStarterPack` UX | `cli/cmd/init.go` | Change `[y/N]` prompt to "If you'd like the starter pack, run these commands:" — no fake interactive prompt |
| Fix `\n` literals in tests | `cli/detector/detector_test.go` | Replace `"flask==3.0.0\nrequests==2.31.0"` with backtick strings using real newlines |
| Add CI push trigger | `.github/workflows/ci.yml` | Add `push: branches: [main]` to `on:` block |
| Add CLI-to-model mapping | `docs/philosophy.md` | Add one paragraph/table mapping `agentic-coding init` → three-layer model |
| Add cost + security FAQs | `docs/faq.md` | Add "What does this cost?" and "Is this approved by security?" sections |
| Add mkdocs requirements.txt | repo root | Create `requirements.txt` with `mkdocs-material>=9.5`, `mkdocs-git-revision-date-localized` |
| Rename gitignore template | `cli/templates/base/` | `gitignore.tmpl` → `gitignore-append.tmpl` |
| Add `--verbose` behavior | `cli/renderer/renderer.go` | Fix `if r.Verbose \|\| true` to `if r.Verbose` — add debug logging in verbose mode |
| Fix `--stack` validation | `cli/cmd/init.go` | Validate stack names against known constants, print error for unknown stacks |
| Rewrite `\n` test strings | `cli/detector/detector_test.go` | Use real newlines in test file content |

---

## Acceptance Criteria

### Phase 1
- [ ] `go test ./cli/detector/...` passes with MaxDepth tests added
- [ ] `agentic-coding init` in a repo with existing CLAUDE.md exits with message, not re-runs
- [ ] `.goreleaser.yml` is at `cli/.goreleaser.yml` and `goreleaser check` passes from `cli/`

### Phase 2
- [ ] `//go:embed templates` is present in `cli/cmd/init.go`
- [ ] `Renderer.TemplateFS` receives a non-nil embedded FS
- [ ] No inline template string constants remain in `init.go`
- [ ] `go build ./...` and `go test ./...` pass

### Phase 3
- [ ] `agentic-coding init` in a TypeScript repo includes TypeScript-specific rules in CLAUDE.md
- [ ] Running init twice in a TypeScript repo — second run skips (idempotent SkipIf guard)
- [ ] Polyglot repo gets both stacks' rules in CLAUDE.md

### Phase 4
- [ ] `agentic-coding init` with a failed file write exits non-zero
- [ ] `agentic-coding upgrade` updates the managed block in `install-hooks.sh`

### Phase 5
- [ ] All AC-065 through AC-079 template files exist at `cli/templates/` with spec-correct names
- [ ] `community/tips/_template.md` exists and `cp` command in CONTRIBUTING.md works
- [ ] `mkdocs.yml` includes `- meta` plugin
- [ ] Jira guide includes working `load-jira-context.sh` and has maturity `reviewed`

### Phase 6
- [ ] All polish items from todo-012 resolved
- [ ] `go test ./...` passes after all changes

---

## Risk Analysis

| Risk | Likelihood | Mitigation |
|------|-----------|------------|
| Moving `templates/` to `cli/templates/` breaks external references | Low | Update CONTRIBUTING.md; no other code references the path |
| embed.FS change breaks existing tests | Medium | All 9 renderer tests use string content directly — unaffected. Detector tests unaffected. Only new integration tests needed. |
| Renaming template files breaks init.go | High (if Phase 3 is done without Phase 2) | Phase ordering enforced: Phase 2 (embed.FS) must complete before Phase 3 (loadTemplate calls) |
| SkipIf guard for stack injection collides | Low | Using `"## TypeScript Rules"` as sentinel is specific enough; real collision requires user to manually add that exact section |

---

## Dependency Graph

```
Phase 1 (1.A, 1.B, 1.C) ── independent, parallel
Phase 2 ── blocks Phase 3
Phase 3 ── blocked by Phase 2
Phase 4 (4.A, 4.B) ── independent of all others, parallel with Phase 2
Phase 5 (5.A, 5.B, 5.C) ── 5.A blocked by Phase 2 (templates must be in cli/); 5.B and 5.C independent
Phase 6 ── independent, do last
```

**Recommended dispatch order:**
1. Launch Phase 1 (3 parallel subagents) + Phase 4 (2 parallel subagents) simultaneously
2. Launch Phase 2 after Phase 1 completes (or in parallel if no conflicts)
3. Launch Phase 3 after Phase 2 completes
4. Launch Phase 5.B + 5.C in parallel (independent), Phase 5.A after Phase 2
5. Launch Phase 6 last

---

## Files Modified / Created

### Modified
- `cli/detector/detector.go` — depth fix
- `cli/cmd/init.go` — idempotency fix, embed.FS wiring, stackOperations, exit code
- `cli/cmd/upgrade.go` — implement managed file rendering
- `cli/renderer/renderer.go` — fix Verbose flag
- `.github/workflows/ci.yml` — add push trigger
- `.github/workflows/release.yml` — (already correct with workdir: cli after goreleaser move)
- `mkdocs.yml` — add meta plugin
- `docs/philosophy.md` — CLI-to-model mapping
- `docs/faq.md` — cost + security FAQs
- `CONTRIBUTING.md` — update templates/ path references + add template file references

### Moved
- `.goreleaser.yml` → `cli/.goreleaser.yml`
- `templates/*` → `cli/templates/*`
- `cli/templates/*/rules.md.tmpl` → `cli/templates/*/CLAUDE.md.partial.tmpl` (×4)
- `cli/templates/*/gotchas.md.tmpl` → `cli/templates/*/AI_GUIDELINES.md.partial.tmpl` (×4)
- `cli/templates/base/gitignore.tmpl` → `cli/templates/base/gitignore-append.tmpl`

### Created
- `cli/templates/base/first-run-briefing.md.tmpl`
- `cli/templates/typescript/pre-commit-check.sh.tmpl`
- `cli/templates/typescript/install-hooks.js.tmpl`
- `cli/templates/python/pre-commit-check.sh.tmpl`
- `cli/templates/go/pre-commit-check.sh.tmpl`
- `community/tips/_template.md`
- `community/gotchas/_template.md`
- `community/guides/_template.md`
- `requirements.txt`
- `docs/plans/2026-04-02-feat-remediate-review-gaps-plan.md`
- `cli/detector/detector_test.go` additions (not a new file — additions to existing)

### Closed as Non-Issue
- `todos/003` — `schemas/.agentic-coding-manifest.json` exists; CI job is correct

---

## Sources & References

- Review findings: `todos/001` through `todos/012`
- Go embed documentation: https://pkg.go.dev/embed
- GoReleaser workdir: https://goreleaser.com/customization/builds/
- MkDocs Material meta plugin: https://squidfunk.github.io/mkdocs-material/reference/meta-tags/
- Existing code: `cli/cmd/init.go`, `cli/detector/detector.go`, `cli/renderer/renderer.go`
