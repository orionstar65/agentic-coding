---
status: complete
priority: p2
issue_id: "035"
tags:
  - code-review
  - documentation
  - quality
dependencies: []
---

# 10 content gaps: knowledge from .claude/ not yet in committed agent docs

## Problem Statement

The content completeness audit compared all `.claude/` source files against the committed `CLAUDE.md` and `dev-docs/design.md`. Ten specific knowledge areas exist in `.claude/` that would help contributing AI agents make correct decisions, but are not captured in any committed artifact an agent would encounter.

These are not edge cases — they cover coaching patterns, evidence base decisions, manifest schema extensions, and security posture details that future contributors (human and AI) will need when expanding this repo.

## Findings

Source: Content Completeness Agent, full audit against `.claude/master-prompt-agentic-coding.md`, five report files, `security-posture.md`, `completeness-manifest.md`, and `connectors-reference-files/`.

### Gap 1 — Weekly calibration ritual (report-paradigm-onboarding.md)
**"Introduce weekly 20-minute calibration rituals per team: review 2 Claude Code examples from the past week, agree on 1 rule of thumb, document it in team's CLAUDE.md."**
Impact: An agent adding team-coaching content would miss this proven Microsoft Copilot playbook pattern.
Destination: `docs/for-engineering-managers.md` or a new `community/guides/` entry.

### Gap 2 — BSWEN constraint model (report-paradigm-onboarding.md)
**"New constraints are: 'can I describe this clearly?', 'can I validate the output?', 'can I manage the direction?'"** — the shift from technical constraints to cognitive ones.
Impact: An agent writing philosophy content would miss this core framing.
Destination: `docs/philosophy.md` or `docs/getting-started.md`.

### Gap 3 — Monorepo polyglot detection nuance (master-prompt)
**"A monorepo may have multiple stacks above threshold — that's expected and correct."**
Impact: An agent modifying confidence thresholds might "fix" polyglot behavior thinking it's a bug.
Destination: `CLAUDE.md` CLI architectural constraints section (one sentence).

### Gap 4 — Five Levels maturity framework (report-metrics.md)
Level 1 Tool user → Level 5 Paradigm multiplier, with specific behavioral markers at each level.
Impact: An agent adding self-assessment or progression guide content has no reference for this framework.
Destination: New `community/guides/` or `docs/getting-started.md`.

### Gap 5 — Security incident response playbook (security-posture.md)
Three-phase response: Immediate (<1h), Short-term (<24h), Post-incident (<1w) with Slack notification and credential rotation guidance.
Impact: An agent adding security-related tips or guides has no reference for this established procedure.
Destination: `community/tips/general/` or reference in a security-related guide.

### Gap 6 — Three-tier architecture rationale (report-starter-pack.md)
Evidence base for why baseline plugins are enforced vs. recommended vs. curated: behavioral economics (proactively disclosing defaults tripled compliance), Netflix "paved road," Spotify golden paths.
Impact: An agent restructuring the starter pack tiers would lack the evidence for the current tier decisions.
Destination: `dev-docs/design.md` or `community/resources/`.

### Gap 7 — Plugin vetting process (security-posture.md)
Formal external plugin vetting workflow: SHA pinning, quarterly re-review, vetting record YAML format. Architecture-critical for `claude-shared` contributions.
Impact: An agent proposing external plugins lacks the vetting process entirely.
Destination: The vetting YAML format and process belong in `claude-shared`'s CONTRIBUTING.md (out of scope here) but the existence and reference should be in `docs/security-posture.md` or a community guide.

### Gap 8 — Metrics collection implementation (report-metrics.md)
Apache DevLake setup, GitHub Actions for DORA metrics, survey architecture, OpenTelemetry export, Prometheus, DevLake Docker Compose commands.
Impact: An agent adding measurement infrastructure content has no reference architecture.
Destination: New `community/guides/measuring-agentic-coding-impact.md`.

### Gap 9 — `.agentic-coding.json` manifest schema (report-bootstrap-contributions.md + master-prompt)
The full schema: `version`, `initialized` (ISO timestamp), `stacks` (array), `files_created` (array), `cli_version`. Not documented outside the CLI source.
Impact: An agent extending the manifest format in future CLI versions has no authoritative schema reference.
Destination: `dev-docs/design.md` CLI spec section, or `schemas/.agentic-coding-manifest.json` with a doc reference.

### Gap 10 — Beads initialization pattern (master-prompt)
The exact bead creation pattern and parent/child structure for tracking progress using AC-* IDs. Only in the master prompt.
Impact: A future contributor maintaining the task list has no guidance on the Beads setup pattern.
Destination: `dev-docs/design.md` or a dev-docs onboarding note.

## Proposed Solutions

### Option A — Prioritized batch: extract only agent-critical gaps now (Recommended)
Address Gaps 3, 9 (CLI constraints — directly affects agent behavior in this repo) and Gap 1, 2 (community content agents would add). Defer Gaps 4–8, 10 as future community contributions.
- **Pros:** Focused, manageable, highest ROI
- **Cons:** Some knowledge remains unextracted
- **Effort:** Medium

### Option B — Full extraction: all 10 gaps into committed docs
Create entries for each gap in the appropriate destination file.
- **Pros:** Complete knowledge transfer
- **Cons:** Large effort; some items (Gap 8, Metrics implementation) require substantial research to adapt correctly
- **Effort:** Large

### Option C — Create a `dev-docs/knowledge-gaps.md` tracking doc
Document what remains in `.claude/` with exact file/section references so a future contributor can find and extract them.
- **Pros:** Minimal effort, transparent about what's unextracted
- **Cons:** Requires ongoing maintenance; does not actually solve the problem
- **Effort:** Small

## Recommended Action

Option A for immediate gaps (3, 9 → CLAUDE.md/design.md), then assess remaining 8 gaps as community content candidates.

## Technical Details

- **Source files:** `.claude/report-paradigm-onboarding.md`, `.claude/report-starter-pack.md`, `.claude/report-metrics.md`, `.claude/security-posture.md`, `.claude/completeness-manifest.md`, `.claude/master-prompt-agentic-coding.md`
- **Gap 3 (polyglot nuance):** One sentence in CLAUDE.md's CLI architectural constraints section
- **Gap 9 (manifest schema):** Add schema table to `dev-docs/design.md` CLI spec section

## Acceptance Criteria

- [ ] Gap 3 (polyglot detection nuance) added to CLAUDE.md CLI architectural constraints
- [ ] Gap 9 (.agentic-coding.json manifest schema) added to dev-docs/design.md or schemas/
- [ ] For gaps 1, 2, 4–8, 10: each is either extracted into a committed doc OR noted in dev-docs/design.md with the exact .claude/ file and section reference so a future contributor can find and extract it

## Work Log

- 2026-04-03: Created from content completeness audit on contributor alignment commit (5d7ff4b)
