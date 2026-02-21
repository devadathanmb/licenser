package cmd

import (
	"fmt"
	"os"

	"github.com/devadathanmb/licenser-cli/internal/cache"
	"github.com/devadathanmb/licenser-cli/internal/license"
	"github.com/spf13/cobra"
)

var updateCmd = &cobra.Command{
	Use:     "update",
	Short:   "Update license data from GitHub",
	Example: "  licenser update",
	RunE: func(cmd *cobra.Command, args []string) error {
		dir, err := cache.DataDir()
		if err != nil {
			return err
		}

		fmt.Fprintln(os.Stderr, "Fetching latest license data...")

		if err := cache.FetchLicenses(cmd.Context(), dir); err != nil {
			return fmt.Errorf("update failed: %w", err)
		}

		// Load to count
		s, err := license.LoadFromFS(os.DirFS(dir))
		if err != nil {
			return fmt.Errorf("parse updated data: %w", err)
		}

		fmt.Fprintf(os.Stderr, "Updated! %d licenses available.\n", len(s.Licenses))
		return nil
	},
}

func init() {
	rootCmd.AddCommand(updateCmd)
}
