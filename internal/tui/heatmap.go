package tui

import (
	"fmt"
	"sort"
	"strconv"
	"strings"

	"github.com/charmbracelet/lipgloss"
	"github.com/vyrx-dev/toofan/internal/game"
	"github.com/vyrx-dev/toofan/internal/theme"
)

type keyCap struct {
	label string
	keys  []string
	width int
	isMod bool
}

// True 15.0u ANSI 60% proportions at 1u = 5-char cap + 1-char gap (pitch 6, total 89 chars).
var ansi60Full = [][]keyCap{
	{
		{label: "`", keys: []string{"`", "~"}, width: 5},
		{label: "1", keys: []string{"1", "!"}, width: 5},
		{label: "2", keys: []string{"2", "@"}, width: 5},
		{label: "3", keys: []string{"3", "#"}, width: 5},
		{label: "4", keys: []string{"4", "$"}, width: 5},
		{label: "5", keys: []string{"5", "%"}, width: 5},
		{label: "6", keys: []string{"6", "^"}, width: 5},
		{label: "7", keys: []string{"7", "&"}, width: 5},
		{label: "8", keys: []string{"8", "*"}, width: 5},
		{label: "9", keys: []string{"9", "("}, width: 5},
		{label: "0", keys: []string{"0", ")"}, width: 5},
		{label: "-", keys: []string{"-", "_"}, width: 5},
		{label: "=", keys: []string{"=", "+"}, width: 5},
		{label: "BKSP", width: 11, isMod: true},
	},
	{
		{label: "TAB", width: 8, isMod: true},
		{label: "Q", keys: []string{"q"}, width: 5},
		{label: "W", keys: []string{"w"}, width: 5},
		{label: "E", keys: []string{"e"}, width: 5},
		{label: "R", keys: []string{"r"}, width: 5},
		{label: "T", keys: []string{"t"}, width: 5},
		{label: "Y", keys: []string{"y"}, width: 5},
		{label: "U", keys: []string{"u"}, width: 5},
		{label: "I", keys: []string{"i"}, width: 5},
		{label: "O", keys: []string{"o"}, width: 5},
		{label: "P", keys: []string{"p"}, width: 5},
		{label: "[", keys: []string{"[", "{"}, width: 5},
		{label: "]", keys: []string{"]", "}"}, width: 5},
		{label: "\\", keys: []string{"\\", "|"}, width: 8},
	},
	{
		{label: "CAPS", width: 10, isMod: true},
		{label: "A", keys: []string{"a"}, width: 5},
		{label: "S", keys: []string{"s"}, width: 5},
		{label: "D", keys: []string{"d"}, width: 5},
		{label: "F", keys: []string{"f"}, width: 5},
		{label: "G", keys: []string{"g"}, width: 5},
		{label: "H", keys: []string{"h"}, width: 5},
		{label: "J", keys: []string{"j"}, width: 5},
		{label: "K", keys: []string{"k"}, width: 5},
		{label: "L", keys: []string{"l"}, width: 5},
		{label: ";", keys: []string{";", ":"}, width: 5},
		{label: "'", keys: []string{"'", "\""}, width: 5},
		{label: "ENTER", width: 12, isMod: true},
	},
	{
		{label: "SHIFT", width: 13, isMod: true},
		{label: "Z", keys: []string{"z"}, width: 5},
		{label: "X", keys: []string{"x"}, width: 5},
		{label: "C", keys: []string{"c"}, width: 5},
		{label: "V", keys: []string{"v"}, width: 5},
		{label: "B", keys: []string{"b"}, width: 5},
		{label: "N", keys: []string{"n"}, width: 5},
		{label: "M", keys: []string{"m"}, width: 5},
		{label: ",", keys: []string{",", "<"}, width: 5},
		{label: ".", keys: []string{".", ">"}, width: 5},
		{label: "/", keys: []string{"/", "?"}, width: 5},
		{label: "SHIFT", width: 15, isMod: true},
	},
	{
		{label: "CTRL", width: 7, isMod: true},
		{label: "OPT", width: 6, isMod: true},
		{label: "CMD", width: 7, isMod: true},
		{label: "SPACE", width: 37, isMod: true},
		{label: "CMD", width: 7, isMod: true},
		{label: "OPT", width: 6, isMod: true},
		{label: "FN", width: 6, isMod: true},
		{label: "CTRL", width: 6, isMod: true},
	},
}

