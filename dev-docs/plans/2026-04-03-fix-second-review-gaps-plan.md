---
title: "fix: Resolve all second-review gaps (todos 013–032)"
type: fix
status: active
date: 2026-04-03
---

# Fix: Resolve All Second-Review Gaps

## Overview

The second comprehensive review of `pryonai/agentic-coding` found 20 gaps across the Go CLI, templates, documentation, and CI infrastructure. This plan sequences all fixes from P1 (critical) through P3 (polish), grouped into logical implementation phases to minimize context-switching and ensure dependencies are resolved before dependent items.

**Todos addressed:** 013, 014, 015, 016, 017, 018, 019, 020, 021, 022, 023, 024, 025, 026, 027, 028, 029, 030, 031, 032

---

## Implementation Phases

### Phase 1: Go CLI Correctness & Spec Compliance (P1 + P2 code)

Fixes bugs in `cli/cmd/` and `cli/detector/`. All Go changes; should compile and pass `go test ./...` at the end of this phase.

#### Task 1.1 — `upgrade.go` correctness bugs (todo 013)

**File:** `cli/cmd/upgrade.go`

1. **Double filepath.Base (line ~101):** Change `renderer.NewRenderContext(filepath.Base(cwd), ...)` → `renderer.NewRenderContext(cwd, ...)`.

2. **Dual version field mismatch (~line 66):** Change version check to:
   ```go
   if m.CLIVersion == version || m.Version == version {
       fmt.Printf("Already up to date (version %s)\n", version)
       return nil
   }
   ```

3. **Manifest written before files (~line 84–90):** Move `writeManifest` call to after `r.ExecuteAll` succeeds. Pattern:
   ```go
   results := r.ExecuteAll(ops)
   // count errors
   if errCount > 0 {
       return fmt.Errorf(...)
   }
   // only now write manifest
   if err := writeManifest(...); err != nil { ... }
   ```

#### Task 1.2 — `upgrade.go` spec compliance (todo 018)

**File:** `cli/cmd/upgrade.go`

1. **Error swallowing fix (~line 109):** Change:
   ```go
   if err != nil {
       continue
   }
   ```
   To:
   ```go
   if err != nil {
       if os.IsNotExist(err) {
           continue
       }
       return fmt.Errorf("read managed file %s: %w", filePath, err)
   }
   ```

2. **Verbose diff output:** When `upgradeVerbose` (or `flagDryRun`) is true, print a before/after summary of managed regions that would be updated. Use a simple diff format: print "--- old" and "+++ new" for the managed block content.

3. **Add code comment** on the `managedTemplates` map explaining which files are "managed" and why CLAUDE.md/AI_GUIDELINES.md are explicitly excluded:
   ```go
   // managedTemplates lists files that upgrade re-renders between BEGIN/END AGENTIC-CODING MANAGED markers.
   // CLAUDE.md and AI_GUIDELINES.md are intentionally excluded — they are user-owned files that must never
   // be overwritten by the CLI.
   ```

#### Task 1.3 — `init.go` flow and UX fixes (todo 019)

**File:** `cli/cmd/init.go`

1. **Fix flow order:** Move cursor check block (currently lines 89–94) to *before* the existing setup check block (currently lines 65–75).

2. **Fix promptStarterPack:** Implement actual stdin reading:
   ```go
   func promptStarterPack() {
       fmt.Print("\nInstall the Pryon agentic coding starter pack? (requires pryonai/claude-shared) [y/N] ")
       reader := bufio.NewReader(os.Stdin)
       input, _ := reader.ReadString('\n')
       input = strings.TrimSpace(strings.ToLower(input))
       if input != "y" && input != "yes" {
           return
       }
       fmt.Println()
       fmt.Println("Run:")
       fmt.Println("  claude marketplace add github:pryonai/claude-shared")
       fmt.Println("  claude plugins install pryon-baseline")
   }
   ```
   Add `bufio` to imports.

