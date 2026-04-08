# Design Document: pryonai/agentic-coding

A letter to the next maintainer — human or AI. This captures the decisions, constraints, and reasoning behind this repo that aren't derivable from reading the code or docs alone.

If you're an AI agent working in this repo: read this before making structural changes, adding new content types, or modifying the CLI. Rules are in CLAUDE.md; the "why" is here.

---

## What this repo is and isn't

**Is:** The low-friction on-ramp and community knowledge base for Pryon's agentic coding initiative. Two audiences:

1. Engineers who want to make their repo AI-ready with one command (`agentic-coding init`)
2. Practitioners who want to share discoveries without the overhead of packaging formal plugins

**Is not:** A plugin marketplace (that's `pryonai/claude-shared`). A place for Pryon product-specific configs. A general AI/ML documentation site.

**The graduation model:** Community content starts here as `draft`. When validated across 3+ repos by 2+ people, it graduates to `pryonai/claude-shared` via a promotion proposal. This separation is deliberate — it keeps the barrier to contribution low while maintaining quality signals for shared infrastructure.

---

## Key decisions with rationale

### Go binary for the CLI (not bash)

A curl-pipe-bash installer that then runs more bash has portability problems: shebang differences, array syntax inconsistencies between bash versions, PATH issues on Windows via WSL. Go compiles to a universal static binary. Claude Code writes the Go; GoReleaser handles cross-compilation. The tradeoff is build complexity, which GoReleaser abstracts.

Why not Python: requires Python to be installed and version-compatible. Why not Node: same problem. The target is "runs on any developer machine without prerequisites" — Go is the only reasonable answer.

### Cursor migration is best-effort (not automated)

`.cursorrules` files are free-form text with no schema. Automated conversion would require parsing natural language rules and mapping them to CLAUDE.md structure — that's fragile and unpredictable. The CLI detects `.cursorrules`, prints a migration message, and links to `docs/cursor-migration.md`. Guided human migration produces better results than an automated one that silently drops nuance.

### All four stack templates in v1.0 (TS/Python/Go/Terraform)

The temptation to defer "lower-priority" stacks until v1.x was explicitly rejected. A repo that bootstraps TypeScript well but leaves Python engineers without guidance creates first-class and second-class participants. All four stacks ship together. ML was added as a fifth stack based on Pryon's needs.

### Maturity labels are exactly five values

`draft → reviewed → proven → graduated → archived`. No additions without a schema change, a CI update, and a discussion. The labels exist to set reader expectations, not to track workflow state. Five labels covers the full lifecycle. More labels add cognitive load without adding signal.

### Community content graduation requires a promotion proposal

Do not shortcut this by adding unvetted content to `pryonai/claude-shared`. The graduation path exists because something that works in one repo may not work in others, and `claude-shared` content is presented as validated. The proposal process (`github.com/pryonai/claude-shared` → promotion-proposal.yml) ensures a champion has done the cross-repo validation.

---

## Voice and editorial standard

The rules and examples are in `CLAUDE.md` (Voice and editorial standard section). Agents must follow those rules.

**Why this voice:** The research foundation (METR, Bain, Anthropic internal) contains both favorable and unflattering findings about AI-assisted development. A voice that cherry-picks only the favorable findings would undermine the repo's credibility and misrepresent the evidence base. Intellectual honesty is the policy, not just the preference.

For a worked example of the right voice applied to a real gotcha, see `community/gotchas/general/stale-documentation-compounds.md`.

---

## CLI architectural specification

For the full spec, the master prompt is at `.claude/master-prompt-agentic-coding.md` (not committed; accessible to the original author). This section captures the non-obvious constraints.

### Signal confidence scoring

Every stack detection signal has a confidence weight. Signals combine:

| Stack | Signal | Confidence |
|---|---|---|
| TypeScript | `tsconfig.json` | 1.0 |
| TypeScript | `package.json` + `typescript` in deps | 0.8 |
| TypeScript | `.nvmrc` | 0.3 |
| Python | `pyproject.toml` or `setup.py` | 1.0 |
| Python | `requirements.txt` or `Pipfile` | 0.8 |
| Go | `go.mod` | 1.0 |
| Go | `go.sum` | 0.8 |
| Terraform | `*.tf` files | 1.0 |
| Terraform | `.terraform.lock.hcl` | 0.8 |
| ML | `*.ipynb` notebooks | 1.0 |
| ML | `requirements.txt` with torch/tensorflow/pandas | 0.8 |

`MinConfidence = 0.7`. All stacks above threshold are reported, sorted descending. A monorepo may have multiple stacks above threshold — that's expected and correct.

**Do not change weights without testing polyglot detection.** A repo with `package.json` (no TypeScript) + `go.mod` is a JS+Go polyglot, not a TypeScript repo.

### File operation decision tree

- User will customize this file after init → `OpCreate` (write once, never overwrite)
- CLI owns this section, must survive upgrade → `OpManaged` (BEGIN/END markers)
- File needs additive entries (not replacement) → `OpInject` (sentinel-based, idempotent)

Files managed by `OpManaged`: `install-hooks.sh` (the managed section between markers). Files managed by `OpCreate`: `CLAUDE.md`, `AI_GUIDELINES.md`, slash command templates. Files managed by `OpInject`: `.gitignore` entries.

### Idempotency test pattern

Every new file operation needs a test that runs `init` twice and asserts no diff:

```go
// In renderer_test.go
func TestOpCreate_Idempotent(t *testing.T) {
    dir := t.TempDir()
    // First run
    require.NoError(t, r.ExecuteAll(ops, dir))
    contents1, _ := os.ReadFile(filepath.Join(dir, "target.md"))
    // Second run
    require.NoError(t, r.ExecuteAll(ops, dir))
    contents2, _ := os.ReadFile(filepath.Join(dir, "target.md"))
    require.Equal(t, contents1, contents2)
}
```

### `.agentic-coding.json` manifest schema

Written to the project root by `agentic-coding init`. Authoritative schema:

| Field | Type | Description |
|---|---|---|
| `version` | string | Manifest schema version (e.g., `"1"`) |
| `initialized` | string | ISO 8601 timestamp of first `init` run |
| `stacks` | string[] | Detected stack names (e.g., `["go", "typescript"]`) |
| `files_created` | string[] | Paths of files created or managed by the CLI |
| `cli_version` | string | Version of `agentic-coding` that wrote this manifest |

Source: `.claude/report-bootstrap-contributions.md` + `.claude/master-prompt-agentic-coding.md`. Do not extend the manifest schema without updating `schemas/.agentic-coding-manifest.json`.

---

## Community content quality bar

### Gotchas

**Good gotcha:** Real failure → specific observable behavior → named mechanism → imperative rule specific enough for CLAUDE.md.

Example of the right level of specificity: `community/gotchas/general/stale-documentation-compounds.md`. Read it before deciding whether your gotcha meets the bar.

**Bad gotcha:** "Claude sometimes gets confused about X." That's an observation. The mechanism is missing (why does it produce this output?). The rule is missing (what should Claude do instead?).

**The rule test:** Take the "Rule" section and paste it into a CLAUDE.md. Would it change Claude's behavior on the next session? If not, the rule isn't specific enough.

### Tips

**Good tip:** Actionable behavior change + at least one concrete example. A before/after, a command to run, a prompt pattern that works.

**Bad tip:** "Give Claude more context." True but not actionable. More context how? What kind? What does it change?

**The test:** Could an engineer implement this tip in 5 minutes from what you've written, without having to make any interpretive decisions?

### Guides

**Hard requirement:** The author must have run the described workflow. Not "I think this would work" — "I did this on [repo type] and here's what happened, including the parts that didn't go as expected."

Guides submitted without practitioner experience should have `maturity: draft` and a note in the PR that it needs real-world testing before advancement.

---

## Research foundation

This repo was built from several research sessions. The reports are not committed (they're in `.claude/`) but are listed here so future maintainers know what informed the design:

- **`report-paradigm-onboarding.md`** — paradigm messaging, first-contact experience, documentation culture shift, anti-patterns (mandate trap, champion burnout, two-speed org, metrics theater). Source for: philosophy.md, getting-started.md, FAQ, anti-patterns.md, demo-day-guide.md.
- **`report-bootstrap-contributions.md`** — bootstrap CLI spec, stack detection design, template architecture, contribution model, graduation path, MkDocs config. The primary technical reference.
- **`report-starter-pack.md`** — three-tier architecture, CE plugin evaluation ("Beliefs to let go"), Beads evaluation, Jira integration pattern. Source for: philosophy.md CE framing, Jira workflow guide.
- **`report-metrics.md`** — evidence base (METR, Bain, DORA, Anthropic internal), anti-metrics blacklist. Source for: research-and-evidence.md community resource.
- **`security-posture.md`** — threat model, hook patterns, MCP allowlist. Source for: hook templates, security tips.
- **`completeness-manifest.md`** — exhaustive AC-* checklist used during build. The original acceptance criteria for every file in this repo.
- **`connectors-reference-files/`** — the Connectors monorepo's AGENTIC_CODING.md, CLAUDE.md, install-hooks.js, first-run.sh, pre-commit-check.sh. Inspiration for the patterns this CLI generalizes. Do not port Connectors-specific content (SharePoint, UCP, GrantType) — only the architectural patterns.

---

## Knowledge not yet extracted

The following knowledge areas exist in `.claude/` but have not yet been committed as community content. They are listed here so future contributors can find the source material and create the appropriate docs/guides.

| Knowledge area | Source | Suggested destination |
|---|---|---|
| Weekly calibration ritual (20-min team review: 2 examples, 1 rule of thumb, document in team CLAUDE.md) | `.claude/report-paradigm-onboarding.md` | New `community/guides/` or `docs/for-engineering-managers.md` |
| BSWEN constraint model (shift from technical constraints to cognitive: "can I describe clearly? validate? manage direction?") | `.claude/report-paradigm-onboarding.md` | `docs/philosophy.md` or `docs/getting-started.md` |
| Five Levels maturity framework (Level 1 Tool user → Level 5 Paradigm multiplier, behavioral markers at each) | `.claude/report-metrics.md` | New `community/guides/` or `docs/getting-started.md` |
| Security incident response playbook (Immediate <1h, Short-term <24h, Post-incident <1w phases) | `.claire/security-posture.md` | New `community/tips/general/` or security guide |
| Three-tier architecture rationale (behavioral economics evidence for enforced vs. recommended vs. curated) | `.claude/report-starter-pack.md` | `dev-docs/design.md` (expand starter pack section) or community resource |
| Plugin vetting process (SHA pinning, quarterly re-review, vetting record YAML format) | `.claude/security-posture.md` | `claude-shared` CONTRIBUTING.md; existence note here or in `docs/security-posture.md` |
| Metrics collection implementation (Apache DevLake, GitHub Actions DORA, OpenTelemetry, Prometheus) | `.claude/report-metrics.md` | New `community/guides/measuring-agentic-coding-impact.md` |
| Beads initialization pattern (bead creation, parent/child structure, AC-* ID tracking) | `.claude/master-prompt-agentic-coding.md` | `dev-docs/` onboarding note |
