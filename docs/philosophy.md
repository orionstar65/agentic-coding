# The Philosophy of Agentic Coding

## What actually changes

Most engineers were trained to optimize for writing code faster. Agentic coding reorients the goal: make the project self-explanatory, and speed follows as a byproduct. Your job shifts from writing code to making the project self-explanatory — so that any session, human or AI, starts already oriented. This means specification, validation, and documentation become the high-leverage engineering activities. Writing code remains important. You will direct more of it than you write.

This is not a claim about AI being better at coding than you. It isn't. You catch things the agent misses, spot patterns in errors it can't see, and make judgment calls it can't make. The shift is about where your judgment is most valuable: in decisions about what to build and how to constrain it, not in typing the implementation.

Kent Beck put it precisely: AI agents will "keep trying to delete tests to make them pass." TDD becomes more important, not less. Code review becomes more important, not less. Your ability to catch what the agent gets wrong is the skill that matters most. The constraint moved — it didn't disappear.

---

## The feedback loop that changes everything

Every previous documentation initiative died the same death: documentation decays because the feedback loop is too slow. You write a README in January. By March it's wrong. Nobody notices until July, when a new engineer follows it and wastes a day. By then the connection between "we wrote stale docs" and "this engineer lost a day" is so attenuated that nothing changes.

Agentic coding breaks this pattern. When documentation is read by an agent that acts on it, documentation becomes directive rather than passive. A gotcha entry in your `AI_GUIDELINES.md` doesn't just inform the next developer who reads it — it changes the agent's behavior on the next request. The feedback loop closes in minutes, not months.

Here is the correction loop in practice: Claude produces something wrong because it doesn't know about a constraint in your codebase. You correct it in the session. You spend three minutes writing a gotcha entry that captures what happened. In the next session, Claude doesn't make that mistake. In the session after that. In every session from now on. The agent is your most consistent, demanding reader — it will expose staleness immediately by making exactly the mistake the stale note claims is solved.

This is genuinely novel. DevOps didn't have this. TDD didn't have this. Containers didn't have this. No prior paradigm shift created a mechanism where documentation has an immediate, visible, attributable consumer that changes behavior based on what's written. This is the strongest case for treating agentic coding as a paradigm shift rather than a productivity tool.

---

## The three-layer model

Effective agentic coding practice organizes into three layers, each amplifying the ones below.

**Capture**: The raw material. Gotcha entries in `AI_GUIDELINES.md` after debugging sessions that produced surprises. Architecture decisions when they're made, not retroactively. `/sync-docs` command runs after significant refactors. The correction loop run consistently — every time Claude gets something wrong, the question is not "how do I fix this in context?" but "what rule belongs in CLAUDE.md so this doesn't happen again?"

**Enforce**: Making the important rules impossible to ignore. Pre-commit hooks that check structure — not semantics, structure. The first-run briefing script (`first-run.sh`) that loads context once per developer session. Hooks that remind you to update Jira before closing a session. These aren't bureaucracy; they're the externalization of judgment you've already made. If you've decided that CLAUDE.md must be updated when architecture changes, a hook enforces that decision without requiring you to remember it. The `install-hooks.sh` script installs this layer: it wires the pre-commit structural check and the Claude Code `SessionStart` hook that runs `first-run.sh` at every new session.

**Activate**: The high-leverage commands that put captured knowledge to work. `/onboard` reads CLAUDE.md, the gotcha list, the directory structure, and the package manifest — then synthesizes a current picture of what this project is and what matters. `/sync-docs` reads documentation and source code looking for semantic drift — method references that don't match, forward-looking language that's now past, architectural descriptions that describe a prior state. These commands don't generate documentation; they use documentation you've already written.

`agentic-coding init` installs all three layers in one command: it creates CLAUDE.md and
AI_GUIDELINES.md (Capture), installs pre-commit hooks and the SessionStart briefing (Enforce),
and adds the /onboard and /sync-docs slash commands (Activate). The three layers are not
abstract — they are the files in your repository.

The compounding effect is real and measurable. Week one, you run `agentic-coding init`, get a starter CLAUDE.md, and start writing. Week four, Claude has learned your codebase's constraints. Month three, a new engineer running `/onboard` gets a synthesized orientation that captures things you know implicitly but never had time to explain. The CLAUDE.md you curate becomes institutional memory that serves both humans and agents.

