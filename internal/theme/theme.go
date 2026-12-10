package theme

import (
	"fmt"
	"strconv"

	"github.com/charmbracelet/lipgloss"
)

// Palette holds all the colors for a theme
type Palette struct {
	Name       string
	Background lipgloss.Color
	Foreground lipgloss.Color // untyped text, hints
	Typed      lipgloss.Color // correctly typed
	Error      lipgloss.Color // mistakes
	Cursor     lipgloss.Color // current character
	Accent     lipgloss.Color // highlights, timer, active elements
	Success    lipgloss.Color // personal best, positive feedback

	Keyword  lipgloss.Color
	Type     lipgloss.Color
	String   lipgloss.Color
	Number   lipgloss.Color
	Comment  lipgloss.Color
	Operator lipgloss.Color
	Function lipgloss.Color
}

// Dim blends a hex color toward the theme background for untyped syntax text.
// Falls back to Foreground for ANSI palette themes.
func (p Palette) Dim(c lipgloss.Color) lipgloss.Color {
	r1, g1, b1, ok1 := parseHex(string(c))
	r2, g2, b2, ok2 := parseHex(string(p.Background))
	if !ok1 || !ok2 {
		return p.Foreground
	}
	const ratio = 0.48
	r := uint8(float64(r1)*ratio + float64(r2)*(1-ratio))
	g := uint8(float64(g1)*ratio + float64(g2)*(1-ratio))
	b := uint8(float64(b1)*ratio + float64(b2)*(1-ratio))
	return lipgloss.Color(fmt.Sprintf("#%02x%02x%02x", r, g, b))
}

func parseHex(s string) (uint8, uint8, uint8, bool) {
	if len(s) != 7 || s[0] != '#' {
		return 0, 0, 0, false
	}
	r, err1 := strconv.ParseUint(s[1:3], 16, 8)
	g, err2 := strconv.ParseUint(s[3:5], 16, 8)
	b, err3 := strconv.ParseUint(s[5:7], 16, 8)
	if err1 != nil || err2 != nil || err3 != nil {
		return 0, 0, 0, false
	}
	return uint8(r), uint8(g), uint8(b), true
}

var All = []Palette{TokyoNight, Gruvbox, Sakura, Monkeytype, Monochrome, Forest, Espresso, Lumon, Mars, Void, Everforest, Chameleon}

var Current = TokyoNight

// Next cycles themes
func Next() {
	for i, t := range All {
		if t.Name == Current.Name {
			Current = All[(i+1)%len(All)]
			return
		}
	}
}

// ByName finds a theme, defaults to TokyoNight
func ByName(name string) Palette {
	for _, t := range All {
		if t.Name == name {
			return t
		}
	}
	return TokyoNight
}
