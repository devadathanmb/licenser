package ui

import (
	"os"

	"github.com/charmbracelet/lipgloss"
	"github.com/mattn/go-isatty"
)

var (
	Green  = lipgloss.Color("2")
	Yellow = lipgloss.Color("3")
	Red    = lipgloss.Color("1")
	Cyan   = lipgloss.Color("6")
	Gray   = lipgloss.Color("245")

	PermissionStyle = lipgloss.NewStyle().Foreground(Green)
	ConditionStyle  = lipgloss.NewStyle().Foreground(Yellow)
	LimitationStyle = lipgloss.NewStyle().Foreground(Red)
	BoldStyle       = lipgloss.NewStyle().Bold(true)
	FaintStyle      = lipgloss.NewStyle().Faint(true)
	CyanStyle       = lipgloss.NewStyle().Foreground(Cyan)
)

// IsTTY returns true if stdout is a terminal.
func IsTTY() bool {
	return isatty.IsTerminal(os.Stdout.Fd()) || isatty.IsCygwinTerminal(os.Stdout.Fd())
}

// NoColor returns true if the NO_COLOR env var is set.
func NoColor() bool {
	_, ok := os.LookupEnv("NO_COLOR")
	return ok
}
