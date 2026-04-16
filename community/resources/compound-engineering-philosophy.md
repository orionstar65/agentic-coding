---
title: "Compound Engineering: The Philosophy Worth Knowing"
author: Armando Guereca
date: 2026-04-02
last_verified: 2026-04-02
tags:
  - General
content_type: resource
maturity: reviewed
description: "What Compound Engineering contributes beyond its plugin: the 'Beliefs to let go' and the Compound step"
---

# Compound Engineering: The Philosophy Worth Knowing

Compound Engineering by Every, Inc. is simultaneously an excellent philosophy document and an over-engineered plugin. The philosophy is worth reading by every engineer at Pryon, regardless of whether you install the plugin.

## The "Beliefs to let go"

The CE philosophy document articulates eight belief shifts that map directly to the paradigm shift we're driving. The most important:

**"My job is to write code"** → "My job is to ship value"

The shift is from measuring yourself by implementation to measuring yourself by outcomes. Claude can implement; you direct, review, and ship.

**"Engineering is hard because coding is hard"** → "Planning and context engineering are the bottleneck"

Once implementation is delegatable, the hard part becomes specification: what exactly do you want, what are the constraints, what does success look like. Most engineers underinvest in this because traditionally the hard part was the typing.

**"Output equals keystrokes"** → "Measure problems solved"

A week where you wrote 200 lines of code and deployed a working feature is better than a week where you wrote 2,000 lines and the feature is still in review. The measurement shifts.

**"I need to understand every line"** → "I need to understand the system"

With AI-generated code, you can't have the same relationship to each line that you had when you wrote every character. The shift is toward architectural understanding: does this code do what I described, does it handle the cases I care about, does it fit the patterns of the codebase?

## The Compound step

The Compound Engineering workflow is: Brainstorm → Plan → Work → Review → **Compound** → Repeat.

The Compound step is "systematically codifying learnings from each cycle into persistent documentation." Will Larson (CTO at Imprint) called it "the genuinely novel contribution."

This is exactly the correction loop we describe in [documentation-as-directive.md](../tips/general/documentation-as-directive.md). You don't need the CE plugin to implement this pattern — you need the discipline to close the loop.

The specific artifact in CE's implementation: `docs/solutions/` — a directory of documents capturing what was tried, what worked, and what the rules are. The equivalent in our setup: `docs/AI_GUIDELINES.md` and an updated `CLAUDE.md`.

## Why we don't recommend the full plugin by default

The CE plugin consumes ~36,000 tokens at load — roughly 18% of the context window — because it loads all 29 specialized agents and 20 skills regardless of which you use in a given session. For a TypeScript or Go shop, many of these agents (dhh-rails-reviewer, kieran-rails-reviewer, andrew-kane-gem-writer) are irrelevant overhead.

The multi-agent parallel review capability (up to 14 specialized reviewers on a single PR) is genuinely valuable for complex changes. Anthropic's own code-review plugin offers similar capability with lower overhead.

**Recommendation:**

- Read the philosophy document — it's the most important thing CE contributes
- Install the plugin if you want the multi-agent review and can budget the token cost
- Extract the Compound pattern (codify learnings into persistent files) as a CLAUDE.md convention regardless of plugin adoption
- Install Context7 MCP separately (it ships bundled in CE, but you get better control on its own)

## Where to get it

The CE plugin: available in pryoninc/claude-shared marketplace.
The philosophy document: [every.to/compound-engineering](https://every.to/compound-engineering) (external, worth bookmarking).
