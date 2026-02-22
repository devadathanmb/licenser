package wizard

import (
	"fmt"
	"io"
	"os"
	"strings"

	"github.com/charmbracelet/huh"
	appctx "github.com/devadathanmb/licenser-cli/internal/context"
	"github.com/devadathanmb/licenser-cli/internal/license"
	"github.com/devadathanmb/licenser-cli/internal/ui"
)

// Run executes the interactive wizard flow.
// It asks questions, recommends licenses, lets the user pick one, and generates it.
func Run(w io.Writer, store *license.Store) error {
	// Step 1: Ask preference questions
	answers, err := askQuestions()
	if err != nil {
		return err
	}

	// Step 2: Get recommendations
	recommendations := Recommend(store, answers)

	// Step 3: Let user pick a license
	chosen, err := pickLicense(recommendations, store)
	if err != nil {
		return err
	}

	// Step 4: Show license details and confirm
	if err := printSummary(w, chosen, store.Rules); err != nil {
		return err
	}

	var confirmed bool
	err = huh.NewForm(
		huh.NewGroup(
			huh.NewConfirm().
				Title("Generate this license?").
				Value(&confirmed),
		),
	).WithTheme(ui.DefaultHuhTheme).Run()
	if err != nil {
		return err
	}
	if !confirmed {
		fmt.Println("Aborted.")
		return nil
	}

	// Step 5: Collect context and generate
	return generateFromWizard(chosen)
}

func askQuestions() (Answers, error) {
	var answers Answers

	err := huh.NewForm(
		huh.NewGroup(
			huh.NewConfirm().
				Title("Do you want a simple, permissive license?").
				Description("Permissive licenses allow others to do almost anything with your code").
				Value(&answers.Permissive),
		),
		huh.NewGroup(
			huh.NewConfirm().
				Title("Should others who modify your code share their changes?").
				Description("This is called 'copyleft' — it requires derivative works to use the same license").
				Value(&answers.Copyleft),
		),
		huh.NewGroup(
			huh.NewConfirm().
				Title("Do you need explicit patent protection?").
				Description("Some licenses include an express grant of patent rights from contributors").
				Value(&answers.PatentUse),
		),
	).WithTheme(ui.DefaultHuhTheme).Run()

	return answers, err
}

func pickLicense(recommendations []license.License, store *license.Store) (*license.License, error) {
	options := make([]huh.Option[string], 0, len(recommendations)+1)
	for _, l := range recommendations {
		label := fmt.Sprintf("%s — %s", l.SPDXID, truncate(l.Description, 60))
		options = append(options, huh.NewOption(label, l.SPDXID))
	}
	options = append(options, huh.NewOption("Browse all licenses...", "_browse"))

	var choice string
	err := huh.NewForm(
		huh.NewGroup(
			huh.NewSelect[string]().
				Title("Recommended licenses").
				Description("Based on your answers, we recommend:").
				Options(options...).
				Value(&choice),
		),
	).WithTheme(ui.DefaultHuhTheme).Run()
	if err != nil {
		return nil, err
	}

	if choice == "_browse" {
		return browseLicenses(store)
	}

	l := store.FindLicense(choice)
	if l == nil {
		return nil, fmt.Errorf("license %q not found", choice)
	}
	return l, nil
}

func browseLicenses(store *license.Store) (*license.License, error) {
	visible := store.VisibleLicenses()
	options := make([]huh.Option[string], len(visible))
	for i, l := range visible {
		label := fmt.Sprintf("%s — %s", l.SPDXID, truncate(l.Description, 60))
		options[i] = huh.NewOption(label, l.SPDXID)
	}

	var choice string
	err := huh.NewForm(
		huh.NewGroup(
			huh.NewSelect[string]().
				Title("All available licenses").
				Options(options...).
				Height(15).
				Value(&choice),
		),
	).WithTheme(ui.DefaultHuhTheme).Run()
	if err != nil {
		return nil, err
	}

	l := store.FindLicense(choice)
	if l == nil {
		return nil, fmt.Errorf("license %q not found", choice)
	}
	return l, nil
}

func printSummary(w io.Writer, l *license.License, rules license.Rules) error {
	type errWriter struct {
		w   io.Writer
		err error
	}
	ew := &errWriter{w: w}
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

	writeln()
	writeln(ui.HeadingStyle.Render(l.Title))
	writeln(ui.LinkStyle.Render(l.URL()))
	writeln()
	writeln(ui.SecondaryStyle.Render(l.Description))
	writeln()

	if len(l.Permissions) > 0 {
		for _, tag := range l.Permissions {
			label := ruleLabelFor(tag, rules.Permissions)
			writef("  %s %s\n", ui.PermissionStyle.Render(ui.IconCheck), ui.PermissionStyle.Render(label))
		}
		writeln()
	}
	if len(l.Conditions) > 0 {
		for _, tag := range l.Conditions {
			label := ruleLabelFor(tag, rules.Conditions)
			writef("  %s %s\n", ui.ConditionStyle.Render(ui.IconBullet), ui.ConditionStyle.Render(label))
		}
		writeln()
	}
	if len(l.Limitations) > 0 {
		for _, tag := range l.Limitations {
			label := ruleLabelFor(tag, rules.Limitations)
			writef("  %s %s\n", ui.LimitationStyle.Render(ui.IconCross), ui.LimitationStyle.Render(label))
		}
		writeln()
	}

	return ew.err
}

func generateFromWizard(l *license.License) error {
	info := appctx.Detect()

	var author, email string
	author = info.Author
	email = info.Email

	err := huh.NewForm(
		huh.NewGroup(
			huh.NewInput().
				Title("Copyright holder name").
				Value(&author),
			huh.NewInput().
				Title("Email (optional)").
				Value(&email),
		),
	).WithTheme(ui.DefaultHuhTheme).Run()
	if err != nil {
		return err
	}

	vars := map[string]string{
		"year":     info.Year,
		"fullname": author,
		"email":    email,
		"project":  info.ProjectName,
	}

	body := license.ReplacePlaceholders(l.Body, vars)
	output := "LICENSE"

	if _, err := os.Stat(output); err == nil {
		var overwrite bool
		err := huh.NewForm(
			huh.NewGroup(
				huh.NewConfirm().
					Title("LICENSE file already exists. Overwrite?").
					Value(&overwrite),
			),
		).WithTheme(ui.DefaultHuhTheme).Run()
		if err != nil {
			return err
		}
		if !overwrite {
			fmt.Println("Aborted.")
			return nil
		}
	}

	if err := os.WriteFile(output, []byte(body+"\n"), 0o644); err != nil {
		return fmt.Errorf("write %s: %w", output, err)
	}

	fmt.Fprintf(os.Stderr, "Created %s (%s)\n", output, l.Title)
	return nil
}

func ruleLabelFor(tag string, rules []license.Rule) string {
	for _, r := range rules {
		if r.Tag == tag {
			return r.Label
		}
	}
	return tag
}

func truncate(s string, max int) string {
	s = strings.ReplaceAll(s, "\n", " ")
	if len(s) <= max {
		return s
	}
	return s[:max-3] + "..."
}
