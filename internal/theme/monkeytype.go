package theme

import "github.com/charmbracelet/lipgloss"

var Monkeytype = Palette{
	Name:       "monkeytype",
	Background: lipgloss.Color("#323437"),
	Foreground: lipgloss.Color("#646669"),
	Typed:      lipgloss.Color("#d1d0c5"),
	Error:      lipgloss.Color("#ca4754"),
	Cursor:     lipgloss.Color("#d1d0c5"),
	Accent:     lipgloss.Color("#e2b714"),
	Success:    lipgloss.Color("#7ec850"),
	Keyword:    lipgloss.Color("#e2b714"),
	Type:       lipgloss.Color("#8abeb7"),
	String:     lipgloss.Color("#7ec850"),
	Number:     lipgloss.Color("#de935f"),
	Comment:    lipgloss.Color("#77797d"),
	Operator:   lipgloss.Color("#b294bb"),
	Function:   lipgloss.Color("#81a2be"),
}
