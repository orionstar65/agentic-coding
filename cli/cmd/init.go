package cmd

import (
	"encoding/json"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/pryon/agentic-coding/cli/detector"
	"github.com/pryon/agentic-coding/cli/renderer"
	"github.com/spf13/cobra"
)

var initCmd = &cobra.Command{
	Use:   "init",
	Short: "Bootstrap a repository for agentic coding",
	Long: `Detect the project's tech stack and scaffold CLAUDE.md, AI_GUIDELINES.md,
slash commands, and hooks templates.

Run this from the root of the repository you want to configure.`,
	RunE: runInit,
}

var (
	flagStack    string
	flagMonoRepo bool
	flagDryRun   bool
	flagForce    bool
	flagVerbose  bool
)

func init() {
	initCmd.Flags().StringVar(&flagStack, "stack", "", "Override stack detection (comma-separated: typescript,python,go,terraform)")
	initCmd.Flags().BoolVar(&flagMonoRepo, "monorepo", false, "Enable recursive detection for monorepo setups")
	initCmd.Flags().BoolVar(&flagDryRun, "dry-run", false, "Show what would be created without writing any files")
	initCmd.Flags().BoolVar(&flagForce, "force", false, "Overwrite existing files")
	initCmd.Flags().BoolVar(&flagVerbose, "verbose", false, "Detailed output for each operation")
}

func runInit(cmd *cobra.Command, args []string) error {
	cwd, err := os.Getwd()
	if err != nil {
		return fmt.Errorf("get working directory: %w", err)
	}

	// Check for existing setup.
	if !flagDryRun {
		manifestPath := filepath.Join(cwd, ".agentic-coding.json")
		if _, err := os.Stat(manifestPath); err == nil {
			fmt.Println("Found existing .agentic-coding.json — run 'agentic-coding upgrade' to update managed files.")
			return nil
		}
		claudeMDPath := filepath.Join(cwd, "CLAUDE.md")
		if _, err := os.Stat(claudeMDPath); err == nil && !flagForce {
			fmt.Println("CLAUDE.md already exists. Use --force to overwrite, or run 'agentic-coding upgrade'.")
			return nil
		}
	}

	// Detect or use provided stacks.
	stacks, err := resolveStacks(cwd)
	if err != nil {
		return err
	}

	if len(stacks) == 0 {
		fmt.Println("No recognized stacks detected. Creating generic setup.")
	}

	// Check for Cursor migration.
	if _, err := os.Stat(filepath.Join(cwd, ".cursorrules")); err == nil {
		fmt.Println()
		fmt.Println("  Cursor detected (.cursorrules found)")
		fmt.Println("  See docs/cursor-migration.md for migration guidance.")
		fmt.Println()
	}

	// Build operations from templates.
	ops, err := buildOperations(stacks, cwd)
	if err != nil {
		return err
	}

	// Create renderer.
	stackNames := make([]string, len(stacks))
	for i, s := range stacks {
		stackNames[i] = string(s)
	}

	ctx := renderer.NewRenderContext(cwd, stackNames, flagMonoRepo, version)
	r := renderer.New(fs.FS(nil), cwd, os.Stdout)
	r.DryRun = flagDryRun
	r.Force = flagForce
	r.Verbose = flagVerbose

	fmt.Printf("Detecting stacks in %s...\n", cwd)
	for _, s := range stacks {
		fmt.Printf("  ✓ %s\n", s)
	}
	fmt.Println()
	fmt.Println("Creating files:")

	// Render and execute each operation.
	var ops2 []renderer.FileOperation
	for _, op := range ops {
		rendered, renderErr := r.RenderTemplate(op.Content, ctx)
		if renderErr != nil {
			return fmt.Errorf("render %s: %w", op.Path, renderErr)
		}
		op.Content = rendered
		ops2 = append(ops2, op)
	}

	results := r.ExecuteAll(ops2)
	r.PrintSummary(results)

	var errCount int
	for _, res := range results {
		if res.Error != nil {
			errCount++
		}
	}
	if errCount > 0 {
		return fmt.Errorf("%d file operation(s) failed — check permissions and retry", errCount)
	}

	// Write manifest (skip on dry run).
	if !flagDryRun {
		if err := writeManifest(cwd, stackNames, results); err != nil {
			fmt.Fprintf(os.Stderr, "Warning: could not write manifest: %v\n", err)
		}
	}

	printNextSteps()
	promptStarterPack()

	return nil
}

