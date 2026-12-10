package theme

import "github.com/charmbracelet/lipgloss"

var Mars = Palette{
	Name:       "mars",
	Background: lipgloss.Color("#0f0806"),
	Foreground: lipgloss.Color("#7b534e"),
	Typed:      lipgloss.Color("#e8c4bc"),
	Error:      lipgloss.Color("#ff6b4a"),
	Cursor:     lipgloss.Color("#e8c4bc"),
	Accent:     lipgloss.Color("#d4846a"),
	Success:    lipgloss.Color("#8fbc6f"),
	Keyword:    lipgloss.Color("#e87858"),
	Type:       lipgloss.Color("#e0b070"),
	String:     lipgloss.Color("#a6c484"),
	Number:     lipgloss.Color("#d498b8"),
	Comment:    lipgloss.Color("#8a625c"),
	Operator:   lipgloss.Color("#d4846a"),
	Function:   lipgloss.Color("#f0a888"),
}
