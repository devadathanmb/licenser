package cmd

import (
	"fmt"
	"os"

	"github.com/charmbracelet/huh/spinner"
	"github.com/devadathanmb/licenser-cli/internal/cache"
	"github.com/devadathanmb/licenser-cli/internal/license"
	"github.com/devadathanmb/licenser-cli/internal/ui"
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

		var fetchErr error
		err = spinner.New().
			Title("Fetching latest license data...").
			Action(func() {
				fetchErr = cache.FetchLicenses(cmd.Context(), dir)
			}).
			Run()

		if err != nil {
			return err
		}
		if fetchErr != nil {
			return fmt.Errorf("update failed: %w", fetchErr)
		}

		// Load to count
		s, err := license.LoadFromFS(os.DirFS(dir))
		if err != nil {
			return fmt.Errorf("parse updated data: %w", err)
		}

		check := ui.PermissionStyle.Render(ui.IconCheck)
		count := ui.BadgeStyle.Render(fmt.Sprintf("%d", len(s.Licenses)))
		fmt.Fprintf(os.Stderr, "%s Updated! %s licenses available.\n", check, count)
		return nil
	},
}

func init() {
	rootCmd.AddCommand(updateCmd)
}
