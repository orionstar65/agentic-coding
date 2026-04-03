# Migrating from Cursor to Claude Code

You don't have to choose. Cursor and Claude Code serve different purposes and many engineers use both. This guide is for Cursor users who want to add Claude Code to their workflow, or who want to understand what changes.

---

## The core difference

Cursor is an assisted coding environment. It sits beside your editor and suggests as you type — completions, inline edits, code at cursor position. The interaction model is incremental: you're always in control of what gets written, accepting or rejecting suggestions one at a time.

Claude Code is an agentic coding environment. You describe a task — "add input validation to the POST /users endpoint, with tests" — and Claude works through it across multiple files, runs tests, iterates on failures, and presents a result. The interaction model is task-level: you delegate implementation and review the outcome.

Neither model is universally better. They're different tools for different workflows. Some engineers find Cursor indispensable for the line-by-line work and use Claude Code for larger tasks. Some find the agentic model more productive and do most of their work in Claude Code. Most use both.

---

## What transfers from `.cursorrules` to `CLAUDE.md`

Cursor's `.cursorrules` file and Claude Code's `CLAUDE.md` file serve the same fundamental purpose: giving the AI context about your project's constraints, conventions, and preferences. The content that belongs in one generally belongs in the other.

**Transfers directly:**

- Project description (what this is, what it does)
- Architecture rules ("this project follows X pattern", "we use library Y for Z")
- Naming conventions
- Patterns to follow and patterns to avoid
- Technology constraints ("always use TypeScript strict mode", "never use `any`")

**Requires reframing:**

`.cursorrules` content is often written descriptively: "The project uses ESM modules throughout."

`CLAUDE.md` content should be written directively: "Always use ES module imports (`import`/`export`). Never use CommonJS (`require`/`module.exports`). This project is fully ESM."

The difference matters because Claude Code reads CLAUDE.md as instructions, not just background. Imperative framing ("always", "never", "when X do Y") produces more reliable behavior than descriptive framing.

---

## Migration steps

`agentic-coding init` detects `.cursorrules` and gives you migration guidance automatically. If you want to do it manually:

1. **Run the bootstrap CLI:**

   ```bash
   agentic-coding init
   ```

   This creates a starter `CLAUDE.md` and the supporting files. It won't modify or delete `.cursorrules`.

2. **Open both files side by side.** Read through `.cursorrules` section by section.

3. **Copy and reframe each constraint.** For each rule in `.cursorrules`:
   - Is it still accurate? If the project has evolved, this is a good moment to update.
   - Rewrite it in imperative voice: "X pattern" → "Always use X pattern."
   - Add context where helpful: not just "use X" but "use X because Y; never use Z which was the old pattern."

4. **Add what `.cursorrules` was missing.** CLAUDE.md benefits from:
   - Gotcha entries — the specific mistakes you've had to correct before
   - A reference to `AI_GUIDELINES.md` for the full gotcha list
   - Architecture decisions that explain *why*, not just *what*

5. **Run `/onboard`** to verify Claude understands the constraints. If it gets anything wrong, that's a documentation gap to fill.

---

## What doesn't transfer from Cursor

Some Cursor capabilities have no direct equivalent in Claude Code:

- **Inline suggestion tuning.** Cursor's completion behavior can be tuned for suggestion length, frequency, and style. Claude Code doesn't have inline completions — it works at the task level, not the cursor level.
- **IDE-specific settings.** Cursor's panel layout, keybindings, and editor integrations are Cursor-specific. Claude Code has its own keybindings and VS Code/JetBrains extension, but they're separate.
- **File-glob rules in `.cursorrules`.** Some `.cursorrules` files use glob-based scoping (`[*.test.ts]` sections) to apply different rules to different file types. Claude Code's `CLAUDE.md` doesn't have this syntax — rules apply globally to the session. You can achieve similar results by writing conditional rules: "When working in test files, always..."
- **Cursor Tab.** Cursor's next-line prediction and multi-line completion feature is unique to Cursor. There's no equivalent in Claude Code.

---

## What `.cursorrules` can't do that `CLAUDE.md` can

**Session-level context.** Claude Code reads CLAUDE.md at the start of every session, making every session start oriented. `.cursorrules` applies to completion, not to the full session context.

**Cross-file reasoning.** When Claude Code implements a feature, it considers CLAUDE.md constraints across all the files it touches. Cursor completions apply to the local context.

**The correction loop.** Because Claude Code takes on tasks and you review results, the feedback cycle is explicit: task → output → review → correction → documentation. The correction loop that makes CLAUDE.md compound over time is built into the workflow.

---

## Coexistence

Many engineers run both `.cursorrules` and `CLAUDE.md` in the same repository.

For the rules that matter in both contexts (project conventions, naming, patterns to follow), maintain them in both files. This is some duplication, but not much — the core constraints are usually a few dozen lines. Some engineers write a brief `.cursorrules` that points to CLAUDE.md for the canonical rules, with just the most critical completion-relevant constraints in `.cursorrules` itself.

The key is not to let either file drift from the other. When you add a rule to CLAUDE.md after a Claude Code correction, consider whether it also belongs in `.cursorrules`.

---

## Common adjustments for Cursor users

**"I don't need to specify tasks, I just write code."** You don't have to use Claude Code's agentic mode if it doesn't fit your workflow. But the structured task approach ("write a function that does X with these constraints") often produces better results than unstructured prompting, and the review habit that comes with it catches problems that inline acceptance misses.

**"My `.cursorrules` is quite long and detailed."** That's good. It will translate directly. The discipline you've already built of documenting constraints for Cursor applies equally to CLAUDE.md.

**"How do I handle the IDE integration?"** Claude Code works in your terminal or as a VS Code/JetBrains extension. If you use Cursor's IDE features heavily, you can keep Cursor for those and use Claude Code's extension or terminal for agentic tasks. The CLAUDE.md file is available to both.
