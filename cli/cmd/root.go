package cmd

import (
	"fmt"
	"os"

	"github.com/spf13/cobra"
)

var version = "dev"

// rootCmd is the top-level CLI command.
var rootCmd = &cobra.Command{
	Use:   "agentic-coding",
	Short: "Bootstrap any repo for agentic coding with one command",
	Long: `agentic-coding makes any repository AI-ready by detecting your tech stack,
generating CLAUDE.md and AI_GUIDELINES.md templates, and installing the
slash commands and hooks that make agentic coding compound over time.

Run 'agentic-coding init' in any repository to get started.`,
	Version: version,
}

// Execute runs the root command.
func Execute(v string) {
	version = v
	rootCmd.Version = v

	if err := rootCmd.Execute(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func init() {
	rootCmd.AddCommand(initCmd)
	rootCmd.AddCommand(upgradeCmd)
}
