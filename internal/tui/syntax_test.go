package tui

import (
	"strings"
	"testing"

	"github.com/charmbracelet/lipgloss"
	"github.com/muesli/termenv"
	"github.com/vyrx-dev/toofan/internal/game"
	"github.com/vyrx-dev/toofan/internal/lang"
	"github.com/vyrx-dev/toofan/internal/syntax"
	"github.com/vyrx-dev/toofan/internal/theme"
)

func TestSyntaxHighlightAllLanguagesAndThemes(t *testing.T) {
	for _, name := range lang.Names {
		snippets := lang.GetSnippets(name)
		if len(snippets) == 0 {
			continue
		}
		g := game.New(30, "code", name, "easy")
		g.SetText(snippets[0].Content)
		tokens := syntax.Tokenize(name, g.Text())
		if len(tokens) != len(g.Text()) {
			t.Fatalf("lang %q: token length mismatch %d vs %d", name, len(tokens), len(g.Text()))
		}

		// Simulate typing first 15 chars
		for i := 0; i < 15 && i < len(g.Text()); i++ {
			g.TypeChar(rune(g.Text()[i]))
		}

		lines := splitLines(g.Text(), 72, true)
		bot := min(7, len(lines))
		for _, p := range theme.All {
			rendered := colorText(g, p, lines, 0, bot, -1, tokens)
			if rendered == "" {
				t.Fatalf("empty render for lang %q theme %q", name, p.Name)
			}
		}
	}
}

func codeGame(t *testing.T, text string) *game.Game {
	t.Helper()
	g := game.New(30, "code", "go", "easy")
	g.SetText(text)
	return g
}

func forceTrueColor(t *testing.T) {
	t.Helper()
	prev := lipgloss.ColorProfile()
	lipgloss.SetColorProfile(termenv.TrueColor)
	t.Cleanup(func() { lipgloss.SetColorProfile(prev) })
}

func testPalette() theme.Palette {
	return theme.Palette{
		Name:       "test",
		Background: lipgloss.Color("#101010"),
		Foreground: lipgloss.Color("#7f7f7f"),
		Typed:      lipgloss.Color("#e6e6e6"),
		Error:      lipgloss.Color("#ff5555"),
		Cursor:     lipgloss.Color("#ffff00"),
		Accent:     lipgloss.Color("#55aaff"),
		Success:    lipgloss.Color("#50fa7b"),
		Keyword:    lipgloss.Color("#ff79c6"),
		Type:       lipgloss.Color("#8be9fd"),
		String:     lipgloss.Color("#f1fa8c"),
		Number:     lipgloss.Color("#ffb86c"),
		Comment:    lipgloss.Color("#6272a4"),
		Operator:   lipgloss.Color("#f8f8f2"),
		Function:   lipgloss.Color("#61b3ff"),
	}
}

func TestSyntaxCacheReuse(t *testing.T) {
	g := codeGame(t, "func main() {}")
	m := model{game: g, lang: "go", syntaxOn: true}
	m.syncSyntax()
	if len(m.syntaxTokens) != len(g.Text()) {
		t.Fatalf("token len %d, want %d", len(m.syntaxTokens), len(g.Text()))
	}

	cached := m.syntaxTokens
	m.syncSyntax()
	if &cached[0] != &m.syntaxTokens[0] {
		t.Fatal("syncSyntax re-tokenized unchanged text")
	}
}

