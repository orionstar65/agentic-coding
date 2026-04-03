# First Contact Session: Facilitator Guide

A 60-minute session designed to give engineers genuine understanding of agentic coding — not just exposure to the tool.

The goal is one specific outcome: by the end, each engineer has completed a real, useful task in their actual codebase using Claude Code. Not a demo. Not a tutorial. A task that mattered.

---

## Before the session

**Facilitator requirements (non-negotiable):**

- You have completed this session yourself, on a real codebase, before facilitating it for others
- You can demonstrate a real task fluently, including when things go wrong
- You have a correction-to-documentation example ready: a real case where Claude got something wrong and you documented the rule

**Participant requirements (set these expectations in advance):**

- Claude Code installed and authenticated before they arrive — eliminate all setup friction
- One real codebase they work in, cloned and ready
- 3-5 pre-selected, bounded tasks tagged in the issue tracker (or written down)
- No other commitments for 60 minutes

**Environment:**

Use a peer as facilitator, not a manager. The research on transformative learning is clear: a manager in the room changes the dynamic from exploration to performance. The paradigm shift requires psychological safety. This isn't a demo for leadership — it's a practice session for practitioners.

**Recommended group size:** 4–8 participants per facilitator. The 30-minute hands-on segment requires the facilitator to circulate and help. Above 8 participants, add a second facilitator or split into two groups. Below 4, the group energy is harder to sustain — though 1:1 sessions work well for skeptical engineers who don't want to explore publicly.

---

## Minutes 0–10: Frame the paradigm shift, not the tool

Do not open Claude Code yet.

The purpose of this segment is to set a frame that will make the hands-on portion meaningful rather than just technically interesting. The key message:

> "Your job is still to ship good software. What changes is what's hard. Implementation is less of the bottleneck. Specification, validation, and directing the agent become the high-leverage activities."

Explain the progression concretely: from conductor (micro-level control, line by line) to orchestrator (task-level direction, reviewing results). Both modes are legitimate. The session will spend time in both.

Name the documentation-as-directive insight explicitly: when documentation is read by an agent that acts on it, documentation becomes instructions rather than description. This is different from everything that came before. That's worth a full sentence, not a footnote.

Keep this to ten minutes. The point is framing, not persuasion. The hands-on portion is the persuasion.

---

## Minutes 10–25: Guided live demo with narrated thinking

Open your terminal. Open Claude Code in your real codebase. Work through a real task.

Narrate your thinking aloud. Not "watch what I type" — "here's what I'm deciding and why." The difference matters. Engineers don't learn from watching a skilled person work silently. They learn from watching how a skilled person thinks.

Key moments to narrate explicitly:

- **When you scope the task:** "I'm going to be specific about the success criteria because vague tasks produce vague outputs. I want [exact outcome], not [hand-wavy goal]."
- **When Claude produces something wrong:** (When, not if — find something to correct) "That's wrong because [specific reason]. Watch what I do." Then correct it in the session, and document the rule. "I'm adding this to CLAUDE.md so it doesn't happen in the next session. Three minutes now."
- **When you review the output:** "I'm not accepting this because Claude said so — I'm checking that [specific property] is correct. Here's how I'm verifying."

The correction-to-documentation moment is the aha moment. Engineers who see documentation change agent behavior immediately understand something that's difficult to explain in the abstract. Make it visible. Do it slowly.

---

## Minutes 25–55: Hands-on on their real codebase

Each engineer opens Claude Code in their own codebase, with you available to answer questions.

Before they start, have them choose one of the pre-selected tasks. Guide them to choose one that is:

- Bounded (completable in 20-30 minutes)
- Testable (they'll know when it's done)
- Real (not a toy example they don't care about)

Let them work. Circulate and ask questions rather than solving problems for them. The questions that help most:

- "What did you tell Claude the task was? How specific were you?"
- "That's wrong — what's missing from the context that led here?"
- "How will you verify this is correct before moving on?"

When they encounter Claude getting something wrong — and they will — encourage them to pause and document the rule before correcting it in context. Make the correction-to-documentation loop part of this session, not something they might do later.

---

## Minutes 55–60: Debrief

Three questions, open discussion:

1. **What surprised you?** (Not "what was good" — what was unexpected, in either direction.)
2. **What felt different from how you normally work?**
3. **What will you try in the next session?**

This is not performative sharing. It's the cognitive consolidation that research on transformative learning identifies as necessary for paradigm shifts to stick. Engineers who reflect on an experience learn from it; those who move directly to the next task don't.

Close with one concrete commitment: each engineer names one specific task they'll use Claude Code for this week, and one rule they'll add to CLAUDE.md before the end of today.

---

## Common failure modes

**Doing it as a lecture.** Any session where the facilitator is talking for more than 25 minutes total has failed. If engineers don't have their hands on keyboards for at least 30 minutes, they haven't done the thing.

**Using a toy repo.** The incident.io case study documented a new engineer being productive by lunch on day 2 specifically because Claude Code was configured for the real codebase. Sandbox environments don't transfer. Toy repos produce toy learning.

**Having a manager in the room.** The exploration dynamic changes to a performance dynamic. Engineers who feel evaluated perform rather than experiment. Experiments that fail are where the real learning happens.

**Rushing through the hands-on.** The 30-minute hands-on portion is the session. Everything else is setup. If you're running low on time, skip the framing, not the practice.

**Skipping the correction-to-documentation moment.** If the session ends without at least one engineer adding a rule to CLAUDE.md, the most important habit was not demonstrated. Find a moment to show it, even if you have to manufacture one.

---

## What to do if it doesn't go well

Claude Code produces poor output on unfamiliar code. This is expected and useful. The poor output is raw material for documentation. When something goes wrong:

- Name it: "Claude doesn't know about [constraint]. This is the situation CLAUDE.md is for."
- Document it: add the rule, in the session, visibly
- Re-run: show that the documentation improved the output

An unsuccessful task that produces a CLAUDE.md entry is more valuable than a successful task that produces nothing. Make sure engineers leave knowing that.
