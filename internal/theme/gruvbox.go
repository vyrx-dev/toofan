package theme

import "github.com/charmbracelet/lipgloss"

var Gruvbox = Palette{
	Name:       "gruvbox",
	Background: lipgloss.Color("#282828"),
	Foreground: lipgloss.Color("#665c54"),
	Typed:      lipgloss.Color("#ebdbb2"),
	Error:      lipgloss.Color("#fb4934"),
	Cursor:     lipgloss.Color("#ebdbb2"),
	Accent:     lipgloss.Color("#fabd2f"),
	Success:    lipgloss.Color("#b8bb26"),
	Keyword:    lipgloss.Color("#fb4934"),
	Type:       lipgloss.Color("#fabd2f"),
	String:     lipgloss.Color("#b8bb26"),
	Number:     lipgloss.Color("#d3869b"),
	Comment:    lipgloss.Color("#928374"),
	Operator:   lipgloss.Color("#fe8019"),
	Function:   lipgloss.Color("#8ec07c"),
}