func resolveStacks(dir string) ([]detector.Stack, error) {
	if flagStack != "" {
		parts := strings.Split(flagStack, ",")
		stacks := make([]detector.Stack, 0, len(parts))
		for _, p := range parts {
			stacks = append(stacks, detector.Stack(strings.TrimSpace(p)))
		}
		return stacks, nil
	}

	d := detector.New(dir)
	opts := detector.DefaultDetectOptions()
	opts.MonoRepo = flagMonoRepo
	results, err := d.DetectWithOptions(opts)
	if err != nil {
		return nil, fmt.Errorf("detect stacks: %w", err)
	}

	stacks := make([]detector.Stack, len(results))
	for i, r := range results {
		stacks[i] = r.Stack
	}
	return stacks, nil
}

func buildOperations(stacks []detector.Stack, targetDir string) ([]renderer.FileOperation, error) {
	ops := baseOperations()

	for _, s := range stacks {
		stackOps := stackOperations(s)
		ops = append(ops, stackOps...)
	}

	_ = targetDir
	return ops, nil
}

// baseOperations returns operations that apply to all stacks.
// Template content is embedded inline since embed.FS is set up in the real CLI.
func baseOperations() []renderer.FileOperation {
	return []renderer.FileOperation{
		{
			Type:    renderer.OpCreate,
			Path:    "CLAUDE.md",
			Content: claudeMDTemplate,
		},
		{
			Type:    renderer.OpCreate,
			Path:    "docs/AI_GUIDELINES.md",
			Content: aiGuidelinesTemplate,
		},
		{
			Type:    renderer.OpCreate,
			Path:    ".claude/commands/onboard.md",
			Content: onboardTemplate,
		},
		{
			Type:    renderer.OpCreate,
			Path:    ".claude/commands/sync-docs.md",
			Content: syncDocsTemplate,
		},
		{
			Type:    renderer.OpCreate,
			Path:    "install-hooks.sh",
			Content: installHooksTemplate,
		},
		{
			Type:    renderer.OpCreate,
			Path:    "first-run.sh",
			Content: firstRunTemplate,
		},
		{
			Type:    renderer.OpInject,
			Path:    ".gitignore",
			Content: gitignoreAppend,
			SkipIf:  ".claude/.initialized",
		},
	}
}

// stackOperations returns operations specific to a detected stack.
func stackOperations(s detector.Stack) []renderer.FileOperation {
	return nil // stack partials are injected into base templates via template rendering
}

func writeManifest(dir string, stacks []string, results []renderer.OperationResult) error {
	var created []string
	for _, r := range results {
		if r.Action == "created" || r.Action == "updated" {
			created = append(created, r.Operation.Path)
		}
	}

	manifest := map[string]any{
		"version":       version,
		"initialized":   time.Now().UTC().Format(time.RFC3339),
		"stacks":        stacks,
		"files_created": created,
		"cli_version":   version,
	}

	data, err := json.MarshalIndent(manifest, "", "  ")
	if err != nil {
		return err
	}

	return os.WriteFile(filepath.Join(dir, ".agentic-coding.json"), data, 0644)
}

func printNextSteps() {
	fmt.Println()
	fmt.Println("Next steps:")
	fmt.Println("  1. Run ./install-hooks.sh to install pre-commit and session hooks")
	fmt.Println("  2. Open CLAUDE.md and fill in the Project Overview section")
	fmt.Println("  3. Run 'claude' to start your first session, then try /onboard")
	fmt.Println("  4. After your first debugging session, add a gotcha to docs/AI_GUIDELINES.md")
}

func promptStarterPack() {
	fmt.Println()
	fmt.Println("Install the Pryon agentic coding starter pack? (requires pryon/claude-shared) [y/N]")
	fmt.Println()
	fmt.Println("If yes, run:")
	fmt.Println("  claude marketplace add github:pryon/claude-shared")
	fmt.Println("  claude plugins install pryon-baseline")
}

// Template strings — in production these would be loaded from embed.FS.
// Keeping them inline here for compilation simplicity; the templates/ directory
// holds the authoritative source that gets embedded at build time.

