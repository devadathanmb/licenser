package cmd

import (
	"fmt"
	"os"

	"github.com/devadathanmb/licenser-cli/internal/cache"
	"github.com/devadathanmb/licenser-cli/internal/license"
	"github.com/devadathanmb/licenser-cli/internal/ui"
	"github.com/devadathanmb/licenser-cli/internal/wizard"
	"github.com/spf13/cobra"
)

var store *license.Store

var rootCmd = &cobra.Command{
	Use:   "licenser",
	Short: "A CLI tool for choosing and generating software licenses",
	Long:  "A fast, interactive CLI tool that helps developers choose and generate software licenses for their projects.",
	RunE: func(cmd *cobra.Command, args []string) error {
		if !ui.IsTTY() {
			return cmd.Help()
		}
		return wizard.Run(cmd.OutOrStdout(), store)
	},
	PersistentPreRunE: func(cmd *cobra.Command, args []string) error {
		// These commands don't need the license store
		switch cmd.Name() {
		case "update", "completion", "help":
			return nil
		}

		dir, err := cache.EnsureData(cmd.Context())
		if err != nil {
			return fmt.Errorf("failed to load license data: %w\nRun 'licenser update' to fetch license data", err)
		}

		s, err := license.LoadFromFS(os.DirFS(dir))
		if err != nil {
			return fmt.Errorf("failed to parse license data: %w", err)
		}
		store = s

		// Print staleness hint to stderr so it doesn't interfere with piped output
		if cache.IsStale(dir) {
			fmt.Fprintln(os.Stderr, "Hint: License data is outdated. Run 'licenser update' to refresh.")
		}

		return nil
	},
}

// RootCmd returns the root cobra.Command for testing.
func RootCmd() *cobra.Command {
	return rootCmd
}

// Execute runs the root command.
func Execute() error {
	return rootCmd.Execute()
}
