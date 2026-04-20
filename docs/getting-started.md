# Getting Started

Choose your path based on where you're coming from.

---

## I'm new to Claude Code

**Install Claude Code first.**

```bash
npm install -g @anthropic-ai/claude-code
claude auth login
```

**Bootstrap your repo.**

```bash
# Install the CLI
GOPRIVATE=bitbucket.org/pryoninc go install bitbucket.org/pryoninc/agentic-coding/cli/cmd/agentic-coding@latest

# Run in your repo
cd your-repo
agentic-coding init
```

This creates:

- `CLAUDE.md` — the project context file Claude reads at every session start
- `docs/AI_GUIDELINES.md` — architecture notes and gotcha entries
- `.claude/commands/onboard.md` — the `/onboard` slash command
- `.claude/commands/sync-docs.md` — the `/sync-docs` slash command
- `install-hooks.sh` — optional hook installer

**Install the starter pack** (recommended):

When `agentic-coding init` finishes, it will prompt you about installing the Pryon starter pack from `claude-shared`. Run the commands it suggests. They configure standard plugins and hooks.

**Your first session.**

Open Claude Code (`claude` in your terminal or the VS Code extension). Run `/onboard`. Claude will read your CLAUDE.md, survey the project structure, and tell you what it understands — and what it's uncertain about.

Three things that make a good first session:

1. **A realistic task with clear success criteria.** Not "refactor the codebase" — something like "add input validation to the POST /users endpoint." Bounded, testable, real.

2. **Expect iteration, not magic.** Claude will probably get some things wrong on the first pass. That's not failure — that's the correction loop starting. When it gets something wrong, note what was missing from context.

3. **End the session by updating CLAUDE.md.** If Claude got something wrong because it didn't know about a constraint, add that constraint. If it kept suggesting a pattern you don't use, add a "never do X" rule. The next session starts better.

**What to expect over time.**

Early sessions will require more correction than later ones — that's normal and expected. Your CLAUDE.md is sparse at first, and Claude doesn't yet know your codebase's constraints. By week three or four, you'll notice it getting things right that it got wrong in week one. By month two, the gotcha list has real entries and sessions start pre-oriented. The value is in the compounding, not the first session.

---

## I'm coming from Cursor

The key difference is that Cursor is an assisted coding environment — it suggests as you type. Claude Code is an agentic coding environment — you give it tasks and it works through them. The mental model shift is from "tool that completes my sentences" to "collaborator that implements my specifications."

This doesn't mean Claude Code is better for everything. Cursor's inline completions are genuinely useful for a different workflow. They can coexist. Many engineers use both.

**What transfers from `.cursorrules` to `CLAUDE.md`:**

