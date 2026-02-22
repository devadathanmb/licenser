package cmd

import (
	"fmt"
	"strings"

	"github.com/devadathanmb/licenser-cli/internal/license"
	"github.com/devadathanmb/licenser-cli/internal/ui"
	"github.com/spf13/cobra"
)

var infoCmd = &cobra.Command{
	Use:   "info <license>",
	Short: "Display detailed information about a license",
	Args:  cobra.ExactArgs(1),
	Example: `  licenser info mit
  licenser info apache-2.0 --json`,
	RunE: func(cmd *cobra.Command, args []string) error {
		l := store.FindLicense(args[0])
		if l == nil {
			return fmt.Errorf("license %q not found. Run 'licenser list' to see available licenses", args[0])
		}

		jsonFlag, _ := cmd.Flags().GetBool("json")
		if jsonFlag {
			type licenseJSON struct {
				*license.License
				URL string `json:"url"`
			}
			return ui.PrintJSON(cmd.OutOrStdout(), licenseJSON{License: l, URL: l.URL()})
		}

		w := cmd.OutOrStdout()

		// Title, SPDX ID, and choosealicense.com link
		fmt.Fprintln(w, ui.HeadingStyle.Render(l.Title))
		fmt.Fprintf(w, "%s %s\n", ui.SecondaryStyle.Render("SPDX:"), ui.AccentStyle.Render(l.SPDXID))
		fmt.Fprintln(w, ui.LinkStyle.Render(l.URL()))
		fmt.Fprintln(w, ui.Divider(40))

		// Description
		fmt.Fprintln(w, l.Description)
		fmt.Fprintln(w)

		// How to apply
		if l.How != "" {
			fmt.Fprintln(w, ui.HeadingStyle.Render("How to apply"))
			fmt.Fprintln(w, l.How)
			fmt.Fprintln(w)
		}

		// Note
		if l.Note != "" {
			fmt.Fprintln(w, ui.HeadingStyle.Render("Note"))
			fmt.Fprintln(w, l.Note)
			fmt.Fprintln(w)
		}

		// Rules
		if len(l.Permissions) > 0 || len(l.Conditions) > 0 || len(l.Limitations) > 0 {
			fmt.Fprintln(w, ui.Divider(40))
		}

		// Permissions
		if len(l.Permissions) > 0 {
			fmt.Fprintln(w, ui.HeadingStyle.Render("Permissions"))
			for _, tag := range l.Permissions {
				label := resolveRuleLabel(tag, store.Rules.Permissions)
				fmt.Fprintf(w, "  %s %s\n", ui.PermissionStyle.Render("✓"), ui.PermissionStyle.Render(label))
			}
			fmt.Fprintln(w)
		}

		// Conditions
		if len(l.Conditions) > 0 {
			fmt.Fprintln(w, ui.HeadingStyle.Render("Conditions"))
			for _, tag := range l.Conditions {
				label := resolveRuleLabel(tag, store.Rules.Conditions)
				fmt.Fprintf(w, "  %s %s\n", ui.ConditionStyle.Render("●"), ui.ConditionStyle.Render(label))
			}
			fmt.Fprintln(w)
		}

		// Limitations
		if len(l.Limitations) > 0 {
			fmt.Fprintln(w, ui.HeadingStyle.Render("Limitations"))
			for _, tag := range l.Limitations {
				label := resolveRuleLabel(tag, store.Rules.Limitations)
				fmt.Fprintf(w, "  %s %s\n", ui.LimitationStyle.Render("✗"), ui.LimitationStyle.Render(label))
			}
			fmt.Fprintln(w)
		}

		// Projects using this license
		if len(l.Using) > 0 {
			fmt.Fprintln(w, ui.HeadingStyle.Render("Used by"))
			parts := make([]string, 0, len(l.Using))
			for name := range l.Using {
				parts = append(parts, name)
			}
			fmt.Fprintf(w, "  %s\n", ui.SecondaryStyle.Render(strings.Join(parts, ", ")))
		}

		return nil
	},
}

func resolveRuleLabel(tag string, rules []license.Rule) string {
	for _, r := range rules {
		if r.Tag == tag {
			return r.Label
		}
	}
	return tag
}

func init() {
	infoCmd.Flags().Bool("json", false, "Output as JSON")
	rootCmd.AddCommand(infoCmd)
}
