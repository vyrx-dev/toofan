package lang

import (
	"embed"
	"io/fs"
	"math/rand"
	"sort"
	"strings"
)

//go:embed data
var dataFS embed.FS

type Snippet struct {
	Topic   string
	Content string
}

type langData struct {
	Name     string
	Words    []string
	EasyWords   []string
	MediumWords []string
	HardWords   []string
	Snippets []Snippet
}

var languages = map[string]*langData{}

// Names holds code language names (excludes english), sorted
var Names []string

// parseLesson extracts a snippet from a lesson file.
// Leading comments are stripped from the typed content.
// Supports // (go/js/dart), # (shell), and -- (lua) comment styles.
// The first "Topic:" comment becomes the display heading.
func parseLesson(content string) []Snippet {
	lines := strings.Split(strings.TrimSpace(content), "\n")
	var topic string
	codeStart := 0

	// scan leading comments for metadata, find where code begins
	for i, line := range lines {
		trimmed := strings.TrimSpace(line)
		if trimmed == "" {
			continue
		}

		// check if this is a comment line (any supported prefix)
		isComment := strings.HasPrefix(trimmed, "//") ||
			strings.HasPrefix(trimmed, "#") ||
			strings.HasPrefix(trimmed, "--")

		if !isComment {
			break
		}

		// extract "Topic:" from any comment style
		if topic == "" {
			for _, prefix := range []string{"// Topic: ", "# Topic: ", "-- Topic: "} {
				if strings.HasPrefix(trimmed, prefix) {
					topic = strings.TrimSpace(strings.TrimPrefix(trimmed, prefix))
				}
			}
		}

		codeStart = i + 1
	}

	// skip blank lines between comments and code
	for codeStart < len(lines) && strings.TrimSpace(lines[codeStart]) == "" {
		codeStart++
	}

	codeText := strings.TrimSpace(strings.Join(lines[codeStart:], "\n"))
	if len(codeText) == 0 {
		return nil
	}
	if topic == "" {
		topic = "Code Snippet"
	}
	return []Snippet{{Topic: topic, Content: codeText}}
}

func init() {
	// Discover languages by looking at data/* directories
	entries, err := fs.ReadDir(dataFS, "data")
	if err != nil {
		return
	}

	for _, e := range entries {
		if !e.IsDir() {
			continue
		}
		name := e.Name()
		ld := &langData{Name: name}

		// Read easy.txt
		if raw, err := fs.ReadFile(dataFS, "data/"+name+"/easy.txt"); err == nil {
			words := strings.Fields(string(raw))
			ld.EasyWords = append(ld.EasyWords, words...)
			ld.Words = append(ld.Words, words...)
		}

		// Read medium.txt
		if raw, err := fs.ReadFile(dataFS, "data/"+name+"/medium.txt"); err == nil {
			words := strings.Fields(string(raw))
			ld.MediumWords = append(ld.MediumWords, words...)
			ld.Words = append(ld.Words, words...)
		}

		// Read hard.txt
		if raw, err := fs.ReadFile(dataFS, "data/"+name+"/hard.txt"); err == nil {
			words := strings.Fields(string(raw))
			ld.HardWords = append(ld.HardWords, words...)
			ld.Words = append(ld.Words, words...)
		}

		lessons, _ := fs.ReadDir(dataFS, "data/"+name)
		for _, lesson := range lessons {
			if lesson.IsDir() {
				continue
			}
			path := "data/" + name + "/" + lesson.Name()
			if raw, err := fs.ReadFile(dataFS, path); err == nil {
				snips := parseLesson(string(raw))
				ld.Snippets = append(ld.Snippets, snips...)
			}
		}

		if len(ld.Words) > 0 || len(ld.Snippets) > 0 {
			languages[name] = ld
			if name != "english" {
				Names = append(Names, name)
			}
		}
	}
	sort.Strings(Names)
}

// RandomWords picks random words for the word-mode typing test
func RandomWords(name string, difficulty string, count int) []string {
	ld, ok := languages[name]
	if !ok || len(ld.Words) == 0 {
		ld = languages["english"]
	}

	var wordList []string
	switch difficulty {
	case "easy":
		wordList = ld.EasyWords
	case "medium":
		wordList = ld.MediumWords
	case "hard":
		wordList = ld.HardWords
	default:
		wordList = ld.Words
	}

	if len(wordList) == 0 {
		wordList = ld.Words // fallback to general words
	}

	if len(wordList) == 0 {
		return []string{"hello", "world"}
	}

	out := make([]string, count)
	for i := range out {
		out[i] = wordList[rand.Intn(len(wordList))]
	}
	return out
}

