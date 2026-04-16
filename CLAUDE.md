# CLAUDE.md

This repo ships a Go CLI (`agentic-coding init` / `agentic-coding upgrade`) and an MkDocs documentation site used as Pryon's internal guide to agentic coding practices.

> **Before making structural changes** (reorganizing directories, adding content types, changing `community/` structure, modifying the CLI spec): read `dev-docs/design.md` first.

## Project structure

- `cli/` — Go source for the `agentic-coding` CLI (Cobra commands, templates, detector, renderer)
- `docs/` — MkDocs source files for the published documentation site
- `community/` — Community-contributed tips, gotchas, guides, setups, and resources
- `dev-docs/` — AI/development planning artifacts (brainstorms, plans) — committed, not published
- `scripts/` — CI utility scripts

## Go CLI

Build: `go build ./cli/...`. Test: `go test ./cli/...`.

Key packages:

- `cli/cmd/` — Cobra commands (`init.go`, `upgrade.go`)
- `cli/detector/` — Stack detection with confidence scoring (MinConfidence = 0.7)
- `cli/renderer/` — Template rendering: OpCreate, OpInject (sentinel), OpManaged (BEGIN/END markers)
- `cli/templates/` — Embedded templates (base, go, python, typescript, ml)

Templates use `text/template` with `missingkey=error`. The `RenderContext` struct carries `Version`, `CLIVersion`, `Stacks`, `MonoRepo`, `ProjectName`, `Date`.

## AI planning artifacts — docs/ vs dev-docs/

**`docs/` is exclusively for published MkDocs content** (deployed to GitHub Pages on every merge to `main`). Never write AI planning artifacts, brainstorms, or session notes there.

**`dev-docs/` is for AI/development process artifacts** — brainstorms, plans, RFCs, retrospectives.

When using Compound Engineering commands (`/ce:brainstorm`, `/ce:plan`, `/ce:work`):

- Write brainstorms to `dev-docs/brainstorms/YYYY-MM-DD-<topic>-brainstorm.md`
- Write plans to `dev-docs/plans/YYYY-MM-DD-<type>-<name>-plan.md`
- Create `dev-docs/brainstorms/` or `dev-docs/plans/` if they don't exist
- **Never write to `docs/brainstorms/` or `docs/plans/`** — those paths must not exist

## Documentation site

