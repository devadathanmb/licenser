package ui

import (
	"os"
	"strings"

	"github.com/charmbracelet/huh"
	"github.com/charmbracelet/lipgloss"
	"github.com/mattn/go-isatty"
)

// ── Slate & Teal palette ──────────────────────────────────────────

var (
	Teal       = lipgloss.Color("#2DD4BF")
	Green      = lipgloss.Color("#22C55E")
	Amber      = lipgloss.Color("#F59E0B")
	Red        = lipgloss.Color("#EF4444")
	White      = lipgloss.Color("#F8FAFC")
	SlateGray  = lipgloss.Color("#94A3B8")
	DarkSlate  = lipgloss.Color("#475569")
	LightSlate = lipgloss.Color("#CBD5E1")
	DeepSlate  = lipgloss.Color("#1E293B")
	Ink        = lipgloss.Color("#0F172A")
)

// ── Lipgloss styles ───────────────────────────────────────────────

var (
	// HeadingStyle for section headers and emphasis.
	HeadingStyle = lipgloss.NewStyle().Bold(true).Foreground(White)

	// AccentStyle for links, SPDX IDs, URLs.
	AccentStyle = lipgloss.NewStyle().Foreground(Teal)

	// LinkStyle for clickable URLs — accent + underline.
	LinkStyle = lipgloss.NewStyle().Foreground(Teal).Underline(true)

	// SecondaryStyle for descriptions, hints, and secondary text.
	SecondaryStyle = lipgloss.NewStyle().Foreground(SlateGray)

	// PermissionStyle for permission tags (green).
	PermissionStyle = lipgloss.NewStyle().Foreground(Green)

	// ConditionStyle for condition tags (amber).
	ConditionStyle = lipgloss.NewStyle().Foreground(Amber)

	// LimitationStyle for limitation tags (red).
	LimitationStyle = lipgloss.NewStyle().Foreground(Red)

	// DividerStyle for section separators.
	DividerStyle = lipgloss.NewStyle().Foreground(DarkSlate)

	// BadgeStyle for count badges and highlighted inline text.
	BadgeStyle = lipgloss.NewStyle().Bold(true).Foreground(Teal)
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

// createHuhTheme returns a custom huh.Theme using the Slate & Teal palette.
func createHuhTheme() *huh.Theme {
	t := huh.ThemeBase()

	button := lipgloss.NewStyle().
		Padding(buttonPaddingVertical, buttonPaddingHorizontal).
		MarginRight(1)

	// Focused field styles
	t.Focused.Base = t.Focused.Base.BorderForeground(Teal)
	t.Focused.Card = t.Focused.Base
	t.Focused.Title = t.Focused.Title.Foreground(White).Bold(true)
	t.Focused.NoteTitle = t.Focused.NoteTitle.Foreground(White).Bold(true).MarginBottom(1)
	t.Focused.Description = t.Focused.Description.Foreground(SlateGray)
	t.Focused.ErrorIndicator = t.Focused.ErrorIndicator.Foreground(Red)
	t.Focused.SelectSelector = t.Focused.SelectSelector.Foreground(Teal).SetString(IconArrow + " ")
	t.Focused.NextIndicator = t.Focused.NextIndicator.Foreground(Teal)
	t.Focused.PrevIndicator = t.Focused.PrevIndicator.Foreground(Teal)
	t.Focused.Option = t.Focused.Option.Foreground(LightSlate)
	t.Focused.MultiSelectSelector = t.Focused.MultiSelectSelector.Foreground(Teal).SetString(IconArrow + " ")
	t.Focused.SelectedOption = t.Focused.SelectedOption.Foreground(Green)
	t.Focused.SelectedPrefix = lipgloss.NewStyle().Foreground(Green).SetString(IconCheck + " ")
	t.Focused.UnselectedPrefix = lipgloss.NewStyle().Foreground(SlateGray).SetString(IconDot + " ")
	t.Focused.UnselectedOption = t.Focused.UnselectedOption.Foreground(SlateGray)
	t.Focused.FocusedButton = button.Foreground(Ink).Background(Teal).Bold(true)
	t.Focused.BlurredButton = button.Foreground(SlateGray).Background(DeepSlate)
	t.Focused.Next = t.Focused.FocusedButton

	t.Focused.TextInput.Cursor = t.Focused.TextInput.Cursor.Foreground(Teal)
	t.Focused.TextInput.Placeholder = t.Focused.TextInput.Placeholder.Foreground(DarkSlate)
	t.Focused.TextInput.Prompt = t.Focused.TextInput.Prompt.Foreground(Teal)
	t.Focused.TextInput.Text = t.Focused.TextInput.Text.Foreground(LightSlate)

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
