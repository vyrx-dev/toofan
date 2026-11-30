package theme

import "github.com/charmbracelet/lipgloss"

var Forest = Palette{
	Name:       "forest",
	Background: lipgloss.Color("#0c1a0c"),
	Foreground: lipgloss.Color("#4a7a4a"),
	Typed:      lipgloss.Color("#e8f5e8"),
	Error:      lipgloss.Color("#e86b6b"),
	Cursor:     lipgloss.Color("#e8f5e8"),
	Accent:     lipgloss.Color("#90d890"),
	Success:    lipgloss.Color("#70cf6c"),
	Keyword:    lipgloss.Color("#7cd4a8"),
	Type:       lipgloss.Color("#b8d97c"),
	String:     lipgloss.Color("#90d890"),
	Number:     lipgloss.Color("#d4c47a"),
	Comment:    lipgloss.Color("#527f52"),
	Operator:   lipgloss.Color("#88c4b8"),
	Function:   lipgloss.Color("#a8e6cf"),
}
