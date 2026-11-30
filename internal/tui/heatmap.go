package tui

import (
	"fmt"
	"sort"
	"strings"

	"github.com/charmbracelet/lipgloss"
	"github.com/vyrx-dev/toofan/internal/game"
	"github.com/vyrx-dev/toofan/internal/theme"
)

type keyRow struct {
	indent int
	keys   []string
}

var qwertyRows = []keyRow{
	{indent: 0, keys: []string{"`", "1", "2", "3", "4", "5", "6", "7", "8", "9", "0", "-", "="}},
	{indent: 2, keys: []string{"q", "w", "e", "r", "t", "y", "u", "i", "o", "p", "[", "]", "\\"}},
	{indent: 3, keys: []string{"a", "s", "d", "f", "g", "h", "j", "k", "l", ";", "'"}},
	{indent: 5, keys: []string{"z", "x", "c", "v", "b", "n", "m", ",", ".", "/"}},
}

var symbolRow = []string{"{", "}", "(", ")", "<", ">", "!", "_", "+", ":", "\"", "|", "&", "*"}

func (m model) viewHeatmap(p theme.Palette, boxWidth int) string {
	paneStyle := lipgloss.NewStyle().
		Border(lipgloss.RoundedBorder()).
		BorderForeground(p.Foreground).
		Padding(1, 2)

	hi := lipgloss.NewStyle().Foreground(p.Accent)
	dim := lipgloss.NewStyle().Foreground(p.Foreground)

	stats := m.prof.KeyStats
	median := keyMedianMS(stats)

	kbBox := paneStyle.Width(boxWidth).Render(
		lipgloss.JoinVertical(lipgloss.Left,
			hi.Render("keyboard heatmap"),
			"",
			renderKeyboard(stats, median, p),
			"",
			dim.Render("symbols"),
			renderKeyLine(symbolRow, 0, stats, median, p),
			"",
			renderHeatLegend(p),
		),
	)

	weakBox := paneStyle.Width(boxWidth).Render(renderWeakSummary(stats, p))

	return lipgloss.JoinVertical(lipgloss.Left, kbBox, weakBox)
}

func renderKeyboard(stats map[string]game.KeyStat, median float64, p theme.Palette) string {
	lines := make([]string, 0, len(qwertyRows))
	for _, row := range qwertyRows {
		lines = append(lines, renderKeyLine(row.keys, row.indent, stats, median, p))
	}
	return strings.Join(lines, "\n")
}

func renderKeyLine(keys []string, indent int, stats map[string]game.KeyStat, median float64, p theme.Palette) string {
	var b strings.Builder
	if indent > 0 {
		b.WriteString(strings.Repeat(" ", indent))
	}
	for i, k := range keys {
		if i > 0 {
			b.WriteByte(' ')
		}
		label := strings.ToUpper(k)
		st := keyHeatStyle(stats[k], median, p)
		b.WriteString(st.Render("[" + label + "]"))
	}
	return b.String()
}

func keyHeatStyle(ks game.KeyStat, median float64, p theme.Palette) lipgloss.Style {
	if ks.Hits == 0 {
		return lipgloss.NewStyle().Foreground(p.Foreground)
	}
	errRate := ks.ErrorRate()
	slow := median > 0 && ks.AvgMS() > median*1.35

	switch {
	case errRate >= 0.12 || (errRate >= 0.06 && slow):
		return lipgloss.NewStyle().Foreground(p.Error).Bold(true)
	case errRate >= 0.05 || slow:
		return lipgloss.NewStyle().Foreground(p.Accent).Bold(true)
	case errRate >= 0.02:
		return lipgloss.NewStyle().Foreground(p.Typed)
	default:
		return lipgloss.NewStyle().Foreground(p.Success)
	}
}

func renderHeatLegend(p theme.Palette) string {
	dim := lipgloss.NewStyle().Foreground(p.Foreground)
	swatch := func(c lipgloss.Color, label string) string {
		return lipgloss.NewStyle().Foreground(c).Render("■") + dim.Render(" "+label)
	}
	return strings.Join([]string{
		swatch(p.Success, "strong"),
		swatch(p.Typed, "ok"),
		swatch(p.Accent, "shaky"),
		swatch(p.Error, "weak"),
		swatch(p.Foreground, "no data"),
	}, "   ")
}

func renderWeakSummary(stats map[string]game.KeyStat, p theme.Palette) string {
	hi := lipgloss.NewStyle().Foreground(p.Accent)
	dim := lipgloss.NewStyle().Foreground(p.Foreground)
	val := lipgloss.NewStyle().Foreground(p.Typed).Bold(true)
	errStyle := lipgloss.NewStyle().Foreground(p.Error).Bold(true)

	weak := game.RankWeakKeys(stats, 6)
	if len(weak) == 0 {
		return lipgloss.JoinVertical(lipgloss.Left,
			hi.Render("weakest keys"),
			"",
			dim.Render("complete a test to track per-key accuracy and speed"),
		)
	}

	rows := []string{
		hi.Render("weakest keys"),
		"",
		lipgloss.JoinHorizontal(lipgloss.Left,
			col(8, hi.Render("key")),
			col(12, hi.Render("error %")),
			col(12, hi.Render("avg ms")),
			col(10, hi.Render("misses")),
			col(10, hi.Render("hits")),
		),
		"",
	}

	for _, w := range weak {
		keyStr := val.Render(strings.ToUpper(w.Key))
		errPct := fmt.Sprintf("%.1f%%", w.ErrorRate*100)
		errCell := dim.Render(errPct)
		if w.ErrorRate >= 0.10 {
			errCell = errStyle.Render(errPct)
		} else if w.ErrorRate >= 0.05 {
			errCell = hi.Render(errPct)
		}

		msStr := "-"
		if w.AvgMS > 0 {
			msStr = fmt.Sprintf("%.0fms", w.AvgMS)
		}

		row := lipgloss.JoinHorizontal(lipgloss.Left,
			col(8, keyStr),
			col(12, errCell),
			col(12, dim.Render(msStr)),
			col(10, dim.Render(fmt.Sprintf("%d", w.Misses))),
			col(10, dim.Render(fmt.Sprintf("%d", w.Hits))),
		)
		rows = append(rows, row)
	}

	return lipgloss.JoinVertical(lipgloss.Left, rows...)
}

func keyMedianMS(stats map[string]game.KeyStat) float64 {
	var vals []float64
	for _, s := range stats {
		if s.Hits >= 3 && s.TotalMS > 0 {
			vals = append(vals, s.AvgMS())
		}
	}
	if len(vals) == 0 {
		return 0
	}
	sort.Float64s(vals)
	mid := len(vals) / 2
	if len(vals)%2 == 0 {
		return (vals[mid-1] + vals[mid]) / 2.0
	}
	return vals[mid]
}
