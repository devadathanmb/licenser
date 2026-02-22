package cmd

import (
	"fmt"
	"io"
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

		type errWriter struct {
			w   io.Writer
			err error
		}
		ew := &errWriter{w: cmd.OutOrStdout()}
		writeln := func(args ...any) {
			if ew.err == nil {
				_, ew.err = fmt.Fprintln(ew.w, args...)
			}
		}
		writef := func(format string, args ...any) {
			if ew.err == nil {
				_, ew.err = fmt.Fprintf(ew.w, format, args...)
			}
		}

		// Title, SPDX ID, and choosealicense.com link
		writeln(ui.HeadingStyle.Render(l.Title))
		writef("%s %s\n", ui.SecondaryStyle.Render("SPDX:"), ui.AccentStyle.Render(l.SPDXID))
		writeln(ui.LinkStyle.Render(l.URL()))
		writeln(ui.Divider(40))

		// Description
		writeln(l.Description)
		writeln()

		// How to apply
		if l.How != "" {
			writeln(ui.HeadingStyle.Render("How to apply"))
			writeln(l.How)
			writeln()
		}

		// Note
		if l.Note != "" {
			writeln(ui.HeadingStyle.Render("Note"))
			writeln(l.Note)
			writeln()
		}

		// Rules
		if len(l.Permissions) > 0 || len(l.Conditions) > 0 || len(l.Limitations) > 0 {
			writeln(ui.Divider(40))
		}

		// Permissions
		if len(l.Permissions) > 0 {
			writeln(ui.HeadingStyle.Render("Permissions"))
			for _, tag := range l.Permissions {
				label := resolveRuleLabel(tag, store.Rules.Permissions)
				writef("  %s %s\n", ui.PermissionStyle.Render(ui.IconCheck), ui.PermissionStyle.Render(label))
			}
			writeln()
		}

		// Conditions
		if len(l.Conditions) > 0 {
			writeln(ui.HeadingStyle.Render("Conditions"))
			for _, tag := range l.Conditions {
				label := resolveRuleLabel(tag, store.Rules.Conditions)
				writef("  %s %s\n", ui.ConditionStyle.Render(ui.IconBullet), ui.ConditionStyle.Render(label))
			}
			writeln()
		}

		// Limitations
		if len(l.Limitations) > 0 {
			writeln(ui.HeadingStyle.Render("Limitations"))
			for _, tag := range l.Limitations {
				label := resolveRuleLabel(tag, store.Rules.Limitations)
				writef("  %s %s\n", ui.LimitationStyle.Render(ui.IconCross), ui.LimitationStyle.Render(label))
			}
			writeln()
		}

		// Projects using this license
		if len(l.Using) > 0 {
			writeln(ui.HeadingStyle.Render("Used by"))
			parts := make([]string, 0, len(l.Using))
			for name := range l.Using {
				parts = append(parts, name)
			}
			writef("  %s\n", ui.SecondaryStyle.Render(strings.Join(parts, ", ")))
		}

		if ew.err != nil {
			return fmt.Errorf("write license info: %w", ew.err)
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
