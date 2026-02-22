package cmd

import (
	"fmt"

	"github.com/devadathanmb/licenser-cli/internal/ui"
	"github.com/spf13/cobra"
)

var searchCmd = &cobra.Command{
	Use:   "search",
	Short: "Search licenses by criteria",
	Example: `  licenser search --permits commercial-use
  licenser search --permits patent-use --no-requires disclose-source
  licenser search --forbids trademark-use --json`,
	RunE: func(cmd *cobra.Command, args []string) error {
		permits, _ := cmd.Flags().GetStringSlice("permits")
		requires, _ := cmd.Flags().GetStringSlice("requires")
		forbids, _ := cmd.Flags().GetStringSlice("forbids")
		noRequires, _ := cmd.Flags().GetStringSlice("no-requires")

		results := store.Search(permits, requires, forbids, noRequires)

		if len(results) == 0 {
			if _, err := fmt.Fprintln(cmd.ErrOrStderr(), "No licenses match your criteria."); err != nil {
				return fmt.Errorf("write empty-result message: %w", err)
			}
			return nil
		}

		jsonFlag, _ := cmd.Flags().GetBool("json")
		if jsonFlag {
			type entry struct {
				SPDXID      string `json:"spdx_id"`
				Title       string `json:"title"`
				Description string `json:"description"`
				URL         string `json:"url"`
			}
			entries := make([]entry, len(results))
			for i, l := range results {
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
		if _, err := fmt.Fprintf(w, "%s\n\n", ui.BadgeStyle.Render(fmt.Sprintf("Found %d license(s)", len(results)))); err != nil {
			return fmt.Errorf("write search summary: %w", err)
		}
		for _, l := range results {
			if _, err := fmt.Fprintf(w, "%-20s %s\n",
				ui.HeadingStyle.Render(l.SPDXID),
				ui.SecondaryStyle.Render(l.Description),
			); err != nil {
				return fmt.Errorf("write search row for %s: %w", l.SPDXID, err)
			}
		}
		return nil
	},
}

func init() {
	searchCmd.Flags().StringSlice("permits", nil, "Filter by permission tag (e.g., commercial-use, patent-use)")
	searchCmd.Flags().StringSlice("requires", nil, "Filter by condition tag (e.g., disclose-source, same-license)")
	searchCmd.Flags().StringSlice("forbids", nil, "Filter by limitation tag (e.g., trademark-use)")
	searchCmd.Flags().StringSlice("no-requires", nil, "Exclude licenses with this condition tag")
	searchCmd.Flags().Bool("json", false, "Output as JSON")
	rootCmd.AddCommand(searchCmd)
}
