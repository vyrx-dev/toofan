package theme

import "github.com/charmbracelet/lipgloss"

var TokyoNight = Palette{
	Name:       "tokyonight",
	Background: lipgloss.Color("#1a1b26"),
	Foreground: lipgloss.Color("#565f89"),
	Typed:      lipgloss.Color("#c0caf5"),
	Error:      lipgloss.Color("#f7768e"),
	Cursor:     lipgloss.Color("#c0caf5"),
	Accent:     lipgloss.Color("#7aa2f7"),
	Success:    lipgloss.Color("#9ece6a"),
	Keyword:    lipgloss.Color("#bb9af7"),
	Type:       lipgloss.Color("#2ac3de"),
	String:     lipgloss.Color("#9ece6a"),
	Number:     lipgloss.Color("#ff9e64"),
	Comment:    lipgloss.Color("#565f89"),
	Operator:   lipgloss.Color("#89ddff"),
	Function:   lipgloss.Color("#7aa2f7"),
}
