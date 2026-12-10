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

func TestSyntaxCache(t *testing.T) {
	g := codeGame(t, "def greet(): pass")
	m := model{game: g, lang: "go", syntaxOn: true}
	m.syncSyntax()

	cached := m.syntaxTokens
	if len(cached) != len(g.Text()) || cached[0] == syntax.Keyword {
		t.Fatalf("unexpected go tokens: %v", cached)
	}
	m.syncSyntax()
	if &cached[0] != &m.syntaxTokens[0] {
		t.Fatal("unchanged text was re-tokenized")
	}

	m.lang = "python"
	m.syncSyntax()
	if m.syntaxTokens[0] != syntax.Keyword {
		t.Fatal("same text was not re-tokenized after language change")
	}

	g.SetText("42")
	m.syncSyntax()
	if tokens := m.syntaxTokens; len(tokens) != 2 || tokens[0] != syntax.Number {
		t.Fatalf("stale text cache was not refreshed: %v", tokens)
	}
}

func TestColorTextTrueColor(t *testing.T) {
	forceTrueColor(t)
	p := theme.Gruvbox
	text := "var x = 42 /* 世界 */ var y = 1"
	g := codeGame(t, text)
	for _, ch := range "vxr x" {
		g.TypeChar(ch)
	}
	if !g.Errors()[1] {
		t.Fatalf("expected typed error at 1, got %v", g.Errors())
	}

	lines := splitLines(text, 80, true)
	tokens := syntax.Tokenize("go", text)
	style := lipgloss.NewStyle()
	cursor := lipgloss.NewStyle().Foreground(p.Background).Background(p.Cursor)
	ghost := lipgloss.NewStyle().Foreground(p.Accent).Underline(true)
	bad := lipgloss.NewStyle().Foreground(p.Error).Underline(true)

	out := colorText(g, p, lines, 0, len(lines), 6, tokens)
	for name, want := range map[string]string{
		"cursor":          cursor.Render(" "),
		"ghost":           ghost.Render("="),
		"typed keyword":   style.Foreground(p.Keyword).Render("v"),
		"typed error":     bad.Render("a"),
		"untyped comment": style.Foreground(p.Foreground).Render("世"),
		"after multibyte": style.Foreground(p.Dim(p.Keyword)).Render("v"),
	} {
		if !strings.Contains(out, want) {
			t.Errorf("%s: missing %q in %q", name, want, out)
		}
	}

	overlap := colorText(g, p, lines, 0, len(lines), 5, tokens)
	if !strings.Contains(overlap, cursor.Render(" ")) || strings.Contains(overlap, ghost.Render(" ")) {
		t.Errorf("cursor did not win over ghost at the typed position: %q", overlap)
	}
}