func TestSyntaxCacheRefreshes(t *testing.T) {
	g := codeGame(t, "func main() {}")
	m := model{game: g, lang: "go", syntaxOn: true}
	m.syncSyntax()
	before := m.syntaxTokens

	g.SetText("42")
	m.syncSyntax()
	if m.syntaxText != "42" {
		t.Fatalf("cached text %q, want %q", m.syntaxText, "42")
	}
	if len(m.syntaxTokens) != 2 {
		t.Fatalf("token len %d, want 2", len(m.syntaxTokens))
	}
	if &before[0] == &m.syntaxTokens[0] {
		t.Fatal("text change did not refresh tokens")
	}
	if m.syntaxTokens[0] != syntax.Number {
		t.Fatalf("token kind %d, want Number", m.syntaxTokens[0])
	}

	g.SetText("def greet(): pass")
	m.syncSyntax()
	if m.syntaxTokens[0] == syntax.Keyword {
		t.Fatal("go tokenizer unexpectedly marked def as keyword")
	}
	m.lang = "python"
	m.syncSyntax()
	if m.syntaxLang != "python" {
		t.Fatalf("cached lang %q, want python", m.syntaxLang)
	}
	if m.syntaxTokens[0] != syntax.Keyword {
		t.Fatalf("token kind %d, want Keyword", m.syntaxTokens[0])
	}
}

func TestSyntaxCacheDisabledAndWordMode(t *testing.T) {
	g := codeGame(t, "var x = 1")
	m := model{game: g, lang: "go", syntaxOn: true}
	m.syncSyntax()

	m.syntaxOn = false
	m.syncSyntax()
	if m.syntaxTokens != nil || m.syntaxLang != "" || m.syntaxText != "" {
		t.Fatalf("disabled syntax kept cache: %q %q %v", m.syntaxLang, m.syntaxText, m.syntaxTokens)
	}
	if m.activeTokens() != nil {
		t.Fatal("activeTokens returned tokens while syntax disabled")
	}

	m.syntaxOn = true
	m.syncSyntax()
	if len(m.syntaxTokens) != len(g.Text()) {
		t.Fatalf("re-enabled token len %d, want %d", len(m.syntaxTokens), len(g.Text()))
	}
	if m.activeTokens() == nil {
		t.Fatal("activeTokens returned nil after re-enable")
	}

	wg := game.New(30, "words", "english", "easy")
	wg.SetText("alpha beta gamma")
	wm := model{game: wg, lang: "english", syntaxOn: true}
	wm.syncSyntax()
	if wm.syntaxTokens != nil || wm.syntaxLang != "" || wm.syntaxText != "" {
		t.Fatalf("word mode built cache: %q %q %v", wm.syntaxLang, wm.syntaxText, wm.syntaxTokens)
	}
	if wm.activeTokens() != nil {
		t.Fatal("activeTokens returned tokens in word mode")
	}
}

func TestActiveTokensStaleCacheFallback(t *testing.T) {
	text := "def greet():\n    return 1\n"
	g := codeGame(t, text)
	m := model{game: g, lang: "go", syntaxOn: true}
	m.syncSyntax()
	cachedLen := len(m.syntaxTokens)
	if m.syntaxTokens[0] == syntax.Keyword {
		t.Fatal("go tokenizer unexpectedly marked def as keyword")
	}

	m.lang = "python"
	tokens := m.activeTokens()
	if len(tokens) != len(text) {
		t.Fatalf("fallback token len %d, want %d", len(tokens), len(text))
	}
	if tokens[0] != syntax.Keyword {
		t.Fatalf("fallback token kind %d, want Keyword", tokens[0])
	}
	if m.syntaxLang != "go" || len(m.syntaxTokens) != cachedLen {
		t.Fatal("activeTokens mutated the stale cache")
	}

	m2 := model{game: g, lang: "python", syntaxOn: true}
	m2.syncSyntax()
	g.SetText("var y = 7")
	if tokens := m2.activeTokens(); len(tokens) != len("var y = 7") {
		t.Fatalf("stale text fallback token len %d, want %d", len(tokens), len("var y = 7"))
	}
}

