package cmd

import (
	"bufio"
	"encoding/json"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"time"

	"bitbucket.org/pryoninc/agentic-coding/cli/detector"
	"bitbucket.org/pryoninc/agentic-coding/cli/renderer"
	"github.com/spf13/cobra"
)

var embeddedTemplates fs.FS

// SetTemplateFS is called from main to inject the embedded template filesystem.
func SetTemplateFS(f fs.FS) {
	embeddedTemplates = f
}

func loadTemplate(name string) string {
	data, err := fs.ReadFile(embeddedTemplates, "templates/"+name)
	if err != nil {
		panic("missing embedded template: " + name + ": " + err.Error())
	}
	return string(data)
}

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

	// Check for Cursor migration (before existing setup check per spec flow order).
	if _, err := os.Stat(filepath.Join(cwd, ".cursorrules")); err == nil {
		fmt.Println()
		fmt.Println("  Cursor detected (.cursorrules found)")
		fmt.Println("  See docs/cursor-migration.md for migration guidance.")
		fmt.Println()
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

	// Build operations from templates.
	ops, err := buildOperations(stacks)
	if err != nil {
		return err
	}

	// Create renderer.
	stackNames := make([]string, len(stacks))
	for i, s := range stacks {
		stackNames[i] = string(s)
	}

	ctx := renderer.NewRenderContext(cwd, stackNames, flagMonoRepo, version)
	r := renderer.New(embeddedTemplates, cwd, os.Stdout)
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

	promptStarterPack()
	printNextSteps()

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

func buildOperations(stacks []detector.Stack) ([]renderer.FileOperation, error) {
	ops := baseOperations()

	for _, s := range stacks {
		stackOps := stackOperations(s)
		ops = append(ops, stackOps...)
	}

	return ops, nil
}

// baseOperations returns operations that apply to all stacks.
func baseOperations() []renderer.FileOperation {
	return []renderer.FileOperation{
		{
			Type:    renderer.OpCreate,
			Path:    "CLAUDE.md",
			Content: loadTemplate("base/CLAUDE.md.tmpl"),
		},
		{
			Type:    renderer.OpCreate,
			Path:    "docs/AI_GUIDELINES.md",
			Content: loadTemplate("base/AI_GUIDELINES.md.tmpl"),
		},
		{
			Type:    renderer.OpCreate,
			Path:    ".claude/commands/onboard.md",
			Content: loadTemplate("base/onboard.md.tmpl"),
		},
		{
			Type:    renderer.OpCreate,
			Path:    ".claude/commands/sync-docs.md",
			Content: loadTemplate("base/sync-docs.md.tmpl"),
		},
		{
			Type:    renderer.OpCreate,
			Path:    ".claude/first-run-briefing.md",
			Content: loadTemplate("base/first-run-briefing.md.tmpl"),
		},
		{
			Type:    renderer.OpCreate,
			Path:    "install-hooks.sh",
			Content: loadTemplate("base/install-hooks.sh.tmpl"),
		},
		{
			Type:    renderer.OpCreate,
			Path:    "first-run.sh",
			Content: loadTemplate("base/first-run.sh.tmpl"),
		},
		{
			Type:    renderer.OpInject,
			Path:    ".gitignore",
			Content: loadTemplate("base/gitignore-append.tmpl"),
			SkipIf:  ".claude/.initialized",
		},
	}
}

// stackOperations returns operations specific to a detected stack.
func stackOperations(s detector.Stack) []renderer.FileOperation {
	stack := string(s)
	var ops []renderer.FileOperation

	claudePartial := "templates/" + stack + "/CLAUDE.md.partial.tmpl"
	if content, err := fs.ReadFile(embeddedTemplates, claudePartial); err == nil {
		ops = append(ops, renderer.FileOperation{
			Type:    renderer.OpInject,
			Path:    "CLAUDE.md",
			Content: "\n" + string(content),
			SkipIf:  "## " + capitalize(stack) + " Rules",
		})
	}

	guidelinesPartial := "templates/" + stack + "/AI_GUIDELINES.md.partial.tmpl"
	if content, err := fs.ReadFile(embeddedTemplates, guidelinesPartial); err == nil {
		ops = append(ops, renderer.FileOperation{
			Type:    renderer.OpInject,
			Path:    "docs/AI_GUIDELINES.md",
			Content: "\n" + string(content),
			SkipIf:  "## " + capitalize(stack) + " Gotchas",
		})
	}

	preCommit := "templates/" + stack + "/pre-commit-check.sh.tmpl"
	if content, err := fs.ReadFile(embeddedTemplates, preCommit); err == nil {
		ops = append(ops, renderer.FileOperation{
			Type:    renderer.OpCreate,
			Path:    "pre-commit-check.sh",
			Content: string(content),
		})
	}

	return ops
}

func capitalize(s string) string {
	if s == "" {
		return s
	}
	// Handle known stacks with non-trivial capitalization
	switch s {
	case "typescript":
		return "TypeScript"
	case "python":
		return "Python"
	case "go":
		return "Go"
	case "terraform":
		return "Terraform"
	case "ml":
		return "ML"
	default:
		return strings.ToUpper(s[:1]) + s[1:]
	}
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
	fmt.Print("Install the Pryon agentic coding starter pack? (requires pryoninc/claude-shared) [y/N] ")

	reader := bufio.NewReader(os.Stdin)
	input, _ := reader.ReadString('\n')
	input = strings.TrimSpace(strings.ToLower(input))

	if input != "y" && input != "yes" {
		return
	}

	fmt.Println()
	fmt.Println("Run:")
	fmt.Println("  claude plugin marketplace add git@bitbucket.org:pryoninc/claude-shared.git")
	fmt.Println("  claude plugin install pryon-baseline")
}

