package theme

import "github.com/charmbracelet/lipgloss"

var Sakura = Palette{
	Name:       "sakura",
	Background: lipgloss.Color("#1a1216"),
	Foreground: lipgloss.Color("#5c4a54"),
	Typed:      lipgloss.Color("#f5ebe9"),
	Error:      lipgloss.Color("#e85f6f"),
	Cursor:     lipgloss.Color("#f5ebe9"),
	Accent:     lipgloss.Color("#f29b9b"),
	Success:    lipgloss.Color("#c9a87c"),
	Keyword:    lipgloss.Color("#f29b9b"),
	Type:       lipgloss.Color("#e6c384"),
	String:     lipgloss.Color("#b8d4a3"),
	Number:     lipgloss.Color("#d4a5d8"),
	Comment:    lipgloss.Color("#7a6270"),
	Operator:   lipgloss.Color("#e0a8b8"),
	Function:   lipgloss.Color("#f0c6c6"),
}
