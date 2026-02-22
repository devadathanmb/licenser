package ui

import (
	"slices"

	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/lipgloss/table"
	"github.com/devadathanmb/licenser-cli/internal/license"
)

const appliesText = "Yes"

// RenderComparisonTable builds a side-by-side comparison table for the given licenses.
func RenderComparisonTable(licenses []license.License, rules license.Rules) string {
	headers := []string{"Section", "Rule"}
	for _, l := range licenses {
		headers = append(headers, l.SPDXID)
	}

	// lipgloss/table passes HeaderRow (-1) to StyleFunc for the header and
	// 0-based indices for data rows, matching the rows slice directly.
	sections := []struct {
		name    string
		rules   []license.Rule
		tagsFor func(license.License) []string
	}{
		{"Permissions", rules.Permissions, func(l license.License) []string { return l.Permissions }},
		{"Conditions", rules.Conditions, func(l license.License) []string { return l.Conditions }},
		{"Limitations", rules.Limitations, func(l license.License) []string { return l.Limitations }},
	}

	var rows [][]string
	for i, s := range sections {
		rows = appendSectionRows(rows, s.name, s.rules, licenses, s.tagsFor)
		if i < len(sections)-1 {
			rows = append(rows, sectionSeparatorRow(len(licenses)))
		}
	}

	t := table.New().
		Border(lipgloss.RoundedBorder()).
		BorderStyle(lipgloss.NewStyle().Foreground(DarkSlate)).
		Headers(headers...).
		Rows(rows...).
		StyleFunc(func(row, col int) lipgloss.Style {
			base := lipgloss.NewStyle().PaddingLeft(1).PaddingRight(1)

			if row == table.HeaderRow {
				return base.Bold(true).Foreground(Teal)
			}

			// row >= 0 is guaranteed after the HeaderRow early return above.

			if isSectionSeparatorRow(rows[row]) {
				return base.Foreground(SlateGray).Faint(true)
			}

			section := sectionForRow(rows, row)
			sectionColor := colorForSection(section)

			// Section labels in the first column.
			if col == 0 && rows[row][0] != "" {
				return base.Bold(true).Foreground(sectionColor)
			}

			// Color rule labels by their section for visual grouping.
			if col == 1 && rows[row][1] != "" {
				return base.Foreground(sectionColor)
			}

			// Emphasize explicit applicability values.
			if col >= 2 && rows[row][col] == appliesText {
				return base.Bold(true).Foreground(sectionColor)
			}

			return base
		})

	return t.Render()
}

func appendSectionRows(
	rows [][]string,
	section string,
	sectionRules []license.Rule,
	licenses []license.License,
	tagsFor func(license.License) []string,
) [][]string {
	for i, rule := range sectionRules {
		sectionName := ""
		if i == 0 {
			sectionName = section
		}

		row := []string{sectionName, "  " + rule.Label}
		for _, l := range licenses {
			row = append(row, hasTag(tagsFor(l), rule.Tag))
		}
		rows = append(rows, row)
	}

	return rows
}

func sectionSeparatorRow(numLicenses int) []string {
	return make([]string, numLicenses+2)
}

func isSectionSeparatorRow(row []string) bool {
	// Data rows always have "  "+label in the Rule column (index 1); separator rows leave it empty.
	return len(row) > 1 && row[1] == ""
}

func sectionForRow(rows [][]string, row int) string {
	if row < 0 || row >= len(rows) {
		return ""
	}

	for i := row; i >= 0; i-- {
		if rows[i][0] != "" {
			return rows[i][0]
		}
	}

	return ""
}

func colorForSection(section string) lipgloss.Color {
	switch section {
	case "Permissions":
		return Green
	case "Conditions":
		return Amber
	case "Limitations":
		return Red
	default:
		return SlateGray
	}
}

func hasTag(tags []string, tag string) string {
	if slices.Contains(tags, tag) {
		return appliesText
	}
	return ""
}
