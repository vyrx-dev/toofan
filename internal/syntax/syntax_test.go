package syntax

import (
	"strings"
	"testing"
)

func assertToken(t *testing.T, lang, code, needle string, want Kind) {
	t.Helper()
	tokens := Tokenize(lang, code)
	if len(tokens) != len(code) {
		t.Fatalf("%s: token len %d != code len %d", lang, len(tokens), len(code))
	}
	idx := strings.Index(code, needle)
	if idx < 0 {
		t.Fatalf("needle %q not found in %q", needle, code)
	}
	for i := idx; i < idx+len(needle); i++ {
		if tokens[i] != want {
			t.Fatalf("%s: token for %q byte %d (%q) = %d, want %d", lang, needle, i-idx, code[i], tokens[i], want)
		}
	}
}

func TestTokenizeGo(t *testing.T) {
	code := `func main() {
    name := "toofan" // greeting
    n := 42
    var x int = n
    fmt.Println(name, x)
}`
	assertToken(t, "go", code, "func", Keyword)
	assertToken(t, "go", code, "main", Function)
	assertToken(t, "go", code, ":=", Operator)
	assertToken(t, "go", code, `"toofan"`, String)
	assertToken(t, "go", code, "// greeting", Comment)
	assertToken(t, "go", code, "42", Number)
	assertToken(t, "go", code, "int", Type)
	assertToken(t, "go", code, "Println", Function)
}

func TestTokenizeRustLifetimesAndMacros(t *testing.T) {
	code := `fn first<'a>(s: &'a str) -> Option<char> {
    let ch = 'x';
    println!("{}", s);
    Some(ch)
}`
	assertToken(t, "rust", code, "fn", Keyword)
	assertToken(t, "rust", code, "'a", Type)
	assertToken(t, "rust", code, "str", Type)
	assertToken(t, "rust", code, "Option", Type)
	assertToken(t, "rust", code, "'x'", String)
	assertToken(t, "rust", code, "println!", Function)
}

func TestTokenizePython(t *testing.T) {
	code := `# comment
def greet(name: str):
    msg = f"hi {name}"
    doc = """hello"""
    return len(msg)`
	assertToken(t, "python", code, "# comment", Comment)
	assertToken(t, "python", code, "def", Keyword)
	assertToken(t, "python", code, "greet", Function)
	assertToken(t, "python", code, "str", Type)
	assertToken(t, "python", code, `f"hi {name}"`, String)
	assertToken(t, "python", code, `"""hello"""`, String)
	assertToken(t, "python", code, "len", Function)
}

func TestTokenizeLuaAndShellAndC(t *testing.T) {
	luaCode := `--[[ block ]]
local x = 10
print(tostring(x))`
	assertToken(t, "lua", luaCode, "--[[ block ]]", Comment)
	assertToken(t, "lua", luaCode, "local", Keyword)
	assertToken(t, "lua", luaCode, "10", Number)
	assertToken(t, "lua", luaCode, "tostring", Function)

	shCode := `#!/bin/bash
echo "${HOME}" $1`
	assertToken(t, "shell", shCode, "#!/bin/bash", Comment)
	assertToken(t, "shell", shCode, "echo", Function)
	assertToken(t, "shell", shCode, "$1", Type)

	cCode := `#include <stdio.h>
/* block */
size_t n = 0xff;`
	assertToken(t, "c", cCode, "#include", Keyword)
	assertToken(t, "c", cCode, "/* block */", Comment)
	assertToken(t, "c", cCode, "size_t", Type)
	assertToken(t, "c", cCode, "0xff", Number)
}

func FuzzTokenize(f *testing.F) {
	seeds := []struct{ language, text string }{
		{"", ""},
		{"", "package main"},
		{"unknown", "func main() {}"},
		{"go", "func main() {\n\tname := \"toofan\" // greeting\n}"},
		{"go", "/* unterminated comment"},
		{"python", "msg = f\"unterminated string"},
		{"python", "doc = \"\"\"unterminated triple"},
		{"go", "s := `unterminated backtick"},
		{"rust", "fn first<'a>(s: &'a str) {}"},
		{"go", "var 世界 = \"héllo\""},
		{"c", "#include <stdio.h>\n/* 世界 */\n"},
		{"go", string([]byte{0xff, 0xfe, 0x00, 'x', '\n'})},
	}
	for _, s := range seeds {
		f.Add(s.language, s.text)
	}
	f.Fuzz(func(t *testing.T, language, text string) {
		tokens := Tokenize(language, text)
		if len(tokens) != len(text) {
			t.Fatalf("Tokenize(%q, %q) returned %d tokens for %d bytes", language, text, len(tokens), len(text))
		}
		for i, k := range tokens {
			if k > Function {
				t.Fatalf("Tokenize(%q, %q) byte %d: kind %d out of range Plain..Function", language, text, i, k)
			}
		}
	})
}
