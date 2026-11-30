package theme

import (
	"strings"
	"testing"

	"github.com/charmbracelet/lipgloss"
)

func TestAllThemesHaveSyntaxColorsAndDim(t *testing.T) {
	for _, p := range All {
		if p.Keyword == "" || p.Type == "" || p.String == "" || p.Number == "" || p.Comment == "" || p.Operator == "" || p.Function == "" {
			t.Fatalf("theme %q is missing one or more syntax colors", p.Name)
		}

		dimmed := p.Dim(p.Keyword)
		if p.Name == "chameleon" {
			if dimmed != p.Foreground {
				t.Fatalf("chameleon Dim expected fallback %q, got %q", p.Foreground, dimmed)
			}
			continue
		}
		if !strings.HasPrefix(string(dimmed), "#") || len(dimmed) != 7 {
			t.Fatalf("theme %q Dim(%q) = %q, expected #rrggbb", p.Name, p.Keyword, dimmed)
		}
		if dimmed == p.Keyword {
			t.Fatalf("theme %q Dim(%q) did not dim color", p.Name, p.Keyword)
		}
	}

	// Non-hex fallback safety
	if got := TokyoNight.Dim(lipgloss.Color("12")); got != TokyoNight.Foreground {
		t.Fatalf("expected ANSI fallback to Foreground, got %q", got)
	}
}
