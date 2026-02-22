package cmd

import (
	"fmt"

	"github.com/devadathanmb/licenser-cli/internal/ui"
	"github.com/spf13/cobra"
)

var listCmd = &cobra.Command{
	Use:   "list",
	Short: "List all available licenses",
	Example: `  licenser list
  licenser list --json`,
	RunE: func(cmd *cobra.Command, args []string) error {
		licenses := store.VisibleLicenses()

		jsonFlag, _ := cmd.Flags().GetBool("json")
		if jsonFlag {
			type entry struct {
				SPDXID      string `json:"spdx_id"`
				Title       string `json:"title"`
				Description string `json:"description"`
				URL         string `json:"url"`
			}
			entries := make([]entry, len(licenses))
			for i, l := range licenses {
				entries[i] = entry{
					SPDXID:      l.SPDXID,
					Title:       l.Title,
					Description: l.Description,
					URL:         l.URL(),
				}
			}
			return ui.PrintJSON(cmd.OutOrStdout(), entries)
		}

		w := cmd.OutOrStdout()
		for _, l := range licenses {
			if _, err := fmt.Fprintf(w, "%-20s %s\n",
				ui.HeadingStyle.Render(l.SPDXID),
				ui.SecondaryStyle.Render(l.Description),
			); err != nil {
				return fmt.Errorf("write license row for %s: %w", l.SPDXID, err)
			}
		}
		return nil
	},
}

func init() {
	listCmd.Flags().Bool("json", false, "Output as JSON")
	rootCmd.AddCommand(listCmd)
}