---

## What Compound Engineering got right

The Compound Engineering philosophy articulates a set of "Beliefs to let go" that map precisely to this paradigm shift:

- *"My job is to write code"* becomes "My job is to ship value."
- *"Engineering is hard because coding is hard"* becomes "Planning and context engineering are the bottleneck."
- *"Output equals keystrokes"* becomes "Measure problems solved."

The "Compound" step in CE's workflow — systematically codifying learnings from each cycle into persistent documentation — is the pattern this entire repo is built around. You don't need the plugin to adopt the pattern. You need the discipline to close the loop: after every session that produced a correction, document the rule.

---

## What the evidence actually says

A nonprofit called METR studied AI coding tools under controlled conditions and found that they made experienced developers 19% slower in certain scenarios. That result caused predictable debate. It shouldn't. Bain's 2025 Technology Report found 10-15% real productivity gains org-wide. DORA's 2025 report found that "AI is not a solution in a box; it's an amplifier. It is a mirror that reflects the reality of your current engineering culture."

These findings are compatible, not contradictory. The METR study measured tool use in isolation. The Bain and DORA findings measure system-level outcomes when engineering practices are strong. The pattern that emerges: AI tools amplify existing practices. Teams with strong testing, code review, and documentation cultures get measurably better outcomes. Teams without them accelerate their existing debt.

This means agentic coding is not an alternative to engineering fundamentals — it's an accelerant for them. The correction loop only works if you have tests to validate corrections against. The `/sync-docs` command only works if you have documentation worth synchronizing. The gotcha list compounds only if the gotchas are real, specific, and maintained.

The honest assessment: if your team writes tests, reviews code seriously, and treats documentation as engineering work rather than overhead, agentic coding will materially improve how you work. If those fundamentals aren't in place, AI tools will accelerate your problems as readily as your progress. Start with the fundamentals. This repo is designed for teams that take that seriously.

---

## What changes for engineers day to day

Addy Osmani describes a progression from conductor (micro-level control, line-by-line) to orchestrator (macro-level direction, task-level). Both modes are legitimate. The conductor mode — using Claude for individual functions, with careful review of each output — is where most engineers start and where trust is built incrementally. The orchestrator mode — describing a feature's requirements and constraints, letting Claude implement against your test suite — is where the leverage lives.

The Sanity staff engineer's account is worth quoting directly: "Until 18 months ago, I wrote every line of code myself. Today, AI writes 80% of my initial implementations while I focus on architecture, review, and steering multiple development threads simultaneously. I'm more critical of 'my code' now because I didn't type out a lot of it. No emotional attachment means better reviews."

This is not universally appealing, and it shouldn't be framed as if it is. Some engineers find the shift deeply uncomfortable — their craft is in the writing, not just the results. That discomfort is worth sitting with rather than dismissing. The counter-argument: the craft is in the architecture, the constraints, the review, the judgment. Those don't go away. They move to the front of the process rather than being embedded invisibly in the implementation.

---

## The documentation practice that sustains this

The single most common failure mode in agentic coding adoption is writing a CLAUDE.md once and never updating it. Within a month, it describes the project as it was, not as it is. Claude follows rules that no longer apply, ignores patterns that have emerged since, and fails to catch mistakes the old gotcha list would have caught.

The maintenance practice that prevents this: `/sync-docs` after significant refactors; CLAUDE.md updates in the same PR as the architecture change that prompts them; a weekly 20-minute team calibration — review two examples from the past week, agree on one rule, add it to CLAUDE.md. This is fifteen minutes. It compounds. The team that does this for six months will have a CLAUDE.md that is genuinely useful institutional memory.

The team that doesn't will eventually blame Claude for inconsistent output, when the inconsistency is in their own documentation.

---

## What this is not

This is not a claim that AI will write all your code. It won't, and the engineers who expect it to are the ones who get burned by poor output and conclude that AI tools are useless.

This is not a mandate. Adoption that comes from understanding and experience compounds. Adoption that comes from compliance produces exactly the kind of surface-level usage that generates no value and considerable resentment.

This is not a substitute for engineering judgment. The agent's job is to implement decisions you've made. Your job is to make better decisions, communicate them more precisely, and review the implementations more rigorously.

What this is: a system for turning individual engineering judgment into shared institutional knowledge that improves every session from the moment it's documented.

That compounds.