// RandomSnippet picks a random code snippet for code-mode typing.
func RandomSnippet(name string, difficulty string) Snippet {
	ld, ok := languages[name]
	if !ok || len(ld.Snippets) == 0 {
		return Snippet{
			Topic:   "Fallback Words",
			Content: strings.Join(RandomWords(name, difficulty, 50), " "),
		}
	}

	return ld.Snippets[rand.Intn(len(ld.Snippets))]
}

// GetSnippets returns all snippets for a given language
func GetSnippets(name string) []Snippet {
	if ld, ok := languages[name]; ok {
		return ld.Snippets
	}
	return nil
}

func WeakKeyWords(name string, difficulty string, weakKeys []string, count int) []string {
	pool := wordPool(name, difficulty)
	if len(pool) == 0 {
		return []string{"hello", "world"}
	}
	if len(weakKeys) == 0 {
		return RandomWords(name, difficulty, count)
	}

	weights := make(map[rune]int, len(weakKeys))
	for i, k := range weakKeys {
		for _, r := range strings.ToLower(k) {
			weights[r] = len(weakKeys) - i
			break
		}
	}

	type scored struct {
		word  string
		score int
	}
	scorePool := func(words []string) []scored {
		var res []scored
		seen := make(map[string]bool, len(words))
		for _, w := range words {
			if seen[w] {
				continue
			}
			seen[w] = true
			s := 0
			for _, r := range strings.ToLower(w) {
				s += weights[r]
			}
			if s > 0 {
				res = append(res, scored{word: w, score: s})
			}
		}
		return res
	}

	targeted := scorePool(pool)
	if len(targeted) < 5 {
		if all := wordPool(name, ""); len(all) > len(pool) {
			if wider := scorePool(all); len(wider) > len(targeted) {
				targeted = wider
			}
		}
	}

	if len(targeted) == 0 {
		return RandomWords(name, difficulty, count)
	}

	sort.Slice(targeted, func(i, j int) bool {
		return targeted[i].score > targeted[j].score
	})

	topLimit := min(len(targeted), 60)
	topWords := make([]string, topLimit)
	for i := 0; i < topLimit; i++ {
		topWords[i] = targeted[i].word
	}

	out := make([]string, count)
	prev := ""
	for i := range out {
		src := topWords
		if rand.Intn(4) == 0 {
			src = pool
		}
		pick := src[rand.Intn(len(src))]
		if len(src) > 1 && pick == prev {
			pick = src[(rand.Intn(len(src)-1)+1)%len(src)]
		}
		out[i] = pick
		prev = pick
	}
	return out
}

func WeakKeySnippet(name string, weakKeys []string) Snippet {
	ld, ok := languages[name]
	if !ok || len(ld.Snippets) == 0 {
		return RandomSnippet(name, "easy")
	}
	if len(weakKeys) == 0 {
		return RandomSnippet(name, "easy")
	}

	targets := make(map[rune]int, len(weakKeys))
	for i, k := range weakKeys {
		for _, r := range strings.ToLower(k) {
			targets[r] = len(weakKeys) - i
			break
		}
	}

	type scoredSnippet struct {
		snip  Snippet
		score float64
	}
	scored := make([]scoredSnippet, len(ld.Snippets))
	for i, sn := range ld.Snippets {
		hits := 0
		for _, r := range strings.ToLower(sn.Content) {
			hits += targets[r]
		}
		density := 0.0
		if len(sn.Content) > 0 {
			density = float64(hits) / float64(len(sn.Content))
		}
		scored[i] = scoredSnippet{snip: sn, score: density}
	}

	sort.Slice(scored, func(i, j int) bool {
		return scored[i].score > scored[j].score
	})

	topN := min(len(scored), 3)
	return scored[rand.Intn(topN)].snip
}

func wordPool(name string, difficulty string) []string {
	ld, ok := languages[name]
	if !ok || len(ld.Words) == 0 {
		ld = languages["english"]
	}
	if ld == nil {
		return nil
	}
	var list []string
	switch difficulty {
	case "easy":
		list = ld.EasyWords
	case "medium":
		list = ld.MediumWords
	case "hard":
		list = ld.HardWords
	default:
		list = ld.Words
	}
	if len(list) == 0 {
		list = ld.Words
	}
	return list
}
