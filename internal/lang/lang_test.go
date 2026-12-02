package lang

import (
	"strings"
	"testing"
)

func TestWeakKeyWordsBias(t *testing.T) {
	words := WeakKeyWords("english", "easy", []string{"z", "x", "q"}, 100)
	if len(words) != 100 {
		t.Fatalf("expected 100 words, got %d", len(words))
	}

	hits := 0
	for _, w := range words {
		if strings.ContainsAny(strings.ToLower(w), "zxq") {
			hits++
		}
	}
	if hits < 40 {
		t.Fatalf("expected strong bias toward weak keys, got only %d/100 matching words", hits)
	}
}

func TestWeakKeySnippet(t *testing.T) {
	sn := WeakKeySnippet("go", []string{"{", "}", ":"})
	if sn.Content == "" {
		t.Fatalf("expected non-empty snippet")
	}
}