// Medium 15.0u ANSI 60% layout for narrower terminals (1u = 4-char cap + 1-char gap, total 74 chars).
var ansi60Medium = [][]keyCap{
	{
		{label: "`", keys: []string{"`", "~"}, width: 4},
		{label: "1", keys: []string{"1", "!"}, width: 4},
		{label: "2", keys: []string{"2", "@"}, width: 4},
		{label: "3", keys: []string{"3", "#"}, width: 4},
		{label: "4", keys: []string{"4", "$"}, width: 4},
		{label: "5", keys: []string{"5", "%"}, width: 4},
		{label: "6", keys: []string{"6", "^"}, width: 4},
		{label: "7", keys: []string{"7", "&"}, width: 4},
		{label: "8", keys: []string{"8", "*"}, width: 4},
		{label: "9", keys: []string{"9", "("}, width: 4},
		{label: "0", keys: []string{"0", ")"}, width: 4},
		{label: "-", keys: []string{"-", "_"}, width: 4},
		{label: "=", keys: []string{"=", "+"}, width: 4},
		{label: "BKSP", width: 9, isMod: true},
	},
	{
		{label: "TAB", width: 6, isMod: true},
		{label: "Q", keys: []string{"q"}, width: 4},
		{label: "W", keys: []string{"w"}, width: 4},
		{label: "E", keys: []string{"e"}, width: 4},
		{label: "R", keys: []string{"r"}, width: 4},
		{label: "T", keys: []string{"t"}, width: 4},
		{label: "Y", keys: []string{"y"}, width: 4},
		{label: "U", keys: []string{"u"}, width: 4},
		{label: "I", keys: []string{"i"}, width: 4},
		{label: "O", keys: []string{"o"}, width: 4},
		{label: "P", keys: []string{"p"}, width: 4},
		{label: "[", keys: []string{"[", "{"}, width: 4},
		{label: "]", keys: []string{"]", "}"}, width: 4},
		{label: "\\", keys: []string{"\\", "|"}, width: 7},
	},
	{
		{label: "CAPS", width: 8, isMod: true},
		{label: "A", keys: []string{"a"}, width: 4},
		{label: "S", keys: []string{"s"}, width: 4},
		{label: "D", keys: []string{"d"}, width: 4},
		{label: "F", keys: []string{"f"}, width: 4},
		{label: "G", keys: []string{"g"}, width: 4},
		{label: "H", keys: []string{"h"}, width: 4},
		{label: "J", keys: []string{"j"}, width: 4},
		{label: "K", keys: []string{"k"}, width: 4},
		{label: "L", keys: []string{"l"}, width: 4},
		{label: ";", keys: []string{";", ":"}, width: 4},
		{label: "'", keys: []string{"'", "\""}, width: 4},
		{label: "ENTER", width: 10, isMod: true},
	},
	{
		{label: "SHIFT", width: 10, isMod: true},
		{label: "Z", keys: []string{"z"}, width: 4},
		{label: "X", keys: []string{"x"}, width: 4},
		{label: "C", keys: []string{"c"}, width: 4},
		{label: "V", keys: []string{"v"}, width: 4},
		{label: "B", keys: []string{"b"}, width: 4},
		{label: "N", keys: []string{"n"}, width: 4},
		{label: "M", keys: []string{"m"}, width: 4},
		{label: ",", keys: []string{",", "<"}, width: 4},
		{label: ".", keys: []string{".", ">"}, width: 4},
		{label: "/", keys: []string{"/", "?"}, width: 4},
		{label: "SHIFT", width: 13, isMod: true},
	},
	{
		{label: "CTRL", width: 6, isMod: true},
		{label: "OPT", width: 5, isMod: true},
		{label: "CMD", width: 6, isMod: true},
		{label: "SPACE", width: 30, isMod: true},
		{label: "CMD", width: 6, isMod: true},
		{label: "OPT", width: 5, isMod: true},
		{label: "FN", width: 5, isMod: true},
		{label: "CTRL", width: 4, isMod: true},
	},
}

var codeSymbolRows = [][]string{
	{"{", "}", "(", ")", "[", "]", ":"},
	{"<", ">", "!", "=", "+", "_", "\""},
}

type heatTier int

const (
	tierNone heatTier = iota
	tierStrong
	tierOK
	tierShaky
	tierWeak
)

