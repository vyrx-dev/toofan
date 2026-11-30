package theme

import "github.com/charmbracelet/lipgloss"

var Monochrome = Palette{
	Name:       "monochrome",
	Background: lipgloss.Color("#0a0a0a"),
	Foreground: lipgloss.Color("#505050"),
	Typed:      lipgloss.Color("#d0d0d0"),
	Error:      lipgloss.Color("#ff6b6b"),
	Cursor:     lipgloss.Color("#ffffff"),
	Accent:     lipgloss.Color("#ffffff"),
	Success:    lipgloss.Color("#a0a0a0"),
	Keyword:    lipgloss.Color("#ffffff"),
	Type:       lipgloss.Color("#dcdcdc"),
	String:     lipgloss.Color("#b4b4b4"),
	Number:     lipgloss.Color("#c8c8c8"),
	Comment:    lipgloss.Color("#6e6e6e"),
	Operator:   lipgloss.Color("#9e9e9e"),
	Function:   lipgloss.Color("#eaeaea"),
}
