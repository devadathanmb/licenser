package cmd

import (
	"bufio"
	"fmt"
	"os"
	"strings"

	appctx "github.com/devadathanmb/licenser-cli/internal/context"
	"github.com/devadathanmb/licenser-cli/internal/license"
	"github.com/devadathanmb/licenser-cli/internal/ui"
	"github.com/spf13/cobra"
)

var generateCmd = &cobra.Command{
	Use:   "generate <license>",
	Short: "Generate a LICENSE file",
	Args:  cobra.ExactArgs(1),
	Example: `  licenser generate mit
  licenser generate mit --author "Jane Doe" --year 2026
  licenser generate apache-2.0 --stdout
  licenser generate mit -o LICENSE.md --force`,
	RunE: func(cmd *cobra.Command, args []string) error {
		l := store.FindLicense(args[0])
		if l == nil {
			return fmt.Errorf("license %q not found. Run 'licenser list' to see available licenses", args[0])
		}

		// Build template variables from flags + auto-detection
		info := appctx.Detect()
		vars := buildVars(cmd, info)

		body := license.ReplacePlaceholders(l.Body, vars)

		// --stdout: print and exit
		stdoutFlag, _ := cmd.Flags().GetBool("stdout")
		if stdoutFlag {
			w := cmd.OutOrStdout()
			if _, err := fmt.Fprint(w, body); err != nil {
				return fmt.Errorf("write license body: %w", err)
			}
			if !strings.HasSuffix(body, "\n") {
				if _, err := fmt.Fprintln(w); err != nil {
					return fmt.Errorf("write trailing newline: %w", err)
				}
			}
			return nil
		}

		output, _ := cmd.Flags().GetString("output")
		forceFlag, _ := cmd.Flags().GetBool("force")

		// Check if file exists and prompt for overwrite
		if _, err := os.Stat(output); err == nil && !forceFlag {
			if !ui.IsTTY() {
				return fmt.Errorf("%s already exists. Use --force to overwrite", output)
			}
			if _, err := fmt.Fprintf(cmd.ErrOrStderr(), "%s already exists. Overwrite? [y/N] ", output); err != nil {
				return fmt.Errorf("write overwrite prompt: %w", err)
			}
			reader := bufio.NewReader(os.Stdin)
			answer, _ := reader.ReadString('\n')
			answer = strings.TrimSpace(strings.ToLower(answer))
			if answer != "y" && answer != "yes" {
				if _, err := fmt.Fprintln(cmd.ErrOrStderr(), "Aborted."); err != nil {
					return fmt.Errorf("write abort message: %w", err)
				}
				return nil
			}
		}

		if err := os.WriteFile(output, []byte(body+"\n"), 0o644); err != nil {
			return fmt.Errorf("write %s: %w", output, err)
		}

		if _, err := fmt.Fprintf(cmd.ErrOrStderr(), "Created %s (%s)\n", output, l.Title); err != nil {
			return fmt.Errorf("write creation message: %w", err)
		}
		if _, err := fmt.Fprintf(cmd.ErrOrStderr(), "More info: %s\n", l.URL()); err != nil {
			return fmt.Errorf("write metadata message: %w", err)
		}
		return nil
	},
}

func buildVars(cmd *cobra.Command, info appctx.Info) map[string]string {
	vars := map[string]string{
		"year":     info.Year,
		"fullname": info.Author,
		"email":    info.Email,
		"project":  info.ProjectName,
	}

	// Flags override auto-detected values
	if v, _ := cmd.Flags().GetString("author"); v != "" {
		vars["fullname"] = v
	}
	if v, _ := cmd.Flags().GetString("email"); v != "" {
		vars["email"] = v
	}
	if v, _ := cmd.Flags().GetString("year"); v != "" {
		vars["year"] = v
	}
	if v, _ := cmd.Flags().GetString("project"); v != "" {
		vars["project"] = v
	}
	return vars
}

func init() {
	generateCmd.Flags().StringP("author", "a", "", "Copyright holder name")
	generateCmd.Flags().StringP("email", "e", "", "Copyright holder email")
	generateCmd.Flags().StringP("year", "y", "", "Copyright year")
	generateCmd.Flags().StringP("project", "p", "", "Project name")
	generateCmd.Flags().StringP("output", "o", "LICENSE", "Output file path")
	generateCmd.Flags().Bool("stdout", false, "Print to stdout instead of writing a file")
	generateCmd.Flags().BoolP("force", "f", false, "Overwrite existing file without prompting")
	rootCmd.AddCommand(generateCmd)
}
