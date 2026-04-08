---
title: "feat: Contributor alignment — CLAUDE.md, design doc, richer templates, content validation"
type: feat
status: active
date: 2026-04-03
origin: dev-docs/brainstorms/2026-04-03-contributor-alignment-documentation-brainstorm.md
---

# Contributor Alignment: CLAUDE.md Enrichment, Design Doc, Richer Templates, Content Validation

## Overview

The repo was built using context stored in `.claude/` (master prompt, research reports) that will not be committed. Future contributors — human or AI agent — lack the voice standard, key architectural decisions, CLI constraints, and community quality bar that shaped this repo. This plan makes those implicit standards explicit through enriched documentation, annotated templates, and minimal CI enforcement.

The failure mode being prevented: an agent (or human) that follows the letter of CONTRIBUTING.md but violates the intent — producing gotchas that are vague observations, tips that lack concrete examples, or CLI changes that re-open settled decisions.

See brainstorm: `dev-docs/brainstorms/2026-04-03-contributor-alignment-documentation-brainstorm.md` for full rationale on approach selection and key decisions.

## Proposed Solution

Three layers working together (see brainstorm § "Why This Approach"):

1. **CLAUDE.md enrichment** — adds voice standard, CLI constraints, scope boundary, and key decisions as operational rules
2. **`dev-docs/design.md`** — captures the "why" behind the rules; the committed replacement for the untracked master prompt
3. **Richer `_template.md` files** — annotated with requirements and good/bad examples so contributors start close to correct by default
4. **`scripts/validate-content.py`** — hard floor on required sections and minimum content length; wired into CI

## Technical Considerations

- `scripts/validate-frontmatter.py` already skips `_template.md` files (line 100–103) — `validate-content.py` must do the same
- `validate-content.py` should call `validate-frontmatter.py`'s skip logic pattern exactly, not reimplement it
- CI currently has 6 jobs; adding a 7th (`validate-content`) keeps them parallel
- `community/setup/` and `community/resources/` content types are validated by CI but have no `_template.md` — this is a gap to fix in task 3
- `dev-docs/` is excluded from MkDocs by `exclude_docs` — design.md and this plan will not be published

## Acceptance Criteria

- [ ] CLAUDE.md contains: voice standard, CLI architectural constraints, scope boundary vs. `claude-shared`, and key decisions section
- [ ] `dev-docs/design.md` exists and covers: repo purpose/scope, key decisions with rationale, voice standard with anti-examples, CLI spec constraints, community quality bar, research foundation pointers
- [ ] All five `_template.md` files (gotchas, tips, guides, setups, resources) contain HTML comment requirements and at least one `<!-- Bad: ... / Good: ... -->` annotation for the most critical section
- [ ] `scripts/validate-content.py` exists and enforces: required sections per content type, minimum word count in critical sections for gotchas, at least one code block in tips
- [ ] `validate-content.py` skips `_template.md` files (same pattern as `validate-frontmatter.py`)
- [ ] `ci.yml` has a `validate-content` job that runs `validate-content.py community/**/*.md` on PRs and pushes to main
- [ ] All existing community content passes the new validator without modification (new rules must not retroactively break existing files)
- [ ] `go test ./cli/...` still passes (no CLI changes in this plan)

## Implementation Tasks

### Task 1 — Enrich CLAUDE.md

**File:** `CLAUDE.md`

Add four new sections after the existing "Documentation site" section:

#### Section: Voice and editorial standard

```markdown
## Voice and editorial standard

All prose in this repo — docs/, community/ content, PR descriptions — must be:
- **Direct**: lead with the point, not the context. Cut filler.
- **Intellectually honest**: cite limitations, not just benefits. The METR study finding (AI can slow experienced developers) belongs in the docs as much as the Bain study finding.
- **Not corporate**: no "leverage", no "synergy", no "best-in-class". Write the way a respected senior engineer talks, not the way a press release reads.
- **Not hype**: earned confidence only. "This approach works because [specific reason]" not "This is a game-changing paradigm shift."

This voice is intentional and derived from the original research foundation. Contributions that drift toward enthusiasm over evidence will be asked to revise.

Anti-patterns:
- ❌ "Claude Code supercharges your productivity"
- ❌ "This powerful technique unlocks the full potential of AI"
- ✅ "The correction loop compounds: three minutes of documentation prevents re-explanation in every future session."
- ✅ "The METR study found AI tools can slow experienced developers on unfamiliar tasks. That finding is part of the evidence base, not a footnote."
```

