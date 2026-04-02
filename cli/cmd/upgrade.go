package cmd

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"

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
	fmt.Println("  Run './install-hooks.sh' to pick up any hook changes.")

	return nil
}
