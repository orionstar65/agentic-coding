---
title: ""
author: Your Full Name
date: YYYY-MM-DD
last_verified: YYYY-MM-DD
tags:
  - General
content_type: gotcha
maturity: draft
description: ""
---

# Title

## What went wrong

<!-- REQUIRED: 2+ specific sentences describing the actual failure.
     Name the specific behavior, error message, or output you observed.
     This section must come from a real incident — not a hypothetical.

     Bad:  "Claude made a mistake with the API client."
     Good: "Claude suggested using http.DefaultClient in a service that
            required per-request timeouts. The error only appeared in
            production when requests to a slow external API silently
            hung for 30 seconds." -->

Describe the specific failure — what you observed, not what you expected.

## Why it happens

<!-- REQUIRED: Name the actual mechanism, not "Claude doesn't understand X."
     Why does the agent produce this behavior? What's missing from its context?
     What pattern in its training leads here?

     Bad:  "Claude doesn't know our codebase patterns."
     Good: "http.DefaultClient has no timeout configured. Claude defaults to
            the standard library idiom because timeout configuration is
            typically set at the call site in examples, not in the client
            constructor — which is the pattern our codebase uses." -->

Root cause — the mechanism, not just the symptom.

## The rule

<!-- REQUIRED: An imperative statement specific enough to paste into CLAUDE.md.
     Must tell Claude what to do or not do — not just describe the problem.

     Bad:  "Be careful with HTTP clients."
     Good: "Never use http.DefaultClient in services. Always construct
            an http.Client with an explicit Timeout: 30s for external APIs,
            5s for internal services." -->

**Context:** When doing X.

**What went wrong:** [brief]

**Root cause:** [brief]

**Rule:** [Imperative. Specific. Named files, patterns, commands where applicable.]