#### Section: CLI architectural constraints

```markdown
## CLI architectural constraints

These are settled decisions. Do not change them without opening a discussion:

**Confidence thresholds (signals.go):**
- `MinConfidence = 0.7` — stacks below this are not reported
- Signal weights are spec-defined: tsconfig.json=1.0, package.json+typescript=0.8, .nvmrc=0.3, go.mod=1.0, go.sum=0.8, etc.
- Changing a weight without understanding the combinatorial effect will break polyglot detection

**File operations (renderer.go):**
- `OpCreate` — write only if file is absent. For user-owned files (CLAUDE.md, AI_GUIDELINES.md).
- `OpInject` — sentinel-based append, idempotent. For additive changes (.gitignore entries).
- `OpManaged` — replace content between `BEGIN/END` markers. For CLI-owned sections that upgrade.
- Never use `OpCreate` for content that needs to be upgraded across CLI versions — that's `OpManaged`.

**Idempotency is a hard requirement.** Running `agentic-coding init` twice must produce no changes the second time. Every new file operation must be tested for idempotency.

**Template variables:** Use `{{.Version}}` (not `{{.CLIVersion}}`) for user-facing version strings in templates.
```

#### Section: Scope — this repo vs. claude-shared

```markdown
## Scope: this repo vs. claude-shared

**This repo** (`pryonai/agentic-coding`): the low-friction on-ramp and community knowledge base.
- Bootstrap CLI for any repo
- Community-contributed tips, gotchas, guides, setups, resources
- Content that is earned from real experience on real codebases
- The graduation path for community content → claude-shared

**`pryonai/claude-shared`**: the structured plugin marketplace.
- Packaged plugins, integrations, and configurations
- Content that has been validated at proven maturity and has a champion

**What does NOT belong in this repo:**
- Pryon product-specific tooling configurations (goes in the relevant product repo's CLAUDE.md)
- Hypothetical gotchas ("what if you ran X") — gotchas must come from real failures
- Overly narrow content that only applies to one repo or one engineer's setup
- Plugins or packaged integrations (goes in claude-shared)

When in doubt: if the content would help any Pryon engineer on any codebase, it belongs here. If it requires specific Pryon infrastructure to be useful, it probably doesn't.
```

#### Section: Key decisions — Do Not Revisit

```markdown
## Key decisions — Do Not Revisit

These decisions were made deliberately during initial design and should not be changed without a documented discussion:

| Decision | Rationale |
|---|---|
| Go binary for bootstrap CLI (not bash) | Universal binary; Claude Code writes the Go. Bash scripts have portability edge cases across macOS/Linux/Windows. |
| Cursor migration is best-effort | Detect `.cursorrules`, print guidance, link to docs. Automatic conversion would be brittle and hard to maintain. |
| All four stack templates (TS/Python/Go/Terraform) in v1.0 | Committed scope. Adding ML as a stack was a later addition but is now also included. |
| Maturity labels: exactly draft/reviewed/proven/graduated/archived | Enforced by CI. Adding new labels breaks the schema. Open an issue if a new label is genuinely needed. |
| Community content graduation path | Content lives here until proven (3+ repos, 2+ people), then graduates to claude-shared via promotion proposal. Do not shortcut this by adding content directly to claude-shared. |

For rationale deeper than this table, see `dev-docs/design.md`.
```

---

### Task 2 — Create dev-docs/design.md

**File:** `dev-docs/design.md` (new)

This is the "letter to the next maintainer" — the committed replacement for the untracked master prompt context.

Structure:

```markdown
# Design Document: pryonai/agentic-coding

The decisions and constraints that shaped this repo, written for future contributors
(human and AI) who don't have access to the original research sessions.

## What this repo is and isn't
## Key decisions with rationale
## Voice and editorial standard (with anti-examples)
## CLI architectural specification
## Community content quality bar
## Research foundation
```

**Content for each section:**

**What this repo is:** Two audiences — newcomers (bootstrap CLI) and practitioners (community knowledge sharing). Content graduates from here to claude-shared. This is the low-friction on-ramp, not the structured marketplace.

**Key decisions:** Same table as CLAUDE.md plus deeper "why not" for each. E.g., why not bash: "Windows path handling, shebang portability, and array behavior are common failure modes. Go's compile-once-run-anywhere model eliminates these. The tradeoff is build complexity, which GoReleaser handles."