const claudeMDTemplate = `# {{.ProjectName}}

<!-- Agent Directives: This file is read by Claude Code at every session start. -->
<!-- Write instructions, not documentation. Use imperative voice. -->

## Project Overview

<!-- TODO: Describe what this project does in 2-3 sentences. -->
<!-- Example: "REST API service for user authentication. Built with Go + PostgreSQL. -->
<!--           Deployed on AWS ECS. Monorepo at github.com/pryon/example." -->

## Architecture Rules

<!-- TODO: Add your most important architecture constraints here. -->
<!-- These are the rules Claude should always follow when working in this codebase. -->
<!-- Example entries: -->
<!-- - Always use dependency injection; never instantiate services directly in handlers -->
<!-- - Error handling: wrap errors with fmt.Errorf("context: %w", err); never swallow errors -->
<!-- - All HTTP handlers must have integration tests in *_test.go -->

## Documentation Alignment

When making architectural changes, update this file and docs/AI_GUIDELINES.md in the same commit.

Run /sync-docs after significant refactors to catch documentation drift.

The pre-commit hook checks that CLAUDE.md was updated when architecture-defining files change.

## Slash Commands

| Command | Purpose |
|---------|---------|
| /onboard | Survey the project and synthesize current state |
| /sync-docs | Find and fix semantic drift in documentation |

## Issue Tracking

Use beads for all task tracking in this repo. This is a non-negotiable workflow rule.

Before writing any code: ` + "`bd create --title=\"...\" --description=\"...\"`" + ` and ` + "`bd update <id> --claim`" + `.
When the work is done: ` + "`bd close <id>`" + `.
Before ending a session: run ` + "`bd list --status=in_progress`" + ` and close anything completed.

Never use TodoWrite or markdown files as a substitute for beads issues. Beads persists across
sessions; todos don't. The session close protocol is: close completed issues before saying "done".

If you are dispatching background subagents: check that ` + "`.claude/settings.json`" + ` has ` + "`allowedTools`" + `
configured. Background agents cannot receive interactive tool approval prompts — they will silently
fail if tools aren't pre-approved. Run ` + "`./install-hooks.sh`" + ` to set this up.

## Known Gotchas

See [docs/AI_GUIDELINES.md](docs/AI_GUIDELINES.md) for the full list of known gotchas and architecture notes.

{{/* STACK_SPECIFIC_RULES */}}
`

const aiGuidelinesTemplate = `# AI Guidelines — {{.ProjectName}}

## READ THIS BEFORE MAKING ANY CHANGES

This file contains architecture notes and known gotchas for this codebase.
It exists because documentation that is read by an agent that acts on it becomes directive, not passive.
Every entry here has changed real agent behavior. Maintain it accordingly.

## Why This File Matters

When you correct Claude, you've identified something the agent didn't know about this codebase.
That correction disappears when the session ends — unless you write it down here.

A three-minute gotcha entry prevents a thirty-minute debugging session from recurring.
The agent reads this file at every session start. These rules execute immediately.

To add a new gotcha: copy the template below, fill it in, commit it with the code change that prompted it.
Speed of capture matters more than polish.

## Architecture Reference

<!-- TODO: Add key architectural decisions here. -->
<!-- Format: Decision → Rationale → What to do instead if tempted to deviate -->
<!-- Example: -->
<!-- ### Database access -->
<!-- All database queries go through the repository layer (internal/repository/). -->
<!-- Never write raw SQL in handlers or service functions. -->
<!-- Rationale: keeps query logic testable and consistent. -->

## Known Gotchas

<!-- Gotcha entry template: -->
<!--                                                                    -->
<!-- ### [Short title describing what went wrong]                       -->
<!--                                                                    -->
<!-- **Context:** What were you doing when this happened?               -->
<!-- **What went wrong:** The specific error or incorrect behavior.     -->
<!-- **Root cause:** Why did it happen?                                 -->
<!-- **Rule:** What should Claude do differently?                       -->
<!--                                                                    -->
<!-- --- -->

### Example gotcha format (replace with a real one after your first session)

**Context:** Writing a new API handler that calls an external service.

**What went wrong:** Claude used a bare http.DefaultClient with no timeout. The service call hung indefinitely in staging.

**Root cause:** Claude didn't know we require explicit timeout configuration on all HTTP clients.

**Rule:** Always create an http.Client with a timeout. Never use http.DefaultClient. Use the constructor in internal/httpclient/client.go.

---

{{/* STACK_SPECIFIC_GOTCHAS */}}
`

const onboardTemplate = `# /onboard

Survey the project and synthesize the current state for an effective session start.

## Steps

1. Read CLAUDE.md for project directives and architecture rules
2. Read docs/AI_GUIDELINES.md for known gotchas and architecture decisions
3. List the top-level directory structure (one level deep)
4. Read the primary package manifest (package.json, go.mod, pyproject.toml, or Cargo.toml — whichever exists)
5. Identify any other documentation files (README.md, docs/ directory)

## Output format

Summarize in this order:
1. **What this project does** (2-3 sentences, your understanding)
2. **Tech stack** (languages, frameworks, key dependencies)
3. **Top 3 gotchas** from AI_GUIDELINES.md (the most important ones to remember)
4. **Architecture rules** (the constraints that most affect coding decisions)
5. **Gaps** — what you couldn't determine from the available documentation

Be specific. If the project overview in CLAUDE.md is a placeholder, say so.
`

