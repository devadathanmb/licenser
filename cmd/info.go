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
		writeln := func(args ...any) error {
			_, err := fmt.Fprintln(w, args...)
			return err
		}
		writef := func(format string, args ...any) error {
			_, err := fmt.Fprintf(w, format, args...)
			return err
		}

		// Title, SPDX ID, and choosealicense.com link
		if err := writeln(ui.HeadingStyle.Render(l.Title)); err != nil {
			return fmt.Errorf("write title: %w", err)
		}
		if err := writef("%s %s\n", ui.SecondaryStyle.Render("SPDX:"), ui.AccentStyle.Render(l.SPDXID)); err != nil {
			return fmt.Errorf("write spdx ID: %w", err)
		}
		if err := writeln(ui.LinkStyle.Render(l.URL())); err != nil {
			return fmt.Errorf("write license URL: %w", err)
		}
		if err := writeln(ui.Divider(40)); err != nil {
			return fmt.Errorf("write divider: %w", err)
		}

		// Description
		if err := writeln(l.Description); err != nil {
			return fmt.Errorf("write description: %w", err)
		}
		if err := writeln(); err != nil {
			return fmt.Errorf("write spacing: %w", err)
		}

		// How to apply
		if l.How != "" {
			if err := writeln(ui.HeadingStyle.Render("How to apply")); err != nil {
				return fmt.Errorf("write how-to heading: %w", err)
			}
			if err := writeln(l.How); err != nil {
				return fmt.Errorf("write how-to text: %w", err)
			}
			if err := writeln(); err != nil {
				return fmt.Errorf("write spacing: %w", err)
			}
		}

		// Note
		if l.Note != "" {
			if err := writeln(ui.HeadingStyle.Render("Note")); err != nil {
				return fmt.Errorf("write note heading: %w", err)
			}
			if err := writeln(l.Note); err != nil {
				return fmt.Errorf("write note text: %w", err)
			}
			if err := writeln(); err != nil {
				return fmt.Errorf("write spacing: %w", err)
			}
		}

		// Rules
		if len(l.Permissions) > 0 || len(l.Conditions) > 0 || len(l.Limitations) > 0 {
			if err := writeln(ui.Divider(40)); err != nil {
				return fmt.Errorf("write rules divider: %w", err)
			}
		}

		// Permissions
		if len(l.Permissions) > 0 {
			if err := writeln(ui.HeadingStyle.Render("Permissions")); err != nil {
				return fmt.Errorf("write permissions heading: %w", err)
			}
			for _, tag := range l.Permissions {
				label := resolveRuleLabel(tag, store.Rules.Permissions)
				if err := writef("  %s %s\n", ui.PermissionStyle.Render("✓"), ui.PermissionStyle.Render(label)); err != nil {
					return fmt.Errorf("write permission %s: %w", tag, err)
				}
			}
			if err := writeln(); err != nil {
				return fmt.Errorf("write spacing: %w", err)
			}
		}

		// Conditions
		if len(l.Conditions) > 0 {
			if err := writeln(ui.HeadingStyle.Render("Conditions")); err != nil {
				return fmt.Errorf("write conditions heading: %w", err)
			}
			for _, tag := range l.Conditions {
				label := resolveRuleLabel(tag, store.Rules.Conditions)
				if err := writef("  %s %s\n", ui.ConditionStyle.Render("●"), ui.ConditionStyle.Render(label)); err != nil {
					return fmt.Errorf("write condition %s: %w", tag, err)
				}
			}
			if err := writeln(); err != nil {
				return fmt.Errorf("write spacing: %w", err)
			}
		}

		// Limitations
		if len(l.Limitations) > 0 {
			if err := writeln(ui.HeadingStyle.Render("Limitations")); err != nil {
				return fmt.Errorf("write limitations heading: %w", err)
			}
			for _, tag := range l.Limitations {
				label := resolveRuleLabel(tag, store.Rules.Limitations)
				if err := writef("  %s %s\n", ui.LimitationStyle.Render("✗"), ui.LimitationStyle.Render(label)); err != nil {
					return fmt.Errorf("write limitation %s: %w", tag, err)
				}
			}
			if err := writeln(); err != nil {
				return fmt.Errorf("write spacing: %w", err)
			}
		}

		// Projects using this license
		if len(l.Using) > 0 {
			if err := writeln(ui.HeadingStyle.Render("Used by")); err != nil {
				return fmt.Errorf("write used-by heading: %w", err)
			}
			parts := make([]string, 0, len(l.Using))
			for name := range l.Using {
				parts = append(parts, name)
			}
			if err := writef("  %s\n", ui.SecondaryStyle.Render(strings.Join(parts, ", "))); err != nil {
				return fmt.Errorf("write used-by list: %w", err)
			}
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