func TestColorTextPrecedenceTrueColor(t *testing.T) {
	forceTrueColor(t)
	p := testPalette()
	text := "var abc = 42"
	g := codeGame(t, text)
	for _, ch := range "var" {
		g.TypeChar(ch)
	}
	g.TypeChar('x')
	g.TypeChar('a')
	g.TypeChar('z')
	g.TypeChar('q')
	if len(g.Input()) != 7 {
		t.Fatalf("typed len %d, want 7", len(g.Input()))
	}
	for _, pos := range []int{3, 5, 6} {
		if !g.Errors()[pos] {
			t.Fatalf("expected a typed error at %d", pos)
		}
	}

	lines := splitLines(text, 80, true)
	tokens := syntax.Tokenize("go", text)
	typedStyles, untypedStyles := syntaxStyles(p)
	ok := lipgloss.NewStyle().Foreground(p.Typed)
	bad := lipgloss.NewStyle().Foreground(p.Error).Underline(true)
	cur := lipgloss.NewStyle().Foreground(p.Background).Background(p.Cursor)
	ghost := lipgloss.NewStyle().Foreground(p.Accent).Underline(true)

	out := colorText(g, p, lines, 0, len(lines), 5, tokens)
	for _, tc := range []struct {
		name string
		want string
	}{
		{"typed keyword syntax", typedStyles[syntax.Keyword].Render("v")},
		{"typed plain text", ok.Render("a")},
		{"typed error", bad.Render("c")},
		{"player cursor", cur.Render(" ")},
		{"ghost over error", ghost.Render("b")},
		{"untyped number syntax", untypedStyles[syntax.Number].Render("4")},
	} {
		if !strings.Contains(out, tc.want) {
			t.Fatalf("%s: render missing %q in %q", tc.name, tc.want, out)
		}
	}
	if strings.Contains(out, bad.Render("b")) {
		t.Fatal("typed error won over ghost at overlapping position")
	}

	styled := map[string]lipgloss.Style{
		"typed":          ok,
		"error":          bad,
		"cursor":         cur,
		"ghost":          ghost,
		"typed syntax":   typedStyles[syntax.Keyword],
		"untyped syntax": untypedStyles[syntax.Number],
	}
	seen := map[string]string{}
	for name, style := range styled {
		rendered := style.Render("x")
		if !strings.Contains(rendered, "\x1b[") {
			t.Fatalf("%s: expected ANSI styling, got %q", name, rendered)
		}
		if prev, dup := seen[rendered]; dup {
			t.Fatalf("%s and %s render identically", prev, name)
		}
		seen[rendered] = name
	}

	overlap := colorText(g, p, lines, 0, len(lines), len(g.Input()), tokens)
	if !strings.Contains(overlap, cur.Render(" ")) {
		t.Fatalf("cursor did not win over ghost at the typed position: %q", overlap)
	}
	if strings.Contains(overlap, ghost.Render(" ")) {
		t.Fatalf("ghost rendered under the player cursor: %q", overlap)
	}
}

func TestColorTextUntypedSyntaxMultibyteTrueColor(t *testing.T) {
	forceTrueColor(t)
	p := testPalette()
	text := "// héllo 世界\nvar x int = 42"
	g := codeGame(t, text)
	lines := splitLines(text, 80, true)
	tokens := syntax.Tokenize("go", text)
	out := colorText(g, p, lines, 0, len(lines), -1, tokens)

	foreground := lipgloss.NewStyle().Foreground(p.Foreground)
	dimmed := func(c lipgloss.Color) lipgloss.Style {
		return lipgloss.NewStyle().Foreground(p.Dim(c))
	}

	if !strings.Contains(out, foreground.Render("世")) {
		t.Fatalf("untyped comment not rendered with foreground: %q", out)
	}
	if strings.Contains(out, lipgloss.NewStyle().Foreground(p.Dim(p.Comment)).Render("世")) {
		t.Fatal("untyped comment was dimmed")
	}
	if !strings.Contains(out, foreground.Render("x")) {
		t.Fatal("untyped plain text not rendered with foreground")
	}
	if !strings.Contains(out, dimmed(p.Keyword).Render("v")) {
		t.Fatalf("keyword after multibyte comment lost byte alignment: %q", out)
	}
	if !strings.Contains(out, dimmed(p.Type).Render("n")) {
		t.Fatal("untyped type not dimmed")
	}
	if !strings.Contains(out, dimmed(p.Number).Render("4")) {
		t.Fatal("untyped number not dimmed")
	}
}

