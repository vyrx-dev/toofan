package tui

import (
	"strings"
	"testing"

	"github.com/vyrx-dev/toofan/internal/game"
	"github.com/vyrx-dev/toofan/internal/theme"
)

func TestViewHeatmapRenders(t *testing.T) {
	m := New()
	m.width = 120
	m.height = 45
	m.prof = profileData{
		KeyStats: map[string]game.KeyStat{
			"e": {Hits: 30, Misses: 1, TotalMS: 3000},
			"q": {Hits: 10, Misses: 4, TotalMS: 2600},
			"{": {Hits: 8, Misses: 3, TotalMS: 2400},
		},
	}

	out := m.viewHeatmap(theme.TokyoNight, 84)
	for _, want := range []string{"keyboard heatmap", "weakest keys", "code symbols", "TAB", "CAPS", "SHIFT", "ENTER", "SPACE"} {
		if !strings.Contains(out, want) {
			t.Fatalf("expected heatmap view to contain %q", want)
		}
	}
}

func TestBottomRowForOS(t *testing.T) {
	base := ansi60Full[len(ansi60Full)-1]

	mac := bottomRowForOS(base, "darwin")
	if mac[1].label != "OPT" || mac[2].label != "CMD" {
		t.Fatalf("unexpected darwin mods: %q %q", mac[1].label, mac[2].label)
	}

	win := bottomRowForOS(base, "windows")
	if win[1].label != "WIN" || win[2].label != "ALT" || win[4].label != "ALT" || win[5].label != "WIN" {
		t.Fatalf("unexpected windows mods: %+v", win)
	}

	lin := bottomRowForOS(base, "linux")
	if lin[1].label != "META" || lin[2].label != "ALT" || lin[4].label != "ALT" || lin[5].label != "META" {
		t.Fatalf("unexpected linux mods: %+v", lin)
	}
}
