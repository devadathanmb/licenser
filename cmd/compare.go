package cmd

import (
	"fmt"

	"github.com/devadathanmb/licenser-cli/internal/license"
	"github.com/devadathanmb/licenser-cli/internal/ui"
	"github.com/spf13/cobra"
)

var compareCmd = &cobra.Command{
	Use:   "compare <license1> <license2> [license3]",
	Short: "Compare 2-3 licenses side by side",
	Args:  cobra.RangeArgs(2, 3),
	Example: `  licenser compare mit apache-2.0
  licenser compare mit apache-2.0 gpl-3.0
  licenser compare mit apache-2.0 --json`,
	RunE: func(cmd *cobra.Command, args []string) error {
		var licenses []license.License
		for _, arg := range args {
			l := store.FindLicense(arg)
			if l == nil {
				return fmt.Errorf("license %q not found. Run 'licenser list' to see available licenses", arg)
			}
			licenses = append(licenses, *l)
		}

		jsonFlag, _ := cmd.Flags().GetBool("json")
		if jsonFlag {
			type licenseJSON struct {
				*license.License
				URL string `json:"url"`
			}
			entries := make([]licenseJSON, len(licenses))
			for i := range licenses {
				entries[i] = licenseJSON{License: &licenses[i], URL: licenses[i].URL()}
			}
			return ui.PrintJSON(cmd.OutOrStdout(), entries)
		}

		w := cmd.OutOrStdout()
		if _, err := fmt.Fprintln(w, ui.RenderComparisonTable(licenses, store.Rules)); err != nil {
			return fmt.Errorf("write comparison table: %w", err)
		}
		for _, l := range licenses {
			if _, err := fmt.Fprintf(w, "%s: %s\n", ui.HeadingStyle.Render(l.SPDXID), ui.LinkStyle.Render(l.URL())); err != nil {
				return fmt.Errorf("write license URL for %s: %w", l.SPDXID, err)
			}
		}
		return nil
	},
}

func init() {
	compareCmd.Flags().Bool("json", false, "Output as JSON")
	rootCmd.AddCommand(compareCmd)
}