func TestColorTextNoColorFallback(t *testing.T) {
	prev := lipgloss.ColorProfile()
	lipgloss.SetColorProfile(termenv.Ascii)
	t.Cleanup(func() { lipgloss.SetColorProfile(prev) })

	p := testPalette()
	text := "var x = 42"
	g := codeGame(t, text)
	lines := splitLines(text, 80, true)
	out := colorText(g, p, lines, 0, len(lines), -1, syntax.Tokenize("go", text))
	if strings.Contains(out, "\x1b") {
		t.Fatalf("no-color profile emitted escapes: %q", out)
	}
	if out != text {
		t.Fatalf("no-color render %q, want %q", out, text)
	}
}

func TestSyntaxStylesUntypedCommentUsesForeground(t *testing.T) {
	p := testPalette()
	typed, untyped := syntaxStyles(p)

	syntaxColors := map[syntax.Kind]lipgloss.Color{
		syntax.Keyword:  p.Keyword,
		syntax.Type:     p.Type,
		syntax.String:   p.String,
		syntax.Number:   p.Number,
		syntax.Operator: p.Operator,
		syntax.Function: p.Function,
	}
	if got := typed[syntax.Plain].GetForeground(); got != p.Typed {
		t.Fatalf("typed plain = %q, want %q", got, p.Typed)
	}
	if got := typed[syntax.Comment].GetForeground(); got != p.Comment {
		t.Fatalf("typed comment = %q, want %q", got, p.Comment)
	}
	if got := untyped[syntax.Plain].GetForeground(); got != p.Foreground {
		t.Fatalf("untyped plain = %q, want %q", got, p.Foreground)
	}
	if got := untyped[syntax.Comment].GetForeground(); got != p.Foreground {
		t.Fatalf("untyped comment = %q, want foreground %q", got, p.Foreground)
	}
	for kind, color := range syntaxColors {
		if got := typed[kind].GetForeground(); got != color {
			t.Fatalf("typed kind %d = %q, want %q", kind, got, color)
		}
		if got := untyped[kind].GetForeground(); got != p.Dim(color) {
			t.Fatalf("untyped kind %d = %q, want %q", kind, got, p.Dim(color))
		}
	}
}

func TestSyntaxStylesPartialPaletteFallbacks(t *testing.T) {
	p := theme.Palette{
		Name:       "partial",
		Background: lipgloss.Color("#101010"),
		Foreground: lipgloss.Color("#7f7f7f"),
		Typed:      lipgloss.Color("#e6e6e6"),
		Error:      lipgloss.Color("#ff5555"),
		Cursor:     lipgloss.Color("#ffff00"),
		Accent:     lipgloss.Color("#55aaff"),
		Success:    lipgloss.Color("#50fa7b"),
	}
	typed, untyped := syntaxStyles(p)

	cases := []struct {
		kind         syntax.Kind
		typedColor   lipgloss.Color
		untypedColor lipgloss.Color
	}{
		{syntax.Plain, p.Typed, p.Foreground},
		{syntax.Keyword, p.Accent, p.Dim(p.Accent)},
		{syntax.Type, p.Accent, p.Dim(p.Accent)},
		{syntax.String, p.Success, p.Dim(p.Success)},
		{syntax.Number, p.Accent, p.Dim(p.Accent)},
		{syntax.Comment, p.Foreground, p.Foreground},
		{syntax.Operator, p.Typed, p.Dim(p.Typed)},
		{syntax.Function, p.Accent, p.Dim(p.Accent)},
	}
	for _, tc := range cases {
		if got := typed[tc.kind].GetForeground(); got != tc.typedColor {
			t.Fatalf("typed kind %d = %q, want fallback %q", tc.kind, got, tc.typedColor)
		}
		if got := untyped[tc.kind].GetForeground(); got != tc.untypedColor {
			t.Fatalf("untyped kind %d = %q, want fallback %q", tc.kind, got, tc.untypedColor)
		}
	}
}
