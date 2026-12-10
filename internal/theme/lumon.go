package theme

import "github.com/charmbracelet/lipgloss"

var Lumon = Palette{
	Name:       "lumon",
	Background: lipgloss.Color("#1b2d40"),
	Foreground: lipgloss.Color("#4a6b80"),
	Typed:      lipgloss.Color("#d6e2ee"),
	Error:      lipgloss.Color("#e07070"),
	Cursor:     lipgloss.Color("#d6e2ee"),
	Accent:     lipgloss.Color("#6fb8e3"),
	Success:    lipgloss.Color("#7bc96f"),
	Keyword:    lipgloss.Color("#6fb8e3"),
	Type:       lipgloss.Color("#8fd3c8"),
	String:     lipgloss.Color("#7bc96f"),
	Number:     lipgloss.Color("#e3b86f"),
	Comment:    lipgloss.Color("#5c7e94"),
	Operator:   lipgloss.Color("#9ac4e8"),
	Function:   lipgloss.Color("#a8d8f0"),
}
