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
			return ui.PrintJSON(cmd.OutOrStdout(), licenses)
		}

		fmt.Fprintln(cmd.OutOrStdout(), ui.RenderComparisonTable(licenses, store.Rules))
		return nil
	},
}

func init() {
	compareCmd.Flags().Bool("json", false, "Output as JSON")
	rootCmd.AddCommand(compareCmd)
}
