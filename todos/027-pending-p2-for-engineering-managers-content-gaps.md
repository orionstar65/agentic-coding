---
status: pending
priority: p2
issue_id: "027"
tags: [code-review, documentation, content-quality]
---

# for-engineering-managers.md has two substantive content gaps

## A: "How to support without mandating" framing not structured as a distinct section

The spec requires guidance on "how to support the paradigm shift without mandating it." The current doc's first section is "What 'making space' looks like" — which describes the behaviors but never explicitly names the support-vs-mandate distinction. The word "mandate" appears only in the second section ("What not to do").

An engineering manager reading this document is specifically worried about this question: "How do I encourage this without it becoming a top-down directive?" The document should address this directly and up front, not leave the reader to infer the principle from scattered examples.

**Fix:** Rename the first section to "How to support without mandating" and add an explicit framing paragraph: "The goal is to create conditions for adoption, not to create pressure for compliance. Mandates produce surface-level usage without culture change — which is worse than no adoption at all (see anti-patterns.md: the mandate trap)."

---

## B: Career ladder section lacks level-specific guidance

Lines ~44–51 make the case for adding documentation competency to career ladders and provide example language to propose. However the guidance is generic — it doesn't say which engineering levels should include this criterion or how the expectation should scale.

A manager trying to actually implement this needs to know: Is this an IC3-and-above expectation? Does the criterion change in complexity between IC3 and IC5? A newly hired manager won't know how to calibrate without level-specific framing.

**Fix:** Add a brief paragraph or table showing how the documentation criterion scales:
- IC3/E3: "Writes clear CLAUDE.md sections; documents gotchas discovered during debugging"
- IC4/E4: "Maintains team's AI_GUIDELINES.md; contributes to community gotchas"
- IC5/E5: "Establishes documentation practices for the team; shares proven patterns to claude-shared"

This makes the career ladder guidance immediately actionable rather than aspirational.

## Acceptance Criteria

- [ ] First section is explicitly framed as "support without mandating" with a direct statement about why mandates fail
- [ ] Career ladder section includes level-specific examples (at least 3 levels) showing how the expectation scales
