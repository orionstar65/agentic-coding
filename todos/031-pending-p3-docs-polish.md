---
status: pending
priority: p3
issue_id: "031"
tags: [code-review, documentation, polish]
---

# Documentation polish — 9 small content gaps across 7 docs

Each item below is independent and small (1–5 sentences to add or change).

## A: `philosophy.md` — "write code fast" counter-framing never explicitly stated

The paradigm shift headline ("make the project self-explanatory" vs "write code fast") is present, but the counter-framing "write code fast" is never named explicitly. Skim readers may miss the contrast. Add one sentence: "Most developers were trained to optimize for writing code faster. Agentic coding reorients the goal: make the project self-explanatory, and speed follows as a byproduct."

---

## B: `philosophy.md` — METR finding doesn't specify "experienced developers"

The METR study finding is about "experienced developers" — the doc says "in certain scenarios." Change to: "in a controlled study of experienced developers" for precision. (The nuance matters: the finding is specifically alarming for expert teams, not beginners.)

---

## C: `getting-started.md` — Non-engineer persona doesn't mention `/onboard`

The other 3 personas explicitly direct readers to run `/onboard`. For a non-engineer, `/onboard` is arguably the most valuable command — it synthesizes the project without requiring code reading. Add a mention of `/onboard` in the non-engineer path.

---

## D: `first-contact-session.md` — No group size guidance

The facilitator guide is silent on group size. 3 engineers vs. 15 engineers require different facilitation. Add a recommended range: "6–10 participants per facilitator for the hands-on segment."

---

## E: `for-engineering-managers.md` — No 90-day mental model

The doc covers what to do and not do, but not what to expect over 90 days. Add a brief "What you'll see" section: "Week 1–2: Initial setup, some friction. Week 3–4: First debugging sessions with AI; the gotcha cycle starts. Month 2: CLAUDE.md becomes richer; engineers notice faster session ramp-up. Month 3: Team discusses patterns; first contributions to the community repo."

---

## F: `anti-patterns.md` — Self-referential "your own project's philosophy.md" phrasing

Line ~72: "Your own project's philosophy.md identifies this." This is awkward — the reader is reading *this repo's* anti-patterns.md, not a different project's. Change to: "The three-layer model in philosophy.md..."

---

## G: `graduation-criteria.md` — "Trusted committer" role never defined

Lines ~46, 73 reference "trusted committer" but never define the role or where the list lives. Add one sentence: "A trusted committer is a core contributor with merge rights; the current list is in CODEOWNERS."

---

## H: `why-documentation-matters.md` — No link to philosophy.md

A standalone reader gets the argument but no path to the system. Add: "See philosophy.md for the three-layer model that structures this practice."

---

## I: `faq.md` — "security posture document" lacks a link

The "Is this approved by security?" FAQ references "the security posture documentation" without a link or path. Add: `(See [security-posture.md](../security-posture.md) for the full threat model and MCP allowlist.)`

## Acceptance Criteria

Each item above is a targeted sentence or paragraph change. Apply all 9 items.
