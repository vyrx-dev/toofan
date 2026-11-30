package tui

import (
	"testing"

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