MkDocs Material with config at `.mkdocs/mkdocs.yml` and `docs_dir: ..` (repo root is docs source; nav is explicit in the config). Run locally with `./serve-docs.sh` (installs deps on first run, serves at <http://127.0.0.1:8042>, opens browser automatically). Community contributions require frontmatter: `title`, `author`, `date`, `content_type`, `maturity`, `tags`. Use the template at `community/*/` subdirectories for the correct format.

The CI validation script (`scripts/validate-frontmatter.py`) runs on every PR and will fail if frontmatter is missing or any field uses a value outside the allowed vocabulary:

| Field | Allowed values |
|---|---|
| `content_type` | `tip`, `gotcha`, `guide`, `setup`, `resource` |
| `maturity` | `draft`, `reviewed`, `proven`, `graduated`, `archived` |
| `tags` | `General`, `TypeScript`, `Python`, `Go`, `Terraform`, `ML` |

New submissions must use `maturity: draft`. Advancing maturity requires a reviewer to update the file.

**Before writing any new community file**, read an existing passing file of the same type (e.g. `community/gotchas/general/stale-documentation-compounds.md` for gotchas) and run all three validators locally before committing:

```bash
.venv/bin/python scripts/validate-frontmatter.py <your-file.md>
.venv/bin/python scripts/validate-content.py <your-file.md>
bash scripts/check-links.sh --local-only
```

`check-links.sh` uses a naive regex that matches `[text](url)` patterns even inside fenced code blocks. Avoid placeholder hrefs like `(url)` or `(path)` in examples — use a real URL (`https://example.com`) or backtick the entire link syntax.

**Markdown linting** (`markdownlint-cli2`) also runs on every PR. Two rules trip contributors most often:

- **MD032** — always add a blank line before and after every list, including when the list immediately follows a bold label or colon-terminated phrase.
- **MD034** — never write bare URLs in prose. Wrap them in angle brackets (`<https://...>`) or use `[text](url)` form.

## Voice and editorial standard

All prose in this repo — `docs/`, community content, PR descriptions — must be:

- **Direct:** lead with the point, not the context. Cut filler.
- **Intellectually honest:** cite limitations alongside benefits. The METR study finding (AI can slow experienced developers on unfamiliar tasks) belongs in the docs as much as the Bain study findings.
- **Not corporate:** no "leverage", no "synergy", no "game-changing". Write the way a respected senior engineer talks.
- **Not hype:** earned confidence only. "This works because [specific reason]" — not "This powerful technique unlocks AI's full potential."

Anti-patterns:

- ❌ "Claude Code supercharges your productivity"
- ❌ "This powerful technique unlocks the full potential of AI-assisted development"
- ✅ "The correction loop compounds: three minutes of documentation prevents re-explanation in every future session."
- ✅ "The METR study found AI tools can slow experienced developers on unfamiliar tasks. That finding is part of the evidence base, not a footnote."

For the right voice applied to a real gotcha, see `community/gotchas/general/stale-documentation-compounds.md`.

## CLI architectural constraints

These decisions are settled. Do not change them without opening a discussion:

**Confidence thresholds (`cli/detector/signals.go`):**

- `MinConfidence = 0.7` — stacks below this are not reported. Do not lower without understanding polyglot detection.
- Signal weights are spec-defined. Do not change a weight without understanding combinatorial effects on polyglot repos (e.g., `package.json` with no TypeScript + `go.mod` must not score as TypeScript). Full weight table: see `dev-docs/design.md`.

**File operations (`cli/renderer/renderer.go`):**

- `OpCreate` — write only if file is absent. For user-owned files (CLAUDE.md, AI_GUIDELINES.md).
- `OpInject` — sentinel-based append, idempotent. For additive changes (.gitignore entries).
- `OpManaged` — replace content between `BEGIN/END` markers. For CLI-owned sections that must be upgradeable.
- Never use `OpCreate` for content that should survive `agentic-coding upgrade` — that's `OpManaged`.

**Idempotency is a hard requirement.** Running `agentic-coding init` twice must produce no changes the second time. Every new file operation must be verified for idempotency.

**Template variables:** Use `{{.Version}}` (not `{{.CLIVersion}}`) for user-facing version strings in templates.

## Scope: this repo vs. claude-shared

**This repo** (`pryoninc/agentic-coding`): the low-friction on-ramp and community knowledge base. Content must be earned from real experience on real codebases.

**`pryoninc/claude-shared`**: the structured plugin marketplace — packaged plugins, integrations, configurations. Content graduates from here to claude-shared when proven across 3+ repos.

**What does NOT belong here:**

- Pryon product-specific configurations (goes in the product repo's own CLAUDE.md)
- Hypothetical gotchas ("what if you ran X") — gotchas must come from real failures
- Content that only applies to one repo or one engineer's environment
- Plugins or packaged integrations (goes in claude-shared)

When in doubt: if the content would help any Pryon engineer on any codebase, it belongs here.

## Key decisions — Do Not Revisit

| Decision | Rationale |
|---|---|
| Go binary for the CLI, not bash | Universal binary; bash has portability edge cases across macOS/Linux/Windows |
| Cursor migration is best-effort | Detect `.cursorrules`, print guidance, link to docs. Automatic conversion is brittle. |
| All four stack templates (TS/Python/Go/Terraform) in v1.0 | Committed scope. ML was added later and is also included. |
| Maturity labels: draft / reviewed / proven / graduated / archived | Enforced by CI schema. Adding labels requires a schema change and discussion. |
| Content types: tip / gotcha / guide / setup / resource | Enforced by CI (`validate-frontmatter.py`). Adding a type requires schema change, CI update, and discussion. |
| Community content graduates to claude-shared via promotion proposal | Do not shortcut by adding content directly to claude-shared. |

For the "why not" reasoning behind each decision, see `dev-docs/design.md`.

## Community content quality bar

A good **gotcha** describes a real failure with a specific observable behavior, names the actual mechanism (not "Claude gets confused"), and provides a rule imperative enough to paste directly into CLAUDE.md.

A good **tip** describes an actionable behavior change and includes at least one concrete example: a command, a code snippet, or a before/after comparison. A tip without a concrete example is an observation.

A good **guide** describes a workflow the author has actually run, not a theoretical one. If you haven't done it, it's a draft that needs a practitioner to verify before `maturity` can advance beyond `draft`.

The CI validator (`scripts/validate-content.py`) enforces hard floors on these standards. See `community/*/` templates for annotated requirements with good/bad examples.

## Commit style

Conventional commits (`feat:`, `fix:`, `docs:`, `refactor:`, `test:`). No Co-Authored-By trailers.
