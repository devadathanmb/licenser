package ui

import (
	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/lipgloss/table"
	"github.com/devadathanmb/licenser-cli/internal/license"
)

const checkMark = "\u2713"

// RenderComparisonTable builds a side-by-side comparison table for the given licenses.
func RenderComparisonTable(licenses []license.License, rules license.Rules) string {
	headers := []string{"Rule"}
	for _, l := range licenses {
		headers = append(headers, l.SPDXID)
	}

	var rows [][]string

	// Permissions section
	rows = append(rows, sectionHeader("Permissions", len(licenses)))
	for _, rule := range rules.Permissions {
		row := []string{rule.Label}
		for _, l := range licenses {
			row = append(row, hasTag(l.Permissions, rule.Tag))
		}
		rows = append(rows, row)
	}

	// Conditions section
	rows = append(rows, sectionHeader("Conditions", len(licenses)))
	for _, rule := range rules.Conditions {
		row := []string{rule.Label}
		for _, l := range licenses {
			row = append(row, hasTag(l.Conditions, rule.Tag))
		}
		rows = append(rows, row)
	}

	// Limitations section
	rows = append(rows, sectionHeader("Limitations", len(licenses)))
	for _, rule := range rules.Limitations {
		row := []string{rule.Label}
		for _, l := range licenses {
			row = append(row, hasTag(l.Limitations, rule.Tag))
		}
		rows = append(rows, row)
	}

	t := table.New().
		Border(lipgloss.RoundedBorder()).
		BorderStyle(lipgloss.NewStyle().Foreground(Gray)).
		Headers(headers...).
		Rows(rows...).
		StyleFunc(func(row, col int) lipgloss.Style {
			base := lipgloss.NewStyle().PaddingLeft(1).PaddingRight(1)

			if row == table.HeaderRow {
				return base.Bold(true).Foreground(Cyan)
			}

			// Section header rows
			if col == 0 && row > 0 && isSectionHeader(rows[row-1]) {
				return base.Bold(true)
			}

			// Color the checkmarks based on section
			if col > 0 && row > 0 {
				cell := rows[row-1][col]
				if cell == checkMark {
					section := findSection(rows, row-1)
					switch section {
					case "Permissions":
						return base.Foreground(Green)
					case "Conditions":
						return base.Foreground(Yellow)
					case "Limitations":
						return base.Foreground(Red)
					}
				}
			}

			return base
		})

	return t.Render()
}

func sectionHeader(name string, numLicenses int) []string {
	row := make([]string, numLicenses+1)
	row[0] = name
	return row
}

func isSectionHeader(row []string) bool {
	if len(row) < 2 {
		return false
	}
	for _, cell := range row[1:] {
		if cell != "" {
			return false
		}
	}
	return row[0] != ""
}

func hasTag(tags []string, tag string) string {
	for _, t := range tags {
		if t == tag {
			return checkMark
		}
	}
	return ""
}

func findSection(rows [][]string, idx int) string {
	for i := idx; i >= 0; i-- {
		if isSectionHeader(rows[i]) {
			return rows[i][0]
		}
	}
	return ""
}