func (m model) viewHeatmap(p theme.Palette, baseWidth int) string {
	boxWidth := baseWidth
	if m.width >= 99 && boxWidth < 93 {
		boxWidth = 93
	}

	paneStyle := lipgloss.NewStyle().
		Border(lipgloss.RoundedBorder()).
		BorderForeground(p.Foreground).
		Padding(1, 2)

	hi := lipgloss.NewStyle().Foreground(p.Accent)

	stats := m.prof.KeyStats
	median := keyMedianMS(stats)

	innerW := boxWidth - 4
	kbContent := renderMechKeyboard(stats, median, p, innerW)
	kbBox := paneStyle.Width(boxWidth).Render(
		lipgloss.JoinVertical(lipgloss.Left,
			hi.Render("keyboard heatmap"),
			"",
			kbContent,
			"",
			renderHeatLegend(p),
		),
	)

	bottomRow := renderHeatmapBottom(stats, median, p, boxWidth)
	return lipgloss.JoinVertical(lipgloss.Left, kbBox, bottomRow)
}

func renderMechKeyboard(stats map[string]game.KeyStat, median float64, p theme.Palette, innerWidth int) string {
	var layout [][]keyCap
	switch {
	case innerWidth >= 89:
		layout = ansi60Full
	case innerWidth >= 74:
		layout = ansi60Medium
	default:
		return renderCompactKeyboard(stats, median, p)
	}

	rows := make([]string, 0, len(layout))
	for _, row := range layout {
		rows = append(rows, renderSculptedRow(row, stats, median, p))
	}
	return lipgloss.JoinVertical(lipgloss.Left, rows...)
}

func renderSculptedRow(caps []keyCap, stats map[string]game.KeyStat, median float64, p theme.Palette) string {
	var topParts, botParts []string
	for _, kc := range caps {
		tier := tierNone
		if !kc.isMod {
			tier = classifyTier(combineKeyStats(stats, kc.keys), median)
		}
		top, bot := renderSculptedCap(kc.label, kc.width, tier, kc.isMod, p)
		topParts = append(topParts, top)
		botParts = append(botParts, bot)
	}
	return strings.Join(topParts, " ") + "\n" + strings.Join(botParts, " ")
}

func renderSculptedCap(label string, width int, tier heatTier, isMod bool, p theme.Palette) (string, string) {
	fg, bg, bevel, bold := tierColors(tier, isMod, p)

	padTotal := width - len(label)
	if padTotal < 0 {
		padTotal = 0
	}
	padL := padTotal / 2
	padR := padTotal - padL
	face := strings.Repeat(" ", padL) + label + strings.Repeat(" ", padR)

	faceStyle := lipgloss.NewStyle().Foreground(fg)
	if bg != "" {
		faceStyle = faceStyle.Background(bg)
	}
	if bold {
		faceStyle = faceStyle.Bold(true)
	}

	bevelStyle := lipgloss.NewStyle().Foreground(bevel)
	return faceStyle.Render(face), bevelStyle.Render(strings.Repeat("▀", width))
}

func renderCompactKeyboard(stats map[string]game.KeyStat, median float64, p theme.Palette) string {
	var lines []string
	for _, row := range ansi60Full[:4] {
		var parts []string
		for _, kc := range row {
			if kc.isMod {
				continue
			}
			tier := classifyTier(combineKeyStats(stats, kc.keys), median)
			fg, bg, _, bold := tierColors(tier, false, p)
			st := lipgloss.NewStyle().Foreground(fg)
			if bg != "" {
				st = st.Background(bg)
			}
			if bold {
				st = st.Bold(true)
			}
			parts = append(parts, st.Render(" "+kc.label+" "))
		}
		lines = append(lines, strings.Join(parts, " "))
	}
	return strings.Join(lines, "\n")
}

func renderHeatmapBottom(stats map[string]game.KeyStat, median float64, p theme.Palette, boxWidth int) string {
	paneStyle := lipgloss.NewStyle().
		Border(lipgloss.RoundedBorder()).
		BorderForeground(p.Foreground).
		Padding(1, 2)

	leftW := (boxWidth - 2) / 2
	rightW := boxWidth - 2 - leftW
	if rightW < 45 && boxWidth >= 90 {
		rightW = 45
		leftW = boxWidth - 2 - rightW
	}

	leftContent := renderWeakSummary(stats, p)
	rightContent := renderSymbolPanel(stats, median, p, rightW-4)

	leftBox := paneStyle.Width(leftW).Render(leftContent)
	rightBox := paneStyle.Width(rightW).Render(rightContent)

	maxH := max(lipgloss.Height(leftBox), lipgloss.Height(rightBox))
	leftBox = paneStyle.Width(leftW).Height(maxH - 2).Render(leftContent)
	rightBox = paneStyle.Width(rightW).Height(maxH - 2).Render(rightContent)

	return lipgloss.JoinHorizontal(lipgloss.Top, leftBox, rightBox)
}

