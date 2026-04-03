# CLAUDE.md

This repo ships a Go CLI (`agentic-coding init` / `agentic-coding upgrade`) and an MkDocs documentation site used as Pryon's internal guide to agentic coding practices.

## Project structure

- `cli/` — Go source for the `agentic-coding` CLI (Cobra commands, templates, detector, renderer)
- `docs/` — MkDocs source files for the published documentation site
- `community/` — Community-contributed tips, gotchas, guides, setups, and resources
- `dev-docs/` — AI/development planning artifacts (brainstorms, plans) — committed, not published
- `todos/` — Compound Engineering review todo files — committed, not published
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

MkDocs Material with `docs_dir: .` (whole repo is docs source; nav is explicit in `mkdocs.yml`). Community contributions require frontmatter: `title`, `author`, `date`, `content_type`, `maturity`, `tags`. Use the template at `community/*/` subdirectories for the correct format.

The CI validation script (`scripts/validate-frontmatter.py`) runs on every PR and will fail if frontmatter is missing or `maturity` is not one of: `draft`, `reviewed`, `proven`, `graduated`, `archived`.

## Commit style

Conventional commits (`feat:`, `fix:`, `docs:`, `refactor:`, `test:`). No Co-Authored-By trailers.
