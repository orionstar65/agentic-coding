# CLI Reference

## Global flags

```
Usage:
  agentic-coding [command] [flags]

Available Commands:
  init        Bootstrap a repository for agentic coding
  upgrade     Update managed files in an existing agentic coding setup
  help        Help about any command

Global Flags:
  --version   Print CLI version and exit
  -h, --help  Help for agentic-coding
```

---

## Installation

Requires Go ≥ 1.21 and git access to the `pryoninc` Bitbucket workspace.

```bash
GOPRIVATE=bitbucket.org/pryoninc go install bitbucket.org/pryoninc/agentic-coding/cli/cmd/agentic-coding@latest
```

If `agentic-coding` is not found after installing, add Go's bin directory to your PATH:

```bash
echo 'export PATH=$PATH:$(go env GOPATH)/bin' >> ~/.zshrc && source ~/.zshrc
```

Verify installation:

```bash
agentic-coding --version
```

---

## `agentic-coding init`

Bootstrap a repository for agentic coding. Run from the root of the repository you want to configure.

```
Usage:
  agentic-coding init [flags]

Flags:
  --stack string      Override auto-detected stacks (comma-separated: typescript,python,go,terraform)
  --monorepo          Enable recursive detection for monorepo setups
  --dry-run           Show what would be created without writing any files
  --force             Overwrite existing files (requires confirmation)
  --verbose           Print detailed output for each operation
  -h, --help          Help for init
```

### What it does

1. **Detects your stack.** Walks the directory tree looking for signal files (`tsconfig.json`, `go.mod`, `pyproject.toml`, `*.tf`, etc.) with confidence scoring. Returns all stacks above 0.7 confidence. Use `--stack` to override.

2. **Checks for existing setup.** If `CLAUDE.md` already exists, reports it and skips. If `.agentic-coding.json` exists, compares versions and suggests running `upgrade` instead.

3. **Checks for Cursor.** If `.cursorrules` exists, prints migration guidance and links to `docs/cursor-migration.md`.

4. **Renders templates.** Applies base templates (always) and stack-specific partials for each detected stack.

5. **Writes files.** Three operation types:
   - `create`: Write if the file doesn't exist. If it does: `SKIPPED (exists): path`
   - `inject`: Append to file if the skip-sentinel isn't already present (used for `.gitignore` entries)
   - `managed`: Replace content between marker comments (used for `install-hooks.sh`)

6. **Writes manifest.** Creates `.agentic-coding.json` recording what was scaffolded, when, and which version of the CLI.

7. **Prompts about starter pack.** Asks if you want to install the Pryon starter pack from `claude-shared`. If yes, prints the commands to run (it won't execute them directly).

8. **Prints summary.** Lists every file created, modified, and skipped. Followed by numbered next steps.

`first-run.sh` is the SessionStart briefing script. Run `./install-hooks.sh` to wire it into Claude Code's `SessionStart` hook so it fires automatically at the start of each session. On first run it injects project context; on subsequent runs it exits immediately (zero cost).

### Example output

```
Detecting stacks in /path/to/your-repo...
  ✓ TypeScript (confidence: 1.0) — tsconfig.json, package.json
  ✓ Python (confidence: 0.8) — requirements.txt

Creating files:
  ✓ CLAUDE.md
  ✓ docs/AI_GUIDELINES.md
  ✓ .claude/commands/onboard.md
  ✓ .claude/commands/sync-docs.md
  ✓ install-hooks.sh
  ✓ first-run.sh
  ↳ .gitignore — injected 2 entries
  ✓ .agentic-coding.json

Summary: 7 created, 1 modified, 0 skipped

Next steps:
  1. Run ./install-hooks.sh to install pre-commit and session hooks
  2. Open CLAUDE.md and fill in the Project Overview section
  3. Run 'claude' to start your first session, then try /onboard
  4. After your first debugging session, add a gotcha to docs/AI_GUIDELINES.md
```

---

## `agentic-coding upgrade`

Update managed files in an existing agentic coding setup.

```
Usage:
  agentic-coding upgrade [flags]

Flags:
  --dry-run           Show what would change without writing
  --verbose           Print managed region diff before writing
  -h, --help          Help for upgrade

Note: --stack and --force do not apply to upgrade. Stack selection and file overwrite
behavior are not relevant to managed region updates.
```

### What upgrade does

Reads `.agentic-coding.json` and compares the version that initialized the repo against the current CLI version. Updates only files marked as `managed` (content between `# BEGIN AGENTIC-CODING MANAGED` and `# END AGENTIC-CODING MANAGED` markers). Writes the updated manifest only after all file operations succeed.

**Never modifies:** `CLAUDE.md`, `docs/AI_GUIDELINES.md`, or any file you've customized beyond the managed regions.

**Managed files:** `install-hooks.sh`, `first-run.sh`. Your customizations outside the managed markers are preserved.

### Example upgrade output

```
Current setup: version 1.0.0 (CLI version 1.0.0)
Current CLI:   version 1.1.0

Upgrading from 1.0.0 to 1.1.0...
Only managed sections (between marker comments) will be updated.
Your customizations in CLAUDE.md and AI_GUIDELINES.md are safe.

  ↳ install-hooks.sh — updated managed block
  ↳ first-run.sh — updated managed block

✓ Manifest updated.
  Run './install-hooks.sh' to pick up any hook changes.
```

---

## The `.agentic-coding.json` manifest

Created by `init`, updated by `upgrade`. Records what the CLI scaffolded.

```json
{
  "version": "1.0.0",
  "initialized": "2026-04-02T00:00:00Z",
  "stacks": ["typescript", "python"],
  "files_created": [
    "CLAUDE.md",
    "docs/AI_GUIDELINES.md",
    ".claude/commands/onboard.md",
    ".claude/commands/sync-docs.md",
    "install-hooks.sh",
    "first-run.sh"
  ],
  "cli_version": "1.0.0"
}
```

---

## Exit codes

| Code | Meaning |
|------|---------|
| 0    | Success |
| 1    | Error (check stderr) |
| 2    | No changes needed (already up to date) |
