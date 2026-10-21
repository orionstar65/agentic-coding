# agentic-coding — Overview

## Purpose

`pryoninc/agentic-coding` is Pryon's internal onboarding hub and tooling for the practice of "agentic coding" — directing AI agents (Claude Code) to implement software while engineers focus on architecture, specification, and review. It is **not** a Pryon platform runtime service; it is a developer-enablement repo that ships two things:

1. A **Go CLI** (`agentic-coding init` / `agentic-coding upgrade`) that bootstraps any repo for agentic coding — detects the tech stack, scaffolds `CLAUDE.md` / `AI_GUIDELINES.md`, installs pre-commit hooks, and adds slash commands.
2. An **MkDocs documentation site** plus a **community knowledge base** (tips, gotchas, guides, setups, resources) of hard-won practices contributed by Pryon engineers.

It is the low-friction on-ramp; proven content "graduates" to the sibling repo `pryoninc/claude-shared` (the vetted plugin marketplace and org-wide CLAUDE.md baseline).

## Tech Stack

- **Go ≥ 1.21** — CLI. Single dependency: `github.com/spf13/cobra` v1.8.0 (command framework). Templates embedded via `//go:embed` (`embed.FS`), rendered with the stdlib `text/template` (`missingkey=error`).
- **Python 3.11** — CI validation scripts (`scripts/*.py`), require `pyyaml`. A local `.venv/` is used for running validators.
- **MkDocs Material** (`mkdocs-material>=9.5`) + `mkdocs-git-revision-date-localized-plugin>=1.2` — documentation site, config at `.mkdocs/mkdocs.yml` with `docs_dir: ..` (repo root is the docs source).
- **Node 20 / markdownlint-cli2** — markdown linting in CI.
- **GoReleaser** — cross-platform binary builds (linux/darwin/windows × amd64/arm64).
- **Bitbucket Pipelines** — CI/CD (`bitbucket-pipelines.yml`).

## Architecture & Key Components

### Go CLI (`cli/`)

- **Entrypoint:** `cli/cmd/agentic-coding/main.go` — embeds the `templates/` tree (`//go:embed templates`), wires the template FS into the command layer (`cmd.SetTemplateFS`), and calls `cmd.Execute(version)`. `version` is injected at build time via `-X main.version=`.
- **`cli/cmd/`** — Cobra commands: `root.go` (root command, registers subcommands), `init.go` (`agentic-coding init` — scaffold), `upgrade.go` (`agentic-coding upgrade` — refresh managed files). Tested in `init_test.go`.
- **`cli/detector/`** — Stack detection with confidence scoring. `signals.go` defines weighted signals and `MinConfidence = 0.7` (stacks below this are not reported); `detector.go` is the detection engine. Designed to handle polyglot repos correctly (e.g. a `package.json` with no TypeScript + a `go.mod` must not score as TypeScript).
- **`cli/renderer/`** — Template rendering and file operations (`renderer.go`, `operations.go`). Three operation modes, by design:
  - `OpCreate` — write only if file absent (user-owned files: CLAUDE.md, AI_GUIDELINES.md).
  - `OpInject` — sentinel-based idempotent append (additive, e.g. `.gitignore` entries).
  - `OpManaged` — replace content between `BEGIN`/`END` markers (CLI-owned, upgrade-safe sections).
  - **Idempotency is a hard requirement:** running `init` twice produces no second-pass changes.
- **`cli/cmd/agentic-coding/templates/`** — embedded template sets: `base/` plus per-stack `go/`, `python/`, `typescript/`, `terraform/`, `ml/`. `base/` includes `CLAUDE.md.tmpl`, `AI_GUIDELINES.md.tmpl`, `onboard.md.tmpl`, `sync-docs.md.tmpl`, `first-run.sh.tmpl`, `first-run-briefing.md.tmpl`, `install-hooks.sh.tmpl`, `gitignore-append.tmpl`. The `RenderContext` carries `Version`, `CLIVersion`, `Stacks`, `MonoRepo`, `ProjectName`, `Date`. (User-facing version strings use `{{.Version}}`.)