**Voice standard with anti-examples:** See Task 1 section — plus 3–4 additional real examples drawn from the existing docs (philosophy.md has good exemplars of the right voice).

**CLI spec:** Confidence scoring table (all stacks and signals), operation type decision tree, idempotency test pattern.

**Community quality bar:**
- A good gotcha: real failure, specific error or behavior, named mechanism (not "Claude gets confused"), imperative rule specific enough to put directly in CLAUDE.md
- A bad gotcha: "Claude sometimes makes mistakes with X" — not a rule, not actionable, no mechanism
- A good tip: actionable behavior change + concrete example. A bad tip: "Claude Code is powerful when you give it clear instructions."
- A guide: must describe a real workflow the author has run, not a theoretical one

**Research foundation:** Lists the `.claude/` reports by name and topic so future maintainers know what documentation was consulted. Not linked (they're local), but named.

---

### Task 3 — Enrich community _template.md files

Enrich all five templates with HTML comment requirements and at least one good/bad annotation.

#### `community/gotchas/_template.md`

Add HTML comments to the three required sections:

```markdown
## What went wrong

<!-- REQUIRED: 2+ specific sentences describing the actual failure.
     Name the specific behavior, error message, or output you observed.

     Bad:  "Claude made a mistake with the API client."
     Good: "Claude suggested using http.DefaultClient in a service that
            required per-request timeouts. The error only appeared in
            production when requests to a slow external API silently
            hung for 30 seconds." -->

## Why it happens

<!-- REQUIRED: Name the actual mechanism — not "Claude doesn't understand X"
     but WHY it produces this behavior (missing context, conflicting patterns
     in training data, ambiguous prompt, etc.).

     Bad:  "Claude doesn't know our codebase."
     Good: "http.DefaultClient has no timeout configured. Claude defaults
            to the standard library idiom because timeout configuration
            is typically set at the call site in examples, not in the
            client constructor — which is the pattern our codebase uses." -->

## The rule

<!-- REQUIRED: An imperative statement specific enough to paste into CLAUDE.md.
     Must start with "Never", "Always", "When X", "Do not", or similar.

     Bad:  "Be careful with HTTP clients."
     Good: "Never use http.DefaultClient in services. Always construct
            an http.Client with an explicit Timeout. Our standard is
            30s for external APIs, 5s for internal services." -->
```

#### `community/tips/_template.md`

Add comment to "The fix" section (the one most likely to be vague):

```markdown
## The fix

<!-- REQUIRED: Include at least one concrete example — a command to run,
     a code snippet showing before/after, or a CLAUDE.md rule to add.
     A tip without a concrete example is an observation, not a tip.

     Bad:  "Add more context to your prompts."
     Good: "Add a 'Session goal' line at the start of each session:
            'Session goal: implement the user notification service
             per the spec in docs/notifications.md'
            This scopes the session and reduces context drift." -->
```

#### `community/guides/_template.md`

Add a prerequisite note and minimum-section comment:

```markdown
<!-- REQUIRED: This guide must describe a workflow you have actually run.
     Not a workflow you think would work. If you haven't done it,
     it's a draft that needs a real practitioner to verify before
     maturity can advance beyond draft. -->
```

#### Create `community/setups/_template.md` (new)

Currently no template exists for `content_type: setup`:

```markdown
---
title: ""
author: Your Full Name
date: YYYY-MM-DD
last_verified: YYYY-MM-DD
tags:
  - General
content_type: setup
maturity: draft
description: ""
---

# Title

<!-- A setup describes YOUR personal working configuration — tools, plugins,
     workflows, dotfiles — that you've found genuinely useful for agentic coding.
     It's a snapshot of how one engineer works, not a prescription. -->

## My stack

<!-- List the tools, plugins, and configurations in your setup. -->

## Why this combination

<!-- What problem does each piece solve? Why not something simpler? -->

## How to adopt it

<!-- What's the minimum someone needs to replicate the useful parts?
     Include install commands, config snippets, or links. -->

## Caveats

<!-- What doesn't work well? What assumptions does this setup make? -->
```

#### Create `community/resources/_template.md` (new)

Currently no template exists for `content_type: resource`:

```markdown
---
title: ""
author: Your Full Name
date: YYYY-MM-DD
last_verified: YYYY-MM-DD
tags:
  - General
content_type: resource
maturity: draft
description: ""
---

# Title

<!-- A resource is a curated external link with your assessment.
     Not a bare link — your annotation is what makes it worth including. -->

**Link:** [Resource title](URL)

## Why this is worth reading

<!-- One paragraph: what you get from it, who it's most useful for,
     what it doesn't cover. Be honest — if it's only partially useful, say so. -->

## Key takeaways

<!-- 2–4 bullet points: the specific insights that apply to agentic coding
     at Pryon. Distill, don't summarize. -->

## Caveats

<!-- Date sensitivity (things that age quickly), tool-specific assumptions,
     anything that limits applicability. -->
```

---

### Task 4 — Create scripts/validate-content.py

**File:** `scripts/validate-content.py` (new)

Validates content structure for community markdown files. Enforces hard floors — not quality targets.

```python
#!/usr/bin/env python3
"""
validate-content.py — Validates content structure for community/ markdown files.

Checks:
  - Required sections are present per content_type
  - Minimum word count in critical sections (gotchas only)
  - At least one code block present in tips
  - _template.md files are skipped
"""

import sys
import re
import os
import yaml

REQUIRED_SECTIONS = {
    "gotcha": ["## What went wrong", "## Why it happens", "## The rule"],
    "tip":    ["## The problem", "## The fix"],
    "guide":  ["## Overview"],
}

MIN_WORDS = {
    "gotcha": {
        "## What went wrong": 30,   # floor; template says aim for 2+ sentences
    }
}
```

Logic:
1. Parse frontmatter to get `content_type`
2. Skip if `content_type` not in `REQUIRED_SECTIONS` (setups, resources not validated beyond frontmatter)
3. Check each required section heading exists in the file body
4. For gotchas: extract the content under `## What went wrong` (until next `##`), count words, fail if < 30
5. For tips: check that at least one fenced code block (` ``` `) exists anywhere in the body
6. Skip `_template.md` files exactly as `validate-frontmatter.py` does (line 100–103 pattern)

Exit codes: 0 = all pass, 1 = one or more failures (same pattern as validate-frontmatter.py).

**Important:** Run this against existing community files before finalizing the word count thresholds. Adjust thresholds so no existing file fails retroactively. The minimum for "What went wrong" can be as low as 20 words if needed to avoid breaking existing content.

---

### Task 5 — Wire validate-content.py into ci.yml

**File:** `.github/workflows/ci.yml`

Add a new job after `validate-frontmatter`:

```yaml
  validate-content:
    runs-on: ubuntu-latest
    steps:
      - uses: actions/checkout@v4
      - uses: actions/setup-python@v5
        with:
          python-version: '3.x'
      - name: Validate content structure
        run: python scripts/validate-content.py community/**/*.md
```

This job runs in parallel with the existing jobs (no `needs:` dependency needed).

---

## Dependencies & Risks

**Risk: existing content fails the new validator.**
Mitigation: Task 4 explicitly requires testing against existing files and adjusting thresholds before finalizing. The word count floor (30 words for "What went wrong") is the most likely failure point — run it, check, lower if needed.

**Risk: templates become too prescriptive and scare off contributors.**
Mitigation: HTML comments are collapsible in editors. The content standards apply to the body after frontmatter, not to the act of submitting. Keep comments instructive, not intimidating. The existing stale-documentation-compounds.md is a reference for the right bar.

**Risk: validate-content.py is too brittle (heading case, whitespace).**
Mitigation: Match headings case-insensitively, strip whitespace before comparison. Test on all existing files.

## Sources & References

### Origin

- **Brainstorm document:** `dev-docs/brainstorms/2026-04-03-contributor-alignment-documentation-brainstorm.md`
  Key decisions carried forward:
  - Three-layer approach: CLAUDE.md + templates + CI (chosen over docs-only or CI-only)
  - dev-docs/design.md captures rationale; CLAUDE.md captures operational rules
  - Hard floors, not quality targets — CI catches worst violations, templates and CLAUDE.md catch the rest

### Internal References

- Current CLAUDE.md: voice/constraints/scope sections to be added
- `scripts/validate-frontmatter.py:100–103` — skip pattern for `_template.md`
- `community/gotchas/stale-documentation-compounds.md` — exemplar for right quality bar
- `.claude/master-prompt-agentic-coding.md` — source of key decisions (not committed; design.md will be its committed distillation)
- `.github/workflows/ci.yml` — job structure to follow for validate-content job
