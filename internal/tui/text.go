package tui

import (
	"strings"

	"github.com/charmbracelet/lipgloss"
	"github.com/vyrx-dev/toofan/internal/game"
	"github.com/vyrx-dev/toofan/internal/syntax"
	"github.com/vyrx-dev/toofan/internal/theme"
)

// colorText renders visible lines with typed/error/cursor/untyped and optional syntax styling
func colorText(g *game.Game, p theme.Palette, lines []string, top, bot int, ghostPos int, tokens []syntax.Kind) string {
	ok := lipgloss.NewStyle().Foreground(p.Typed)
	bad := lipgloss.NewStyle().Foreground(p.Error).Underline(true)
	cur := lipgloss.NewStyle().Foreground(p.Background).Background(p.Cursor)
	ghost := lipgloss.NewStyle().Foreground(p.Accent).Underline(true)
	dim := lipgloss.NewStyle().Foreground(p.Foreground)

	var typedStyles, untypedStyles [8]lipgloss.Style
	useSyntax := len(tokens) > 0
	if useSyntax {
		typedStyles, untypedStyles = syntaxStyles(p)
	}

	typed := len(g.Input())

	// character offset at top of visible window
	startPos := 0
	for i := 0; i < top; i++ {
		startPos += len(lines[i]) + 1 // +1 for the \n or space separator
	}

	var out strings.Builder
	pos := startPos

	for i := top; i < bot && i < len(lines); i++ {
		if i > top {
			out.WriteByte('\n')
			pos++ // skip the \n in position tracking
		}
		for _, ch := range lines[i] {
			s := string(ch)
			switch {
			case pos == typed:
				out.WriteString(cur.Render(s))
			case pos == ghostPos:
				out.WriteString(ghost.Render(s))
			case pos < typed && g.Errors()[pos]:
				out.WriteString(bad.Render(s))
			case pos < typed:
				if useSyntax && pos < len(tokens) {
					out.WriteString(typedStyles[tokens[pos]].Render(s))
				} else {
					out.WriteString(ok.Render(s))
				}
			default:
				if useSyntax && pos < len(tokens) {
					out.WriteString(untypedStyles[tokens[pos]].Render(s))
				} else {
					out.WriteString(dim.Render(s))
				}
			}
			pos += len(s)
		}
	}
	return out.String()
}

func syntaxStyles(p theme.Palette) ([8]lipgloss.Style, [8]lipgloss.Style) {
	pick := func(c, fallback lipgloss.Color) lipgloss.Color {
		if c != "" {
			return c
		}
		return fallback
	}

	colors := [8]lipgloss.Color{
		syntax.Plain:    p.Typed,
		syntax.Keyword:  pick(p.Keyword, p.Accent),
		syntax.Type:     pick(p.Type, p.Accent),
		syntax.String:   pick(p.String, p.Success),
		syntax.Number:   pick(p.Number, p.Accent),
		syntax.Comment:  pick(p.Comment, p.Foreground),
		syntax.Operator: pick(p.Operator, p.Typed),
		syntax.Function: pick(p.Function, p.Accent),
	}

	var typed, untyped [8]lipgloss.Style
	for k, c := range colors {
		typed[k] = lipgloss.NewStyle().Foreground(c)
		switch syntax.Kind(k) {
		case syntax.Plain, syntax.Comment:
			untyped[k] = lipgloss.NewStyle().Foreground(p.Foreground)
		default:
			untyped[k] = lipgloss.NewStyle().Foreground(p.Dim(c))
		}
	}
	return typed, untyped
}

// splitLines splits text for display.
// For code mode, splits on actual newlines (preserving indentation).
// For word mode, wraps at word boundaries.
func splitLines(text string, width int, codeMode bool) []string {
	if codeMode {
		return strings.Split(text, "\n")
	}
	return wrapText(text, width)
}

// wrapText breaks text into lines at word boundaries
func wrapText(text string, w int) []string {
	var lines []string
	var line strings.Builder
	lineLen := 0

	for _, word := range strings.Split(text, " ") {
		wordLen := len(word)
		space := 0
		if lineLen > 0 {
			space = 1
		}

		if lineLen+space+wordLen > w && lineLen > 0 {
			lines = append(lines, line.String())
			line.Reset()
			lineLen = 0
			space = 0
		}

		if space > 0 {
			line.WriteByte(' ')
			lineLen++
		}
		line.WriteString(word)
		lineLen += wordLen
	}

	if line.Len() > 0 {
		lines = append(lines, line.String())
	}
	return lines
}

// cursorLine returns which line the cursor is on
func cursorLine(lines []string, inputLen int) int {
	pos := 0
	for i, line := range lines {
		end := pos + len(line)
		if inputLen <= end {
			return i
		}
		pos = end + 1
	}
	return max(0, len(lines)-1)
}

// col renders text in a fixed-width column.
func col(w int, s string) string {
	return lipgloss.NewStyle().Width(w).Render(s)
}