### Documentation & content

- **`docs/`** — published MkDocs content only (philosophy, getting-started, cursor-migration, cli-reference, FAQ, anti-patterns, security-posture, for-engineering-managers, graduation-criteria, etc.). Deployed on merge to `main`.
- **`community/`** — engineer-contributed content by type: `tips/`, `gotchas/`, `guides/`, `setups/`, `resources/`, each often sub-foldered by stack (`general/`, `typescript/`, `python/`, `go/`, `terraform/`, `ml/`). Each file requires frontmatter (`title`, `author`, `date`, `content_type`, `maturity`, `tags`) and follows a maturity lifecycle: draft → reviewed → proven → graduated → archived. `_template.md` files annotate the required shape per type.
- **`dev-docs/`** — committed-but-unpublished AI/development process artifacts: `design.md` (authoritative design decisions), `plans/`, `brainstorms/`, a tech-talk doc. Compound-Engineering command output goes here, never to `docs/`.
- **`schemas/`** — `content-schema.json` (community frontmatter) and `.agentic-coding-manifest.json` (schema for the `.agentic-coding.json` manifest the CLI writes into each bootstrapped repo, recording `version`, `initialized`, `stacks`, `files_created`, `cli_version`).
- **`scripts/`** — CI validators: `validate-frontmatter.py`, `validate-content.py`, `check-links.sh`, `generate-toc.py`.

## Directory Guide

| Path | Role |
|---|---|
| `cli/` | Go CLI source (Cobra cmds, detector, renderer, embedded templates) |
| `cli/cmd/agentic-coding/` | `main.go` entrypoint + `templates/` (embedded) |
| `docs/` | Published MkDocs documentation site source |
| `community/` | Tips / gotchas / guides / setups / resources (frontmatter-gated) |
| `dev-docs/` | Design doc, plans, brainstorms (committed, not published) |
| `schemas/` | JSON schemas for manifest + community content |
| `scripts/` | Python/bash CI validation scripts |
| `.mkdocs/` | MkDocs Material config (`mkdocs.yml`, `docs_dir: ..`) |
| `serve-docs.sh` | Local docs server (deps auto-install, serves `127.0.0.1:8042`) |
| `install.sh` | Installer script |
| `bitbucket-pipelines.yml` | CI/CD definition |
| `.goreleaser.yml`, `cli/.goreleaser.yml` | Cross-platform binary build config |

## Relationships & Dependencies

This repo is **standalone developer tooling**; it does not import or call any other Pryon runtime service, genproto, or schema repo. Relationships are organizational and consumer-side:

- **Sibling repo `pryoninc/claude-shared`** (explicit, README + CLAUDE.md): the vetted plugin marketplace and org-wide CLAUDE.md baseline. Community content here graduates to `claude-shared` via a promotion proposal. This repo is the on-ramp; `claude-shared` is the packaged/proven layer.
- **Consumed by every other Pryon repo (downstream):** engineers run `agentic-coding init` inside repos like `connectors`, `schemas`, `pryonapis`, `symphony`, `ml-serving`, `terraform-pryon-infra`, etc., to scaffold their `CLAUDE.md`, hooks, and slash commands. The connectors monorepo's own `scripts/bootstrap-claude.sh` plays the analogous role there; this CLI is the generalized, stack-aware version. (Inferred from the cross-repo bootstrap pattern; the CLI itself is repo-agnostic by design.)
- **External systems:**
  - **Bitbucket** (`bitbucket.org/pryoninc`) — source host, CI (Pipelines), and binary distribution channel (Bitbucket Downloads API). Module path is `bitbucket.org/pryoninc/agentic-coding/cli`; install requires `GOPRIVATE=bitbucket.org/pryoninc`.
  - **Cloudflare Pages** — *intended* docs hosting, currently **disabled** in the pipeline (commented out, pending Cloudflare Access / Zero Trust for internal-only restriction).
  - **Slack** `#agentic-coding` — support/contact channel (README).