3. **Fix call order:** Swap `printNextSteps()` and `promptStarterPack()` so starter pack comes first.

4. **Remove dead targetDir param:** Change `buildOperations(stacks, cwd)` signature to not accept `targetDir`, or simply remove the `_ = targetDir` line and document the parameter as "reserved for future per-directory overrides in monorepo mode."

#### Task 1.4 — Detector confidence score fix (todo 014)

**File:** `cli/detector/signals.go`

1. Change TypeScript ContentCheck for `package.json` with typescript devDep to return `0.8` (not `0.9`). Find the line with `return 0.9` in the TypeScript signal's ContentCheck and change to `return 0.8`.

2. Update the comment at that location from "bumped to 0.9" to "0.8 per spec".

**File:** `cli/detector/detector_test.go`

3. Change the confidence assertion for `tsconfig.json`-only test from `>= 0.9` to `== 1.0`.

Note: The dual-key file map issue (P1-5 in todo 014) is documented as a design decision issue. Add a comment in `collectFiles` explaining the dual-key behavior and its intended semantics. Fixing the semantic issue is deferred to avoid breaking existing tests without a clear benefit.

#### Task 1.5 — Template variable rendering (todo 020)

**File:** `cli/renderer/renderer.go`

1. Set `missingkey=error` on template parsing:
   ```go
   tmpl, err := template.New("").Option("missingkey=error").Parse(content)
   ```

2. Add `Version` as an alias field in `RenderContext` (or rename `CLIVersion` → `Version`):
   - If renaming: update all template files that use `{{.CLIVersion}}` to `{{.Version}}`
   - If aliasing: add `Version string` field alongside `CLIVersion` and set both in `NewRenderContext`
   - Recommended: rename to `Version` (cleaner) and update the 4–5 template files that reference `.CLIVersion`

**File:** `cli/renderer/renderer.go` — `RenderContext` struct