- Project context (what this project does, how it's structured)
- Architecture constraints (patterns to follow, patterns to avoid)
- Naming conventions
- Anything written as "when writing code for this project, always/never..."

The format differs. `.cursorrules` is typically prose. `CLAUDE.md` uses explicit directive framing — "Always X", "Never Y", "When you see Z, do W." The imperative voice matters because Claude reads CLAUDE.md as instructions, not documentation.

**What doesn't transfer:**

Cursor-specific completion behavior (Cursor understands cursor context, Claude Code doesn't have that concept). IDE-specific settings. Inline suggestion tuning.

**Migration steps:**

1. Run `agentic-coding init` — it detects `.cursorrules` and gives you migration guidance
2. Open both files side by side
3. Copy sections that describe the project, architecture, and constraints
4. Reframe from descriptive to directive: "the project uses TypeScript strict mode" becomes "Always use TypeScript strict mode; never use `any` types"
5. Add a `/onboard` run to verify Claude understood the constraints correctly

**Why CLAUDE.md is more powerful than `.cursorrules`:** Claude Code acts on the entire session context, not just the immediate cursor position. A rule in CLAUDE.md affects every file Claude touches in the session, every suggestion it makes, every test it writes. The scope is broader.

---

## I'm already using Claude Code

If you're using Claude Code without a structured CLAUDE.md practice, you're probably experiencing: re-explaining the same constraints every session, Claude making mistakes you've corrected before, inconsistent code style across sessions, and wondering why output quality varies so much.

The answer is usually the same: the context you're carrying in your head isn't in CLAUDE.md.

**Run the bootstrap CLI to add structure:**

```bash
agentic-coding init
```

This won't overwrite anything you already have. It adds the `AI_GUIDELINES.md` template with the gotcha format, the `/onboard` and `/sync-docs` commands if you don't have them, and the hook installer.

**The three-layer model you're probably missing:**

1. **Capture**: Use the correction loop. When Claude gets something wrong, document the rule. Three minutes now prevents thirty minutes next session.
2. **Enforce**: Install the hooks. Pre-commit checks that catch structural problems before Claude can create them. The first-run briefing that loads project context automatically.
3. **Activate**: Run `/onboard` at the start of any session in an unfamiliar part of the codebase. Run `/sync-docs` after any significant refactor.

**The specific thing leaving the most value on the table:**

If your `AI_GUIDELINES.md` gotcha list has fewer than five entries after a month of real usage, you're not closing the correction loop. Every session that produced a correction was an opportunity to document a rule. Those corrections are now invisible to the next session.

Start today: what is the last thing Claude got wrong in your codebase? Document it now. That's the habit.

---

## I write code but I'm not primarily an engineer

If you're a solutions engineer, data analyst, DevOps practitioner, or someone who codes as part of a broader role — this section is for you.

The same bootstrap process applies:

```bash
GOPRIVATE=bitbucket.org/pryoninc go install bitbucket.org/pryoninc/agentic-coding/cli/cmd/agentic-coding@latest
agentic-coding init
```

The difference is what to focus on.

**The most important artifact is your CLAUDE.md.** More than any specific technique, the quality of your CLAUDE.md determines the quality of your sessions. It should describe:

- What this project or script does
- What the output should look like
- Any constraints or requirements that aren't obvious from the code
- The most common mistakes to avoid

You don't need to write a perfect CLAUDE.md from day one. Start with two sentences about what the project does and add to it as you learn what Claude doesn't know.

**Start with scripting tasks you'd otherwise do manually.** Data transformation scripts, automation tasks, report generation — these are well-scoped, testable, and directly valuable. "Given this CSV format, write a script that..." is an excellent first task.

**You don't need to review every line.** For infrastructure automation or data scripts, the important review is: does this do what I described, and does it handle the edge cases I care about? Run it on test data. Verify the output. That's the review process.

**Ask Claude to explain what it built.** If something isn't clear, say "explain what this function does before moving on." This isn't a failure of confidence — it's the review that catches mistakes before they matter.

**Use `/onboard` to get oriented in any repo.** If you're working in a codebase you didn't set up, run `/onboard` in Claude Code. It reads CLAUDE.md, the gotcha list, and the directory structure, then synthesizes a summary of what the project does and what matters. You don't need to read code to get oriented.

The gotcha loop applies here too. When a script fails because Claude didn't know about a constraint (the CSV has a weird encoding, the API rate-limits on certain endpoints), document that constraint. Your CLAUDE.md grows into a specification of your environment, not just your code.

---

## Keeping your setup current

The CLI ships bug fixes and template improvements over time. Three steps to pick them up:

**1. Update the CLI binary.**

```bash
GOPRIVATE=bitbucket.org/pryoninc go install bitbucket.org/pryoninc/agentic-coding/cli/cmd/agentic-coding@latest
```

**2. Update the managed files in your repo.**

```bash
agentic-coding upgrade
```

This rewrites only the sections of `install-hooks.sh` and `first-run.sh` between the `# BEGIN AGENTIC-CODING MANAGED` / `# END AGENTIC-CODING MANAGED` markers. Your CLAUDE.md and AI_GUIDELINES.md are never touched.

**3. Re-run the hook installer.**

```bash
./install-hooks.sh
```

This is required because `install-hooks.sh` writes `.claude/settings.json` — the file that actually wires the SessionStart hook. Upgrading the script alone does nothing until you run it again. The `upgrade` command reminds you of this, but it's easy to miss.

If your session-start briefing (`first-run.sh`) was silently not firing, this is the fix. The most common cause is a stale `settings.json` pointing to the wrong path.
