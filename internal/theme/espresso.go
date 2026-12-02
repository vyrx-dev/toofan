package theme

import "github.com/charmbracelet/lipgloss"

var Espresso = Palette{
	Name:       "espresso",
	Background: lipgloss.Color("#1a1513"),
	Foreground: lipgloss.Color("#6b5c52"),
	Typed:      lipgloss.Color("#f0e4dc"),
	Error:      lipgloss.Color("#e07860"),
	Cursor:     lipgloss.Color("#f0e4dc"),
	Accent:     lipgloss.Color("#d4a574"),
	Success:    lipgloss.Color("#a8c080"),
	Keyword:    lipgloss.Color("#e09870"),
	Type:       lipgloss.Color("#d4b878"),
	String:     lipgloss.Color("#a8c080"),
	Number:     lipgloss.Color("#c89ab8"),
	Comment:    lipgloss.Color("#7d6c60"),
	Operator:   lipgloss.Color("#d4a574"),
	Function:   lipgloss.Color("#8cb8c8"),
}
