# For Engineering Managers

The most effective thing you can do for agentic coding adoption is make space for it without mandating it. The distinction is not subtle — it is the difference between the Salesforce outcome (95% sustained adoption) and the Block Inc. outcome ("morale is probably the worst I've felt in four years").

---

## How to support without mandating

The goal is to create conditions for adoption, not to create pressure for compliance. Mandates produce surface-level usage without culture change — which is worse than no adoption at all (see [Anti-Patterns: the mandate trap](anti-patterns.md)). The path is to make adoption easy, visible, and safe to try — then let the results speak.

Concretely: give engineers time to explore, make your own usage visible, protect your champion's time, and remove the conditions that make compliance theater likely (sprint tracking, performance metrics, team comparisons). The sections below spell each of these out.

## What "making space" looks like

**Use it yourself, visibly.** Not to show off. Not to hit a metric. Because you're curious and it's useful, and you share what you learn — including when it didn't work. Engineers watch what their managers do, not just what they say. If you describe agentic coding as important but never engage with it yourself, that signal is received.

**Protect your champion's time.** If you have an engineer who's volunteering to drive adoption on your team, the worst thing you can do is let their champion work pile on top of their sprint work. The research is clear: champions who carry advocacy on top of full workloads burn out in three to six months. Protect 10-15% of their time explicitly. Make it visible to the team that this is real work, not a side project.

**Don't sprint-track AI usage.** Don't put "use Claude Code on [ticket]" in the sprint. Don't ask in standups how much people are using it. Don't create AI-specific tickets to track adoption. These actions create compliance theater — people perform adoption without exploring it, which produces no value and considerable resentment.

**Give people time to explore on real work.** Salesforce explicitly gave engineers time to experiment during work hours, with flexibility on delivery timelines during the exploration period. The developers who found genuine value were the ones who had space to try things, fail, adjust, and try again. Engineers exploring during evenings and weekends produce rushed conclusions.

---

## What not to do

**Don't tie it to performance reviews.** Not in the current adoption phase, and not in the form of "we evaluate AI tool proficiency." Block Inc. did this, simultaneously with layoffs. The result was engineers who used AI tools visibly and resentfully, not engineers who explored and learned. If documentation-as-an-engineering-competency belongs in career ladders (it does), frame it as "maintains project documentation and context" — not "uses AI tools."

**Don't compare teams.** Never present "team A is at 80% usage, team B is at 30%" as a meaningful data point. Different teams have different codebases, different tasks, different contexts. The team with 30% usage might be getting more value from it than the team with 80% — because they're using it on hard problems that benefit from AI assistance, rather than using it on everything because it's expected. Comparison creates anxiety and gaming, not learning.

**Don't mandate specific workflows.** If Compound Engineering's workflow doesn't fit how your team works, don't force it. If someone prefers to use Claude Code in conductor mode (line-by-line, high control) rather than orchestrator mode (task-level delegation), that's fine. The goal is genuine value, not workflow compliance.

**Don't demand immediate ROI.** Salesforce tracked the following: "After a few months, our engineers started putting AI in their email signatures. Not because we asked them to. Because they were proud of what they were building with it." The compounding value that agentic coding produces happens over months, not days. A manager demanding to know "what did we get from this last sprint" will see compliance, not compounding.

---

## Supporting champions

The champion role requires specific support to function:

**Protected time.** Explicit, visible, discussed with the team. Not "figure out how to fit it in" — "this is 10% of your work this quarter."

**Access to Armando and the initiative leads.** Champions surface friction that isn't visible to initiative leaders. If your champion says "the first-contact session format doesn't work for our team," that feedback needs to reach the people who can act on it. Create a direct channel.

**Recognition that the role is temporary.** Champion rotation is planned from the start. A champion who's been at it for a year without a successor being developed is a single point of failure. Make successor development part of the champion role definition.

**Clear boundaries.** Champions are not "mini-CIOs" responsible for solving every AI problem across the org. They're peer practitioners who share what they know and run structured first-contact sessions. If they're getting pulled into one-on-one coaching for every engineer on the team, the scope has drifted. Redirect one-on-ones to the community forum and demo days.

---

## Career ladder

The case for adding "maintains project context documentation" as an engineering competency is strong and not primarily about AI tools. Engineers who write clear specifications, maintain accurate architecture documentation, and document their debugging discoveries are valuable independently of any AI tooling. Agentic coding makes that value more immediately visible because the agent enforces documentation immediately, but the underlying skill was always worth developing.

The specific language to propose scales by level:

- **IC3/E3:** "Writes clear CLAUDE.md sections for their area of the codebase. Documents gotchas discovered during debugging."
- **IC4/E4:** "Maintains the team's AI_GUIDELINES.md. Contributes reusable patterns to the community knowledge base."
- **IC5/E5:** "Establishes documentation practices for the team. Drives graduation of proven patterns to the shared plugin library."

Not "uses AI tools" at any level — "creates and maintains the documentation that makes the codebase intelligible to both humans and agents." This is specific, observable, and connects to real engineering outcomes.

Raise this with the engineering leadership team. Don't implement it unilaterally before the broader conversation. But raise it.

---

## What to expect over 90 days

**Weeks 1–2:** Initial setup and friction. Engineers run `agentic-coding init`, install hooks, and have their first sessions. Some will be enthusiastic, some skeptical. CLAUDE.md files are sparse. Expect questions about how to frame tasks and some frustration when Claude gets things wrong. That's correct behavior — the correction loop is starting.

**Weeks 3–4:** First real debugging sessions with AI assistance. Engineers who engage seriously will start adding gotcha entries to their AI_GUIDELINES.md. You'll start seeing which engineers find it genuinely useful versus which are going through the motions. The first demo day session usually happens here.

**Month 2:** CLAUDE.md files become richer. Engineers notice faster session ramp-up as the gotcha list grows. The correction loop is visible — Claude is making different mistakes than it made in week one. New engineers on the team start benefiting from the accumulated context.

**Month 3:** Team-level patterns emerge. Engineers start discussing what works and sharing patterns at demo day. The first community contributions appear. At least one engineer is probably ready to step into a champion-adjacent role. You'll have enough data to have a genuine conversation about what's working and what isn't.

---

## What to watch for

**Silent abandonment** is harder to detect than vocal resistance. Engineers who are using Claude Code performatively — to be seen using it — generate usage metrics that look healthy while producing no value. The signal: usage numbers are up, but when you ask about specific instances, engineers can't describe concrete outcomes. Address this by shifting the conversation from "are you using it?" to "what have you used it for lately?"

**Champion quiet** is a leading indicator. When your most enthusiastic advocate stops mentioning it in team meetings, something has changed. Check in before the burnout is complete.

**Two-speed dynamics** emerge gradually. If early adopters are visibly more productive and less vocal late adopters are increasingly defensive, the gap is growing. Address this with targeted support and visible proof from peers (not from you) — not with more pressure on the late adopters.