3. Add `MonoRepo bool` field if not already present (it is, but verify it's populated correctly).

**File:** `cli/templates/base/CLAUDE.md.tmpl`

4. Add a `{{.MonoRepo}}` conditional block:
   ```
   {{if .MonoRepo}}
   ## Monorepo Notes

   This is a monorepo setup. When working on a specific package, focus context on that package's
   directory. Use relative paths from the package root when possible.
   {{end}}
   ```

5. Add a generated-by comment using `{{.Date}}` and `{{.Version}}`:
   ```
   <!-- Generated by agentic-coding v{{.Version}} on {{.Date}} — run 'agentic-coding upgrade' to update managed sections -->
   ```

---

### Phase 2: Template Fixes (P1 + P2 templates)

#### Task 2.1 — first-run.sh JSON format (todo 015) + briefing wiring (todo 022)

**File:** `cli/templates/base/first-run.sh.tmpl`

1. Fix `additionalContext` output to emit valid JSON:
   ```bash
   # Output briefing as additionalContext JSON for Claude Code SessionStart
   BRIEFING_FILE="$(git rev-parse --show-toplevel 2>/dev/null || pwd)/.claude/first-run-briefing.md"
   if [ -f "$BRIEFING_FILE" ]; then
       python3 -c "
   import json, sys
   content = open('$BRIEFING_FILE').read()
   print(json.dumps({'additionalContext': content}))
   "
   else
       # Fallback inline briefing if rendered file not found
       python3 -c "print('{\"additionalContext\": \"Welcome to {{.ProjectName}}. Read CLAUDE.md for directives and docs/AI_GUIDELINES.md for gotchas before making changes.\"}')"
   fi
   ```

**File:** `cli/cmd/init.go` — `baseOperations()`

2. Add `first-run-briefing.md.tmpl` to base operations so it's rendered into `.claude/first-run-briefing.md`:
   ```go
   {
       Type:    renderer.OpCreate,
       Path:    ".claude/first-run-briefing.md",
       Content: loadTemplate("base/first-run-briefing.md.tmpl"),
   },
   ```

#### Task 2.2 — install-hooks.sh idempotency (todo 021)

**File:** `cli/templates/base/install-hooks.sh.tmpl`

Replace the "skip if settings.json exists" block with a merge approach:
```bash
# Merge allowedTools and SessionStart hook into .claude/settings.json
# Works whether or not settings.json already exists
SETTINGS_FILE="$GIT_ROOT/.claude/settings.json"
python3 << 'PYEOF'
import json, os

settings_file = os.environ.get('SETTINGS_FILE', '.claude/settings.json')
os.makedirs(os.path.dirname(settings_file), exist_ok=True)

try:
    with open(settings_file) as f:
        settings = json.load(f)
except (FileNotFoundError, json.JSONDecodeError):
    settings = {}

# Merge allowedTools (no duplicates)
required_tools = ["Read","Write","Edit","MultiEdit","Glob","Grep","Bash",
                  "WebFetch","TodoWrite","TodoRead","Task"]
existing = settings.get("allowedTools", [])
for t in required_tools:
    if t not in existing:
        existing.append(t)
settings["allowedTools"] = existing

# Set SessionStart hook
settings["hooks"] = settings.get("hooks", {})
settings["hooks"]["SessionStart"] = [{"type": "command", "command": "./first-run.sh"}]

with open(settings_file, 'w') as f:
    json.dump(settings, f, indent=2)
    f.write('\n')
print(f"  ✓ {settings_file} configured")
PYEOF
```

Also update all `{{.CLIVersion}}` references in this template to `{{.Version}}` (after Task 1.5 rename).

#### Task 2.3 — install-hooks.js CJS/ESM fix (todo 023)

**File:** `cli/templates/typescript/install-hooks.js.tmpl`

Rename the output file to `install-hooks.cjs` (always CJS regardless of package.json `"type"`) OR rewrite using ESM `import` syntax and save as `.mjs`.

Simplest fix: Change the template's output filename to `install-hooks.cjs` and update any references to this filename.

Also add a comment at the top:
```js
// This file intentionally uses CommonJS (require) for maximum Node.js compatibility.
// Rename to install-hooks.mjs and convert to ESM imports if your project requires it.
```

Additionally verify the pre-commit-check.sh path reference is correct by checking where the CLI actually installs it (it should be at the repo root per `baseOperations`).

---

### Phase 3: Documentation Fixes (P1 + P2 docs)

#### Task 3.1 — tags.md fix (todo 016)

**File:** `docs/tags.md`

Replace placeholder content with MkDocs Material tags page:
```markdown
# Browse by Tag

<!-- material/tags -->
```

#### Task 3.2 — cli-reference.md improvements (todo 017)

**File:** `docs/cli-reference.md`

1. Add top-level section showing `agentic-coding --help` listing subcommands and global flags.

2. Expand `upgrade` command section:
   - Clarify which flags apply (--dry-run and --verbose apply; --stack and --force do not)
   - Add example output showing the managed region diff

3. Add description of `first-run.sh` in the `init` next-steps section.

#### Task 3.3 — index.md discoverability (todo 025)

**File:** `docs/index.md`

Add a "For Teams" section linking to all 13 docs. At minimum ensure `for-engineering-managers.md`, `first-contact-session.md`, `demo-day-guide.md`, `anti-patterns.md`, `cursor-migration.md`, `graduation-criteria.md`, and `why-documentation-matters.md` are reachable from the index.

#### Task 3.4 — philosophy, getting-started, cursor-migration gaps (todo 026)

**File:** `docs/philosophy.md`
- Add explicit "Enforce layer: install-hooks.sh" and "Activate layer: first-run.sh" callouts in the three-layer section.

**File:** `docs/getting-started.md`
- Add "What to expect" subsection to "New to Claude Code" path.
- Add `/onboard` command mention to the non-engineer path.

**File:** `docs/cursor-migration.md`
- Add "What doesn't transfer" section.

#### Task 3.5 — for-engineering-managers.md content gaps (todo 027)

**File:** `docs/for-engineering-managers.md`
- Rename/reframe first section to explicitly address "support without mandating."
- Add level-specific career ladder examples (IC3/IC4/IC5).

---

### Phase 4: CI + Contributing Fixes (P2)

#### Task 4.1 — docs.yml and MkDocs community nav (todo 024)

**File:** `.github/workflows/docs.yml`
- Change pip install to `pip install -r requirements.txt`.

**File:** `mkdocs.yml`
- Add Community section to nav. Since community/ is outside docs/, set `docs_dir: .` and update all existing nav paths to include `docs/` prefix, or use a symlink approach. Check the current `docs_dir` setting first.
  
  If `docs_dir` is `docs/` (default), the simplest approach is to add symlinks or use `mkdocs-monorepo-plugin`. The cleaner approach: change `docs_dir: .` and prefix all existing doc paths with `docs/`.

#### Task 4.2 — CONTRIBUTING.md and CI template validation (todo 028)

**File:** `CONTRIBUTING.md`
- Add "Found a useful external tool or integration?" contribution path.

**File:** `scripts/validate-frontmatter.py`
- Add skip logic for `_template.md` files:
  ```python
  if os.path.basename(filepath) == '_template.md':
      continue
  ```

---

### Phase 5: Polish (P3)

#### Task 5.1 — Go test coverage (todo 029)

**File:** `cli/detector/detector_test.go`
- Add ML stack tests (3+): detected via requirements.txt with torch, detected via .ipynb, not detected from plain requirements.txt, ML+Python polyglot.
- Add `.nvmrc`-only test (below threshold).
- Add `tsconfig.json + package.json` combination test.
- Fix confidence assertion from `>= 0.9` to `== 1.0`.

**File:** `cli/renderer/renderer_test.go`
- Add `OpManaged` new-file path test.
- Add `OpInject` with non-existent target file test.

**File:** `cli/cmd/` (new file: `cmd_test.go` or `init_test.go`)
- Add integration tests using `os.MkdirTemp`:
  - `--dry-run` produces no files
  - `--force` overwrites existing CLAUDE.md
  - `--stack typescript` bypasses detection
  - Existing `.agentic-coding.json` causes early exit
  - `writeManifest` produces valid JSON

#### Task 5.2 — Go code quality (todo 030)

**File:** `cli/renderer/renderer.go`
- Use `logf` in `executeCreate`, `executeInject`, `executeManaged` for verbose per-operation logging, or remove it. Prefer using it.

**File:** `cli/cmd/init.go`
- Add `"ml"` to `capitalize()` switch: `case "ml": return "ML"`.

**File:** `cli/detector/signals.go`
- Add comment to ML Pipfile signal: `// Weight is unused when ContentCheck is non-nil`.

#### Task 5.3 — Docs polish (todo 031)

Apply all 9 small content additions across:
- `docs/philosophy.md` (A, B)
- `docs/getting-started.md` (C) — `/onboard` for non-engineer
- `docs/first-contact-session.md` (D) — group size
- `docs/for-engineering-managers.md` (E) — 90-day mental model
- `docs/anti-patterns.md` (F) — "your own project's" phrasing
- `docs/graduation-criteria.md` (G) — trusted committer definition
- `docs/why-documentation-matters.md` (H) — link to philosophy.md
- `docs/faq.md` (I) — link to security-posture.md

#### Task 5.4 — Template and CI polish (todo 032)

**File:** `cli/templates/base/AI_GUIDELINES.md.tmpl`
- Replace Go-specific example gotcha with language-agnostic agent behavior gotcha.

**File:** `cli/templates/base/install-hooks.sh.tmpl`
- Clarify whether pre-commit CLAUDE.md check exits 0 or 1; update CLAUDE.md template comment accordingly.

**File:** `cli/templates/typescript/install-hooks.js.tmpl` (or .cjs)
- Add comment about CJS intent (from Task 2.3).
- Verify pre-commit-check.sh path reference.

**File:** `cli/templates/go/pre-commit-check.sh.tmpl`
- Add comment about regex false-positive risk.

**File:** `cli/templates/base/gitignore-append.tmpl`
- Add commented-out `.claude/settings.json` option with guidance.

**File:** `scripts/check-links.sh`
- Either implement the `--local-only` flag properly or remove the flag handling and update `ci.yml`.

---

## Acceptance Criteria

### P1 (must pass before merge)
- [ ] `go test ./...` passes with all existing + new tests
- [ ] `go build ./...` compiles cleanly
- [ ] `first-run.sh` outputs valid JSON `{"additionalContext": "..."}` when run as SessionStart hook
- [ ] `docs/tags.md` renders as functional tag browser via MkDocs Material
- [ ] `docs/cli-reference.md` documents upgrade flags and has example output
- [ ] `upgrade.go` correctness: `NewRenderContext(cwd, ...)`, version backward-compat check, manifest written last
- [ ] TypeScript confidence for `package.json + devDep` returns 0.8 not 0.9

### P2 (should pass before org rollout)
- [ ] `upgrade --verbose` shows managed region diff
- [ ] All non-exist errors surface; only not-exist silently continues
- [ ] `promptStarterPack` reads stdin `y/N` or removes fake prompt
- [ ] `printNextSteps` called after `promptStarterPack`
- [ ] Template `missingkey=error` set; all templates parse clean
- [ ] `{{.Version}}` available as template variable
- [ ] `install-hooks.sh` merges into existing `settings.json` rather than skipping
- [ ] `first-run-briefing.md.tmpl` rendered into `.claude/first-run-briefing.md` by `init`
- [ ] `install-hooks.js` does not break on ESM projects
- [ ] `docs.yml` uses `pip install -r requirements.txt`
- [ ] Community content in MkDocs nav
- [ ] `docs/index.md` links all 13 docs
- [ ] Philosophy, getting-started, cursor-migration gaps addressed
- [ ] `for-engineering-managers.md` explicitly addresses support-without-mandating and has level-specific career ladder
- [ ] CONTRIBUTING.md has external tool path
- [ ] CI skips `_template.md` files in frontmatter validation

### P3 (polish)
- [ ] ML stack has ≥3 detector tests
- [ ] `.nvmrc`-only test added
- [ ] tsconfig.json confidence asserted `== 1.0`
- [ ] OpManaged and OpInject edge-case tests added
- [ ] `cmd` package has at least basic integration tests
- [ ] `logf` is used for verbose logging or removed
- [ ] `capitalize("ml")` returns `"ML"`
- [ ] All 9 docs polish items applied
- [ ] All 6 template/CI polish items applied

---

## Dependency Order

```
Phase 1 (Go CLI) → all other phases can run in parallel after
Phase 2 (templates) → depends on Phase 1 for .Version rename
Phase 3 (docs) → independent
Phase 4 (CI/Contributing) → Task 4.1 mkdocs nav depends on knowing docs_dir
Phase 5 (polish) → depends on Phase 1 for missingkey=error (tests must pass)
```

Recommended execution:
1. Phase 1 (Tasks 1.1–1.5) — Go fixes
2. Phase 2 (Tasks 2.1–2.3) — Template fixes
3. Phase 3 (Tasks 3.1–3.5) + Phase 4 (Tasks 4.1–4.2) in parallel
4. Phase 5 (Tasks 5.1–5.4) — Polish

---

## Sources & References

- Review todos: `todos/013-pending-p1-*.md` through `todos/032-pending-p3-*.md`
- Previous review plan: `docs/plans/2026-04-02-feat-remediate-review-gaps-plan.md`
- Go template docs: `text/template` package, `Option("missingkey=error")`
- MkDocs Material tags page: `<!-- material/tags -->` marker
- Claude Code hook protocol: SessionStart hook must output `{"additionalContext": "..."}` JSON