const syncDocsTemplate = `# /sync-docs

Find and fix semantic drift between documentation and the current codebase state.

## Steps

1. Read all documentation files: CLAUDE.md, docs/AI_GUIDELINES.md, README.md, any files in docs/
2. Read the current directory structure and key source files
3. Identify semantic drift:
   - Forward-looking language that's now past tense ("we will migrate" when migration is done)
   - Method or module references that no longer exist or have been renamed
   - Architectural descriptions that describe a prior pattern
   - Gotcha entries that describe problems that have been solved at the structural level
   - Missing documentation for new patterns or modules

## Output

For each drift item found:
- **Type**: stale reference | outdated architecture | resolved gotcha | missing documentation
- **Location**: file and section
- **Issue**: what's wrong
- **Fix**: what it should say

Fix unambiguous issues directly (typos, clear outdated references).
Ask about judgment calls (whether a gotcha is truly resolved, how to describe a new pattern).

Report what was fixed and what was left for review.
`

const installHooksTemplate = `#!/bin/bash
# install-hooks.sh — Install pre-commit and session hooks for agentic coding
# Generated by agentic-coding {{.CLIVersion}} on {{.Date}}
# Run this script once per developer, from the repository root.

set -euo pipefail

# BEGIN AGENTIC-CODING MANAGED
# Find git root (handles subdirectory invocation)
GIT_ROOT=$(git rev-parse --show-toplevel 2>/dev/null || echo ".")
HOOKS_DIR="$GIT_ROOT/.git/hooks"
CLAUDE_DIR="$GIT_ROOT/.claude"

echo "Installing agentic coding hooks..."
echo "  Git root: $GIT_ROOT"

# Ensure .claude directory exists
mkdir -p "$CLAUDE_DIR"

# Install .claude/settings.json with pre-approved tools and SessionStart hook
SETTINGS="$CLAUDE_DIR/settings.json"
if [ ! -f "$SETTINGS" ]; then
    cat > "$SETTINGS" <<'SETTINGS_EOF'
{
  "allowedTools": [
    "Read",
    "Write",
    "Edit",
    "MultiEdit",
    "Glob",
    "Grep",
    "Bash",
    "WebFetch",
    "TodoWrite",
    "TodoRead"
  ],
  "hooks": {
    "SessionStart": [
      {
        "matcher": "",
        "hooks": [
          {
            "type": "command",
            "command": "bash .claude/first-run.sh 2>/dev/null || true"
          }
        ]
      }
    ]
  }
}
SETTINGS_EOF
    echo "  ✓ Created .claude/settings.json (pre-approved tools + SessionStart hook)"
    echo "    Pre-approved: Read, Write, Edit, Glob, Grep, Bash, WebFetch"
    echo "    This allows background subagents to run without interactive prompts."
    echo "    Review and tighten allowedTools for your team's security posture."
else
    echo "  SKIPPED: .claude/settings.json already exists"
fi

# Install pre-commit hook (append, don't overwrite)
PRE_COMMIT="$HOOKS_DIR/pre-commit"
MARKER="# agentic-coding-check"

if [ -f "$PRE_COMMIT" ] && grep -q "$MARKER" "$PRE_COMMIT"; then
    echo "  SKIPPED: pre-commit hook already installed"
else
    # Ensure hook file exists and is executable
    if [ ! -f "$PRE_COMMIT" ]; then
        echo "#!/bin/bash" > "$PRE_COMMIT"
    fi
    chmod +x "$PRE_COMMIT"

    cat >> "$PRE_COMMIT" <<'HOOK_EOF'

# agentic-coding-check
# Check that CLAUDE.md was updated when architectural files changed
if git diff --cached --name-only | grep -qE '\.(go|ts|py|tf)$'; then
    if ! git diff --cached --name-only | grep -q 'CLAUDE.md'; then
        echo "Reminder: You changed code files without updating CLAUDE.md."
        echo "If this was an architectural change, update CLAUDE.md to reflect it."
        echo "To bypass: git commit --no-verify"
    fi
fi
HOOK_EOF
    echo "  ✓ Pre-commit hook installed"
fi

echo ""
echo "Done. Hooks installed successfully."
echo "Run 'claude' in this directory to start your first agentic coding session."
# END AGENTIC-CODING MANAGED
`

const firstRunTemplate = `#!/bin/bash
# first-run.sh — Session start briefing (runs once per developer)
# Outputs project context as additionalContext JSON on first session.

MARKER=".claude/.initialized"

if [ -f "$MARKER" ]; then
    exit 0
fi

mkdir -p "$(dirname "$MARKER")"
touch "$MARKER"

# Output additionalContext for Claude Code session start
cat <<'BRIEFING_EOF'
additionalContext:
  You are starting your first session in this repository.

  Key files to read for project context:
  - CLAUDE.md (project directives and architecture rules)
  - docs/AI_GUIDELINES.md (known gotchas and architecture notes)

  Run /onboard to get a full orientation to the current project state.

  When you encounter something Claude gets wrong, document it in docs/AI_GUIDELINES.md.
  Three minutes of documentation prevents thirty minutes of re-explanation in every future session.
BRIEFING_EOF
`

const gitignoreAppend = `
# Agentic coding
.claude/.initialized
`
