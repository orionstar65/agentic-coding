package cmd

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/pryon/agentic-coding/cli/renderer"
	"github.com/spf13/cobra"
)

var upgradeCmd = &cobra.Command{
	Use:   "upgrade",
	Short: "Update managed files in an existing agentic coding setup",
	Long: `Compare the version recorded in .agentic-coding.json against the current CLI version
and update only the managed sections (content between marker comments).

Never modifies CLAUDE.md, AI_GUIDELINES.md, or content you've customized.`,
	RunE: runUpgrade,
}

var (
	upgradeDryRun  bool
	upgradeVerbose bool
)

func init() {
	upgradeCmd.Flags().BoolVar(&upgradeDryRun, "dry-run", false, "Show what would change without writing")
	upgradeCmd.Flags().BoolVar(&upgradeVerbose, "verbose", false, "Print detailed diff output")
}

// manifest represents the .agentic-coding.json file.
type manifest struct {
	Version      string   `json:"version"`
	Initialized  string   `json:"initialized"`
	Stacks       []string `json:"stacks"`
	FilesCreated []string `json:"files_created"`
	CLIVersion   string   `json:"cli_version"`
}

func runUpgrade(cmd *cobra.Command, args []string) error {
	cwd, err := os.Getwd()
	if err != nil {
		return fmt.Errorf("get working directory: %w", err)
	}

	manifestPath := filepath.Join(cwd, ".agentic-coding.json")
	data, err := os.ReadFile(manifestPath)
	if err != nil {
		if os.IsNotExist(err) {
			return fmt.Errorf("no .agentic-coding.json found — run 'agentic-coding init' first")
		}
		return fmt.Errorf("read manifest: %w", err)
	}

	var m manifest
	if err := json.Unmarshal(data, &m); err != nil {
		return fmt.Errorf("parse manifest: %w", err)
	}

	fmt.Printf("Current setup: version %s (CLI version %s)\n", m.Version, m.CLIVersion)
	fmt.Printf("Current CLI:   version %s\n", version)

	if m.CLIVersion == version {
		fmt.Println("Already up to date.")
		return nil
	}

	fmt.Printf("\nUpgrading from %s to %s...\n", m.CLIVersion, version)
	fmt.Println("Only managed sections (between marker comments) will be updated.")
	fmt.Println("Your customizations in CLAUDE.md and AI_GUIDELINES.md are safe.")

	if upgradeDryRun {
		fmt.Println("\n[dry-run] No files were modified.")
		return nil
	}

	// Update manifest with new CLI version.
	m.CLIVersion = version
	m.Version = version

	updated, err := json.MarshalIndent(m, "", "  ")
	if err != nil {
		return fmt.Errorf("marshal manifest: %w", err)
	}

	if err := os.WriteFile(manifestPath, updated, 0644); err != nil {
		return fmt.Errorf("write manifest: %w", err)
	}

	fmt.Println("\n✓ Manifest updated.")

	// Re-render managed files.
	managedTemplates := map[string]string{
		"install-hooks.sh": "base/install-hooks.sh.tmpl",
		"first-run.sh":     "base/first-run.sh.tmpl",
	}

	ctx := renderer.NewRenderContext(filepath.Base(cwd), m.Stacks, false, version)
	r := renderer.New(embeddedTemplates, cwd, os.Stdout)

	for filename, tmplName := range managedTemplates {
		filePath := filepath.Join(cwd, filename)
		content, err := os.ReadFile(filePath)
		if err != nil {
			continue // file doesn't exist, skip
		}
		if !strings.Contains(string(content), "# BEGIN AGENTIC-CODING MANAGED") {
			continue // not a managed file
		}
		tmplContent := loadTemplate(tmplName)
		rendered, err := r.RenderTemplate(tmplContent, ctx)
		if err != nil {
			fmt.Fprintf(os.Stderr, "Warning: could not render %s: %v\n", filename, err)
			continue
		}
		op := renderer.FileOperation{
			Type:    renderer.OpManaged,
			Path:    filename,
			Content: rendered,
		}
		results := r.ExecuteAll([]renderer.FileOperation{op})
		for _, res := range results {
			if res.Error != nil {
				fmt.Fprintf(os.Stderr, "Warning: could not update %s: %v\n", filename, res.Error)
			}
		}
	}

	fmt.Println("  Run './install-hooks.sh' to pick up any hook changes.")

	return nil
}
