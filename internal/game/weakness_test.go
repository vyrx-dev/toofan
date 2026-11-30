package game

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestCanonicalKey(t *testing.T) {
	if k, ok := CanonicalKey('A'); !ok || k != "a" {
		t.Fatalf("expected 'a', got %q (%v)", k, ok)
	}
	if k, ok := CanonicalKey('{'); !ok || k != "{" {
		t.Fatalf("expected '{', got %q (%v)", k, ok)
	}
	if _, ok := CanonicalKey(' '); ok {
		t.Fatalf("expected space to be ignored")
	}
	if _, ok := CanonicalKey('\n'); ok {
		t.Fatalf("expected newline to be ignored")
	}
}

func TestRankWeakKeysAndMerge(t *testing.T) {
	s1 := map[string]KeyStat{
		"e": {Hits: 20, Misses: 1, TotalMS: 2000},
		"z": {Hits: 10, Misses: 4, TotalMS: 2500},
		"{": {Hits: 8, Misses: 5, TotalMS: 2800},
	}
	s2 := map[string]KeyStat{
		"e": {Hits: 10, Misses: 0, TotalMS: 1000},
		"q": {Hits: 6, Misses: 0, TotalMS: 600},
	}

	merged := MergeKeyStats(s1, s2)
	if merged["e"].Hits != 30 || merged["e"].Misses != 1 {
		t.Fatalf("unexpected merged stat for 'e': %+v", merged["e"])
	}

	ranked := RankWeakKeys(merged, 3)
	if len(ranked) != 3 {
		t.Fatalf("expected 3 weak keys, got %d", len(ranked))
	}
	if ranked[0].Key != "{" {
		t.Fatalf("expected '{' to rank weakest, got %q (%+v)", ranked[0].Key, ranked)
	}
	if ranked[1].Key != "z" {
		t.Fatalf("expected 'z' to rank second weakest, got %q", ranked[1].Key)
	}
}

func TestTypeCharRecordsKeyStats(t *testing.T) {
	g := New(30, "words", "english", "easy")
	g.SetText("ab{")
	g.TypeChar('a')
	g.TypeChar('x')
	g.TypeChar('{')

	ks := g.KeyStats()
	if ks["a"].Hits != 1 || ks["a"].Misses != 0 {
		t.Fatalf("unexpected stat for 'a': %+v", ks["a"])
	}
	if ks["b"].Hits != 1 || ks["b"].Misses != 1 {
		t.Fatalf("unexpected stat for 'b': %+v", ks["b"])
	}
	if ks["{"].Hits != 1 || ks["{"].Misses != 0 {
		t.Fatalf("unexpected stat for '{': %+v", ks["{"])
	}
}

func TestNewWordDrillAndWeakDrill(t *testing.T) {
	wd := NewWordDrill(30, []string{"alpha", "beta", "gamma"})
	if wd.DrillLabel() != "missed words" {
		t.Fatalf("unexpected drill label: %q", wd.DrillLabel())
	}
	words := strings.Fields(wd.Text())
	if len(words) != 120 {
		t.Fatalf("expected 120 words, got %d", len(words))
	}
	for i := 1; i < len(words); i++ {
		if words[i] == words[i-1] {
			t.Fatalf("adjacent duplicate word at index %d: %q", i, words[i])
		}
	}

	wkWords := NewWeakDrill(30, "words", "english", "easy", []string{"z", "q", "x"})
	if !strings.HasPrefix(wkWords.DrillLabel(), "weak keys") {
		t.Fatalf("unexpected weak drill label: %q", wkWords.DrillLabel())
	}
	if len(strings.Fields(wkWords.Text())) != 200 {
		t.Fatalf("expected 200 words in weak drill, got %d", len(strings.Fields(wkWords.Text())))
	}

	wkCode := NewWeakDrill(30, "code", "go", "easy", []string{"{", "}", ":"})
	if !wkCode.CodeMode || wkCode.Text() == "" {
		t.Fatalf("expected non-empty code weak drill")
	}
}

func TestSaveAndLoadKeyStats(t *testing.T) {
	origDir := dataDir
	dataDir = t.TempDir()
	defer func() { dataDir = origDir }()

	SaveKeyStats(map[string]KeyStat{
		"a": {Hits: 5, Misses: 1, TotalMS: 500},
	})
	SaveKeyStats(map[string]KeyStat{
		"a": {Hits: 3, Misses: 2, TotalMS: 400},
		"{": {Hits: 4, Misses: 2, TotalMS: 800},
	})

	loaded := LoadKeyStats()
	if loaded["a"].Hits != 8 || loaded["a"].Misses != 3 || loaded["a"].TotalMS != 900 {
		t.Fatalf("unexpected persisted 'a' stat: %+v", loaded["a"])
	}
	if loaded["{"].Hits != 4 || loaded["{"].Misses != 2 {
		t.Fatalf("unexpected persisted '{' stat: %+v", loaded["{"])
	}

	if _, err := os.Stat(filepath.Join(dataDir, "keystats.json")); err != nil {
		t.Fatalf("expected keystats.json to exist: %v", err)
	}
}