- **Go dependency:** `spf13/cobra` only (plus its indirect `pflag`, `mousetrap`). No Pryon-internal Go deps.

## Build / Run / Test

CLI (from `cli/`):

```bash
go build ./cli/...        # or: cd cli && go build ./...
go test ./cli/...         # or: cd cli && go test ./...
cd cli && go vet ./...
```

Install (as an end user):

```bash
GOPRIVATE=bitbucket.org/pryoninc \
  go install bitbucket.org/pryoninc/agentic-coding/cli/cmd/agentic-coding@latest
```

Use:

```bash
cd your-repo
agentic-coding init       # detect stack, scaffold CLAUDE.md/AI_GUIDELINES.md, hooks, slash commands
agentic-coding upgrade    # refresh CLI-managed (OpManaged) sections to latest templates
```

Docs site locally:

```bash
./serve-docs.sh           # auto-installs deps, opens http://127.0.0.1:8042
```

Community content validation (before committing a new community file):

```bash
.venv/bin/python scripts/validate-frontmatter.py <file.md>
.venv/bin/python scripts/validate-content.py <file.md>
bash scripts/check-links.sh --local-only
```

## Deployment

- **CI/CD:** `bitbucket-pipelines.yml`. PR steps: validate-frontmatter, validate-content, lint-markdown (markdownlint-cli2), check-links, validate-schemas, build/test/vet Go CLI (golang:1.21), build MkDocs site.
- **CLI distribution:** GoReleaser builds cross-platform binaries (linux/darwin/windows, amd64/arm64, `CGO_ENABLED=0`); GitHub Releases is **skipped** — binaries are uploaded to **Bitbucket Downloads** via the Bitbucket API in the release pipeline. (Homebrew tap distribution is noted as future work in `dev-docs/brainstorms/2026-04-08-cli-distribution-brainstorm.md`.)
- **Docs deployment:** on merge to `main`, intended for Cloudflare Pages but currently **disabled** pending Cloudflare Access setup (see commented block in the pipeline).

## Notes & Gotchas

- **Private module:** installing/building requires `GOPRIVATE=bitbucket.org/pryoninc` and git access to the Bitbucket workspace.
- **Embedded templates:** templates ship inside the binary via `//go:embed templates` from `cli/cmd/agentic-coding/`; editing a template requires a rebuild.
- **Idempotency is enforced by design** — never use `OpCreate` for content that must survive `upgrade`; use `OpManaged` (BEGIN/END markers).
- **Detector tuning is locked:** `MinConfidence = 0.7` and signal weights in `cli/detector/signals.go` are spec-defined; changing them affects polyglot detection (see `dev-docs/design.md`).
- **`docs/` vs `dev-docs/`:** `docs/` is *exclusively* published MkDocs content; AI planning artifacts/brainstorms/plans go in `dev-docs/`. Paths `docs/brainstorms/` and `docs/plans/` must not exist.
- **MkDocs quirk:** `docs_dir: ..` (repo root is the docs source); nav is explicit in `.mkdocs/mkdocs.yml`.
- **CI frontmatter vocabulary is strict** — `content_type` ∈ {tip, gotcha, guide, setup, resource}; `maturity` ∈ {draft, reviewed, proven, graduated, archived}; `tags` ∈ {General, TypeScript, Python, Go, Terraform, ML}. New submissions must be `maturity: draft`.
- **Markdown lint traps:** MD032 (blank line around lists) and MD034 (no bare URLs — wrap in `<...>` or `[text](url)`). `check-links.sh` matches `[text](url)` even inside code fences, so avoid placeholder hrefs like `(url)`.
- **Commit style:** Conventional Commits (`feat:`, `fix:`, `docs:`, `refactor:`, `test:`), **no `Co-Authored-By` trailers** (company-repo policy).
- **Two `.goreleaser.yml` files exist:** the root one is a copy; `cli/.goreleaser.yml` is the authoritative one run with `workdir: cli`.
