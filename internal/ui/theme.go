package ui

import (
	"os"
	"strings"

	"github.com/charmbracelet/huh"
	"github.com/charmbracelet/lipgloss"
	"github.com/mattn/go-isatty"
)

// ── GitHub Primer Dark palette ───────────────────────────────────

var (
	Blue       = lipgloss.Color("#58A6FF")
	Green      = lipgloss.Color("#3FB950")
	Amber      = lipgloss.Color("#D29922")
	Red        = lipgloss.Color("#F85149")
	White      = lipgloss.Color("#E6EDF3")
	MutedGray  = lipgloss.Color("#8B949E")
	SubtleGray = lipgloss.Color("#6E7681")
	BorderGray = lipgloss.Color("#30363D")
	FgDefault  = lipgloss.Color("#C9D1D9")
	DeepSlate  = lipgloss.Color("#21262D")
	Ink        = lipgloss.Color("#0D1117")
)

// ── Lipgloss styles ───────────────────────────────────────────────

var (
	// HeadingStyle for section headers and emphasis.
	HeadingStyle = lipgloss.NewStyle().Bold(true).Foreground(White)

	// AccentStyle for links, SPDX IDs, URLs.
	AccentStyle = lipgloss.NewStyle().Foreground(Blue)

	// LinkStyle for clickable URLs — accent + underline.
	LinkStyle = lipgloss.NewStyle().Foreground(Blue).Underline(true)

	// SecondaryStyle for descriptions, hints, and secondary text.
	SecondaryStyle = lipgloss.NewStyle().Foreground(MutedGray)

	// PermissionStyle for permission tags (green).
	PermissionStyle = lipgloss.NewStyle().Foreground(Green)

	// ConditionStyle for condition tags (amber).
	ConditionStyle = lipgloss.NewStyle().Foreground(Amber)

	// LimitationStyle for limitation tags (red).
	LimitationStyle = lipgloss.NewStyle().Foreground(Red)

	// DividerStyle for section separators.
	DividerStyle = lipgloss.NewStyle().Foreground(SubtleGray)

	// BadgeStyle for count badges and highlighted inline text.
	BadgeStyle = lipgloss.NewStyle().Bold(true).Foreground(Blue)
)

// ── Icons ─────────────────────────────────────────────────────────

const (
	IconCheck  = "✓"
	IconCross  = "✗"
	IconBullet = "●"
	IconDot    = "•"
	IconArrow  = "▸"
)

// ── Helpers ───────────────────────────────────────────────────────

// Divider returns a styled horizontal rule of the given width.
func Divider(width int) string {
	return DividerStyle.Render(strings.Repeat("─", width))
}

// IsTTY returns true if stdout is a terminal.
func IsTTY() bool {
	return isatty.IsTerminal(os.Stdout.Fd()) || isatty.IsCygwinTerminal(os.Stdout.Fd())
}

// NoColor returns true if the NO_COLOR env var is set.
func NoColor() bool {
	_, ok := os.LookupEnv("NO_COLOR")
	return ok
}

// ── Huh theme ─────────────────────────────────────────────────────

const (
	buttonPaddingHorizontal = 2
	buttonPaddingVertical   = 0
)

var DefaultHuhTheme = createHuhTheme()

// createHuhTheme returns a custom huh.Theme using the GitHub Primer Dark palette.
func createHuhTheme() *huh.Theme {
	t := huh.ThemeBase()

	button := lipgloss.NewStyle().
		Padding(buttonPaddingVertical, buttonPaddingHorizontal).
		MarginRight(1)

	// Focused field styles
	t.Focused.Base = t.Focused.Base.BorderForeground(Blue)
	t.Focused.Card = t.Focused.Base
	t.Focused.Title = t.Focused.Title.Foreground(White).Bold(true)
	t.Focused.NoteTitle = t.Focused.NoteTitle.Foreground(White).Bold(true).MarginBottom(1)
	t.Focused.Description = t.Focused.Description.Foreground(MutedGray)
	t.Focused.ErrorIndicator = t.Focused.ErrorIndicator.Foreground(Red)
	t.Focused.SelectSelector = t.Focused.SelectSelector.Foreground(Blue).SetString(IconArrow + " ")
	t.Focused.NextIndicator = t.Focused.NextIndicator.Foreground(Blue)
	t.Focused.PrevIndicator = t.Focused.PrevIndicator.Foreground(Blue)
	t.Focused.Option = t.Focused.Option.Foreground(MutedGray)
	t.Focused.MultiSelectSelector = t.Focused.MultiSelectSelector.Foreground(Blue).SetString(IconArrow + " ")
	t.Focused.SelectedOption = t.Focused.SelectedOption.Foreground(Green)
	t.Focused.SelectedPrefix = lipgloss.NewStyle().Foreground(Green).SetString(IconCheck + " ")
	t.Focused.UnselectedPrefix = lipgloss.NewStyle().Foreground(MutedGray).SetString(IconDot + " ")
	t.Focused.UnselectedOption = t.Focused.UnselectedOption.Foreground(MutedGray)
	t.Focused.FocusedButton = button.Foreground(Ink).Background(Blue).Bold(true)
	t.Focused.BlurredButton = button.Foreground(MutedGray).Background(DeepSlate)
	t.Focused.Next = t.Focused.FocusedButton

	t.Focused.TextInput.Cursor = t.Focused.TextInput.Cursor.Foreground(Blue)
	t.Focused.TextInput.Placeholder = t.Focused.TextInput.Placeholder.Foreground(SubtleGray)
	t.Focused.TextInput.Prompt = t.Focused.TextInput.Prompt.Foreground(Blue)
	t.Focused.TextInput.Text = t.Focused.TextInput.Text.Foreground(FgDefault)

	// Blurred field styles
	t.Blurred = t.Focused
	t.Blurred.Base = t.Focused.Base.BorderStyle(lipgloss.HiddenBorder())
	t.Blurred.Card = t.Blurred.Base
	t.Blurred.NextIndicator = lipgloss.NewStyle()
	t.Blurred.PrevIndicator = lipgloss.NewStyle()

	// Group styles
	t.Group.Title = t.Focused.Title
	t.Group.Description = t.Focused.Description

	return t
}