func renderSymbolPanel(stats map[string]game.KeyStat, median float64, p theme.Palette, innerWidth int) string {
	hi := lipgloss.NewStyle().Foreground(p.Accent)
	capW := 5
	if innerWidth < 41 {
		capW = 4
	}
	rows := []string{hi.Render("code symbols"), ""}
	for _, symRow := range codeSymbolRows {
		var topParts, botParts []string
		for _, sym := range symRow {
			tier := classifyTier(stats[sym], median)
			top, bot := renderSculptedCap(sym, capW, tier, false, p)
			topParts = append(topParts, top)
			botParts = append(botParts, bot)
		}
		rows = append(rows, strings.Join(topParts, " ")+"\n"+strings.Join(botParts, " "))
	}
	return lipgloss.JoinVertical(lipgloss.Left, rows...)
}

func combineKeyStats(stats map[string]game.KeyStat, keys []string) game.KeyStat {
	var total game.KeyStat
	for _, k := range keys {
		s := stats[k]
		total.Hits += s.Hits
		total.Misses += s.Misses
		total.TotalMS += s.TotalMS
	}
	return total
}

func classifyTier(ks game.KeyStat, median float64) heatTier {
	if ks.Hits == 0 {
		return tierNone
	}
	errRate := ks.ErrorRate()
	slow := median > 0 && ks.AvgMS() > median*1.35

	switch {
	case errRate >= 0.12 || (errRate >= 0.06 && slow):
		return tierWeak
	case errRate >= 0.05 || slow:
		return tierShaky
	case errRate >= 0.02:
		return tierOK
	default:
		return tierStrong
	}
}

func tierColors(tier heatTier, isMod bool, p theme.Palette) (fg, bg, bevel lipgloss.Color, bold bool) {
	if isMod {
		capBg := blendOr(p.Foreground, p.Background, 0.16, "")
		capBevel := blendOr(p.Foreground, p.Background, 0.09, p.Foreground)
		return p.Foreground, capBg, capBevel, false
	}
	if tier == tierNone {
		capBg := blendOr(p.Foreground, p.Background, 0.22, "")
		capBevel := blendOr(p.Foreground, p.Background, 0.12, p.Foreground)
		return p.Foreground, capBg, capBevel, false
	}

	switch tier {
	case tierWeak:
		bevelCol := blendOr(p.Error, p.Background, 0.55, p.Error)
		return p.Background, p.Error, bevelCol, true
	case tierShaky:
		bevelCol := blendOr(p.Accent, p.Background, 0.52, p.Accent)
		return p.Background, p.Accent, bevelCol, true
	case tierOK:
		capBg := blendOr(p.Typed, p.Background, 0.24, "")
		bevelCol := blendOr(p.Typed, p.Background, 0.13, p.Typed)
		return p.Typed, capBg, bevelCol, false
	default:
		capBg := blendOr(p.Success, p.Background, 0.34, "")
		bevelCol := blendOr(p.Success, p.Background, 0.19, p.Success)
		return p.Success, capBg, bevelCol, true
	}
}

func blendOr(fg, bg lipgloss.Color, alpha float64, fallback lipgloss.Color) lipgloss.Color {
	r1, g1, b1, ok1 := parseHexRGB(string(fg))
	r2, g2, b2, ok2 := parseHexRGB(string(bg))
	if !ok1 || !ok2 {
		return fallback
	}
	r := uint8(float64(r1)*alpha + float64(r2)*(1-alpha))
	g := uint8(float64(g1)*alpha + float64(g2)*(1-alpha))
	b := uint8(float64(b1)*alpha + float64(b2)*(1-alpha))
	return lipgloss.Color(fmt.Sprintf("#%02x%02x%02x", r, g, b))
}

func parseHexRGB(s string) (uint8, uint8, uint8, bool) {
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

	weak := game.RankWeakKeys(stats, 5)
	if len(weak) == 0 {
		return lipgloss.JoinVertical(lipgloss.Left,
			hi.Render("weakest keys"),
			"",
			dim.Render("complete a test to track key stats"),
		)
	}

	rows := []string{
		hi.Render("weakest keys"),
		"",
		lipgloss.JoinHorizontal(lipgloss.Left,
			col(7, hi.Render("key")),
			col(10, hi.Render("err %")),
			col(10, hi.Render("avg")),
			col(9, hi.Render("miss")),
		),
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
			col(7, keyStr),
			col(10, errCell),
			col(10, dim.Render(msStr)),
			col(9, dim.Render(fmt.Sprintf("%d/%d", w.Misses, w.Hits))),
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
