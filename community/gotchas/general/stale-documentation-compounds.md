---
title: "Stale Documentation Compounds: The CLAUDE.md Decay Death Spiral"
author: Armando Guereca
date: 2026-04-02
last_verified: 2026-04-02
tags:
  - General
content_type: gotcha
maturity: proven
description: "What happens when CLAUDE.md is written once and never updated, and how to prevent it"
---

# Stale Documentation Compounds: The CLAUDE.md Decay Death Spiral

**Context:** Using agentic coding for 2-3 months on a codebase that had significant architectural changes at the 6-week mark.

**What went wrong:** Claude started making architectural choices that felt wrong — suggesting patterns we'd explicitly moved away from, referencing a service layer structure that no longer existed, generating code that followed the old layering conventions.

When we looked at CLAUDE.md, it described the project as it was in week one. The service refactor we did at week six, the new repository pattern we adopted, the modules we deprecated — none of it was in CLAUDE.md. The architecture rules were describing a previous version of the codebase.

The specific failure: Claude was generating handlers that called a `UserManager` class that we had replaced with a dependency-injected `UserService`. The old `UserManager` was gone. The new pattern required different constructor calls. Claude was using the old pattern every time, requiring manual correction each session.

**Root cause:** CLAUDE.md was written during `agentic-coding init` and treated as set-and-forget. It wasn't part of our architectural change process. When the codebase evolved, CLAUDE.md didn't.

The compounding effect: each session required re-explaining the new pattern. The correction happened in-context but was never documented. So the next session started with the same stale rules and required the same corrections. We were re-doing the same work every session for weeks before identifying the documentation drift as the cause.

**Rule:** CLAUDE.md is a living document. Update it in the same commit as architectural changes. When you refactor a major pattern, update the rule that describes it before or during the PR — not after.

Specifically:

- Add the CLAUDE.md update to your PR checklist for any architectural change
- Run `/sync-docs` after any significant refactor to catch drift you might have missed
- When Claude suggests a pattern you've deprecated, don't just correct it in context — add the rule to CLAUDE.md so the correction persists
- Add a quarterly "CLAUDE.md review" to your team's process (15 minutes: read it together, identify anything that doesn't describe how you actually work now)

The immediate fix when you notice decay: `/sync-docs` to identify drift, then update the rules. The structural fix: make CLAUDE.md maintenance a required part of architecture change PRs.
