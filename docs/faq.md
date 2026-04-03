# Frequently Asked Questions

Honest answers to the questions we hear most.

---

## "AI code isn't trustworthy. I've seen it hallucinate."

You're right. Only 29-46% of developers trust AI outputs, and that number is declining even as usage increases. We're not going to argue you out of this.

What we'd argue instead: your distrust is precisely why the system we're describing matters. Code review becomes the bottleneck, not implementation — and that's where your judgment is most valuable. The engineers who get the most from agentic coding are the ones who maintain the highest standards for what they ship. AI-generated code that gets reviewed carefully, tested against a real test suite, and committed by an engineer who understands it is not the same thing as "AI code."

Kent Beck's observation is worth keeping in mind: AI agents will "keep trying to delete tests to make them pass." TDD becomes more important in this environment, not less. Your skepticism about AI output is the right instinct. The system is built around that skepticism.

---

## "This is just another corporate initiative that will be forgotten."

Possibly. The initiatives that fail share a pattern: top-down mandate, vanity metrics, no proof of value from engineers who actually use it.

The approach here is different: proof before persuasion, peer practitioners before executive announcements, honest evidence including the parts that aren't flattering. We share the METR study (19% slower in certain conditions) alongside the Bain study (10-15% org-wide gains). We track cycle time and developer satisfaction, not lines of AI-generated code.

The best response to this objection is not an argument — it's a first-contact session that produces a tangible outcome. "This was useful today, in my actual codebase" is more convincing than any research citation.

---

## "I tried Claude Code and it wasn't useful."

When? Two things are worth examining.

First, capabilities evolve weekly, not annually. The model you tried six months ago and the model available today are meaningfully different. This is legitimately frustrating — you have to re-evaluate tools that felt settled. But writing off a tool category based on an experience from more than two months ago is usually premature.

Second, and more important: the quality of Claude Code's output depends almost entirely on the quality of context provided. Claude Code with no CLAUDE.md, in an unfamiliar codebase, on a vaguely scoped task will produce mediocre results. The same model with a well-maintained CLAUDE.md, a gotcha list that captures the project's constraints, and a clearly scoped task will perform substantially better.

Builder.io observed that "most developers hear about Claude Code, install it, type a vague prompt, get a mediocre result, and conclude it's overhyped." That's the pattern. The bootstrap CLI and the documentation practice exist to break it.

If you tried it and it wasn't useful, try it again — this time with `agentic-coding init` run first, a CLAUDE.md that describes your project's actual constraints, and a task that's scoped and testable.

---

## "I already use Cursor. Why would I change?"

You don't have to change. Cursor and Claude Code serve different purposes and can coexist.

Cursor is an assisted coding environment — it suggests as you type, using cursor position and file context to complete what you're writing. It excels at the line-by-line, function-by-function workflow that many engineers already have.

Claude Code is an agentic coding environment — you describe a task, Claude implements it across files, runs tests, and iterates. It excels at feature-level work, cross-file changes, and tasks that benefit from being specified as requirements rather than implemented incrementally.

The agentic coding techniques in this repo (CLAUDE.md, the correction loop, gotcha entries) also apply to Cursor — `.cursorrules` is the equivalent of `CLAUDE.md`, and the habit of documenting corrections is just as valuable there. Agentic coding is a paradigm, not a specific tool.

If you want to migrate from `.cursorrules` to CLAUDE.md, see [cursor-migration.md](cursor-migration.md). If you want to use both tools for different purposes, that's a perfectly reasonable workflow.

---

## "Documentation is overhead I don't have time for."

In traditional development, this is a reasonable position. Documentation has diffuse, delayed payoffs. You write it for future engineers who may never read it.

In agentic coding, documentation has immediate payoff. The agent is your most consistent reader — it reads every word of CLAUDE.md at every session start, acts on every rule you've written, and fails visibly when those rules are stale or missing. The return on a three-minute gotcha entry is a correction that doesn't recur in every subsequent session.

The gotcha loop math: you spend three minutes writing a rule. That rule prevents thirty minutes of re-explanation (or re-debugging) in every future session. If you have more than one session with Claude per day, the rule pays for itself by tomorrow.

The CLAUDE.md practice changes the nature of documentation work. You're not writing for hypothetical future readers. You're writing instructions that execute immediately.

---

## "How do I know if it's working?"

Concrete signals that the practice is working:

- **Fewer "Claude got it wrong" corrections per session.** If your first session in a new codebase requires a lot of context-setting corrections, and your tenth session in the same codebase requires significantly fewer, that's the compounding effect.
- **Your CLAUDE.md is growing.** A CLAUDE.md that hasn't changed since `agentic-coding init` created it is not being maintained. Growth is evidence that the correction loop is running.
- **Gotcha entries don't repeat.** If the same mistake appears twice in your `AI_GUIDELINES.md`, the rule wasn't specific enough or isn't being applied. If entries describe problems you haven't seen since you documented them, the loop is closing.
- **New team members can onboard faster.** Run `/onboard` in a codebase with a mature CLAUDE.md. If the synthesis it produces is accurate and useful, your documentation is doing its job for humans too.

For team-level measurement, cycle time (time from commit to deploy) and change failure rate are the meaningful metrics. Developer satisfaction via regular pulse surveys captures what the numbers miss. See [community/resources/research-and-evidence.md](../community/resources/research-and-evidence.md) for the evidence base behind these choices.

---

## "What does this cost?"

Claude Code is available through an Anthropic Max subscription (~$100/month) or the Claude Code
Enterprise plan (organization-level, already procured at Pryon). API usage beyond the subscription
limit is billed per token. For most engineers running sessions of 2-4 hours per day, the Max
subscription covers usage. See Anthropic's pricing page for current rates.

If you're concerned about API costs, start with the Max subscription. The productivity gains from
even one complex debugging session typically justify the monthly cost.

---

## "Is this approved by security? Do I need to worry about data leaving Pryon?"

Yes, Claude Code Enterprise is approved and already procured at Pryon. The [security posture
document](../security-posture.md) covers data classification boundaries, MCP server allowlists, and hook protections.
Key point: do not paste customer PII, production database connection strings, active credentials,
or classified information into Claude sessions. Code, documentation, and architectural context
are generally safe. When in doubt, refer to the data classification boundaries in the security
posture documentation.

---

## "What if Claude makes a mistake in production?"

The same thing that happens when you make a mistake in production: incident response, root cause analysis, fix, and documentation to prevent recurrence.

The process doesn't change. What changes is that AI-generated code in your codebase should be held to the same standards as any other code: reviewed, tested, and committed by an engineer who understands it. "Claude wrote it" is not a root cause. "Insufficient review of AI-generated code" is.

If your review process is weak, agentic coding will expose that weakness faster than traditional development. That's not a reason to avoid it — it's a reason to strengthen the review process. The test suite you were going to write eventually is the test suite you need now.
