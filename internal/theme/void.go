package theme

import "github.com/charmbracelet/lipgloss"

var Void = Palette{
	Name:       "void",
	Background: lipgloss.Color("#08060e"),
	Foreground: lipgloss.Color("#5a4a70"),
	Typed:      lipgloss.Color("#e8e0f0"),
	Error:      lipgloss.Color("#f07178"),
	Cursor:     lipgloss.Color("#e8e0f0"),
	Accent:     lipgloss.Color("#bb9af7"),
	Success:    lipgloss.Color("#9ece6a"),
	Keyword:    lipgloss.Color("#bb9af7"),
	Type:       lipgloss.Color("#7dcfff"),
	String:     lipgloss.Color("#9ece6a"),
	Number:     lipgloss.Color("#ff9e64"),
	Comment:    lipgloss.Color("#6a5a82"),
	Operator:   lipgloss.Color("#89ddff"),
	Function:   lipgloss.Color("#7aa2f7"),
}
