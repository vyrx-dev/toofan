package syntax

import "strings"

type Kind uint8

const (
	Plain Kind = iota
	Keyword
	Type
	String
	Number
	Comment
	Operator
	Function
)

func Tokenize(language string, text string) []Kind {
	n := len(text)
	tokens := make([]Kind, n)
	if n == 0 {
		return tokens
	}

	spec := specFor(strings.ToLower(language))
	i := 0
	for i < n {
		if spec.blockCommentStart != "" && strings.HasPrefix(text[i:], spec.blockCommentStart) {
			end := strings.Index(text[i+len(spec.blockCommentStart):], spec.blockCommentEnd)
			next := n
			if end >= 0 {
				next = i + len(spec.blockCommentStart) + end + len(spec.blockCommentEnd)
			}
			fill(tokens, i, next, Comment)
			i = next
			continue
		}

		if spec.lineComment != "" && strings.HasPrefix(text[i:], spec.lineComment) {
			next := lineEnd(text, i)
			fill(tokens, i, next, Comment)
			i = next
			continue
		}

		if spec.cPreprocessor && text[i] == '#' && isLineStart(text, i) {
			start := i
			i++
			for i < n && (text[i] == ' ' || text[i] == '\t') {
				i++
			}
			for i < n && isIdentPart(text[i]) {
				i++
			}
			fill(tokens, start, i, Keyword)
			continue
		}

		if spec.shellVars && text[i] == '$' {
			next := scanShellVar(text, i)
			fill(tokens, i, next, Type)
			i = next
			continue
		}

		if text[i] == '@' && i+1 < n && isIdentStart(text[i+1]) {
			start := i
			i++
			for i < n && isIdentPart(text[i]) {
				i++
			}
			fill(tokens, start, i, Type)
			continue
		}

		if spec.tripleQuote && (strings.HasPrefix(text[i:], `"""`) || strings.HasPrefix(text[i:], `'''`)) {
			quote := text[i : i+3]
			next := scanTripleString(text, i, quote)
			fill(tokens, i, next, String)
			i = next
			continue
		}

		if isStringPrefix(text, i, spec) {
			start := i
			i++
			if spec.tripleQuote && (strings.HasPrefix(text[i:], `"""`) || strings.HasPrefix(text[i:], `'''`)) {
				next := scanTripleString(text, i, text[i:i+3])
				fill(tokens, start, next, String)
				i = next
				continue
			}
			next := scanQuoted(text, i, text[i])
			fill(tokens, start, next, String)
			i = next
			continue
		}

		if text[i] == '"' {
			next := scanQuoted(text, i, '"')
			fill(tokens, i, next, String)
			i = next
			continue
		}

		if text[i] == '\'' {
			if spec.rustLifetimes && isRustLifetime(text, i) {
				start := i
				i++
				for i < n && isIdentPart(text[i]) {
					i++
				}
				fill(tokens, start, i, Type)
				continue
			}
			next := scanQuoted(text, i, '\'')
			fill(tokens, i, next, String)
			i = next
			continue
		}

		if spec.backtickString && text[i] == '`' {
			next := scanBacktick(text, i)
			fill(tokens, i, next, String)
			i = next
			continue
		}

		if isDigit(text[i]) && (i == 0 || !isIdentPart(text[i-1])) {
			next := scanNumber(text, i)
			fill(tokens, i, next, Number)
			i = next
			continue
		}

		if isIdentStart(text[i]) {
			start := i
			i++
			for i < n && isIdentPart(text[i]) {
				i++
			}
			word := text[start:i]
			kind := classifyIdent(word, text, i, spec)
			if spec.rustLifetimes && i < n && text[i] == '!' {
				i++
				kind = Function
			}
			fill(tokens, start, i, kind)
			continue
		}

		if isOperatorByte(text[i]) {
			tokens[i] = Operator
			i++
			continue
		}

		i++
	}

	return tokens
}

func classifyIdent(word, text string, end int, spec langSpec) Kind {
	if spec.keywords[word] {
		return Keyword
	}
	if spec.types[word] {
		return Type
	}
	if spec.builtins[word] {
		return Function
	}
	if nextNonSpace(text, end) == '(' {
		return Function
	}
	if isPascalCase(word) {
		return Type
	}
	return Plain
}

func fill(tokens []Kind, start, end int, k Kind) {
	for i := start; i < end && i < len(tokens); i++ {
		tokens[i] = k
	}
}

func lineEnd(text string, i int) int {
	for i < len(text) && text[i] != '\n' {
		i++
	}
	return i
}

func isLineStart(text string, i int) bool {
	for j := i - 1; j >= 0; j-- {
		if text[j] == '\n' {
			return true
		}
		if text[j] != ' ' && text[j] != '\t' {
			return false
		}
	}
	return true
}

func scanQuoted(text string, start int, quote byte) int {
	i := start + 1
	for i < len(text) {
		if text[i] == '\\' && i+1 < len(text) {
			i += 2
			continue
		}
		if text[i] == quote {
			return i + 1
		}
		if text[i] == '\n' {
			return i
		}
		i++
	}
	return len(text)
}

func scanBacktick(text string, start int) int {
	i := start + 1
	for i < len(text) {
		if text[i] == '\\' && i+1 < len(text) {
			i += 2
			continue
		}
		if text[i] == '`' {
			return i + 1
		}
		i++
	}
	return len(text)
}

func scanTripleString(text string, start int, quote string) int {
	idx := strings.Index(text[start+3:], quote)
	if idx < 0 {
		return len(text)
	}
	return start + 3 + idx + 3
}

func scanNumber(text string, start int) int {
	i := start
	n := len(text)
	if text[i] == '0' && i+1 < n && (text[i+1] == 'x' || text[i+1] == 'X' || text[i+1] == 'b' || text[i+1] == 'B' || text[i+1] == 'o' || text[i+1] == 'O') {
		i += 2
		for i < n && (isHexDigit(text[i]) || text[i] == '_') {
			i++
		}
		return scanNumSuffix(text, i)
	}
	for i < n && (isDigit(text[i]) || text[i] == '_') {
		i++
	}
	if i+1 < n && text[i] == '.' && isDigit(text[i+1]) {
		i++
		for i < n && (isDigit(text[i]) || text[i] == '_') {
			i++
		}
	}
	if i < n && (text[i] == 'e' || text[i] == 'E') {
		j := i + 1
		if j < n && (text[j] == '+' || text[j] == '-') {
			j++
		}
		if j < n && isDigit(text[j]) {
			i = j
			for i < n && (isDigit(text[i]) || text[i] == '_') {
				i++
			}
		}
	}
	return scanNumSuffix(text, i)
}

func scanNumSuffix(text string, i int) int {
	for i < len(text) && isIdentPart(text[i]) {
		i++
	}
	return i
}

func scanShellVar(text string, start int) int {
	n := len(text)
	if start+1 >= n {
		return start + 1
	}
	next := text[start+1]
	if next == '{' {
		i := start + 2
		for i < n && text[i] != '}' && text[i] != '\n' {
			i++
		}
		if i < n && text[i] == '}' {
			i++
		}
		return i
	}
	if next == '(' {
		return start + 2
	}
	if strings.ContainsRune("*@#?$!-0123456789", rune(next)) {
		return start + 2
	}
	i := start + 1
	for i < n && isIdentPart(text[i]) {
		i++
	}
	return i
}

func isStringPrefix(text string, i int, spec langSpec) bool {
	if !spec.tripleQuote || i+1 >= len(text) {
		return false
	}
	if i > 0 && isIdentPart(text[i-1]) {
		return false
	}
	ch := text[i]
	if ch != 'f' && ch != 'r' && ch != 'b' && ch != 'u' && ch != 'F' && ch != 'R' && ch != 'B' {
		return false
	}
	return text[i+1] == '"' || text[i+1] == '\''
}

func isRustLifetime(text string, i int) bool {
	n := len(text)
	if i+1 >= n || !isIdentStart(text[i+1]) {
		return false
	}
	// Character literal like 'a' has closing single quote at i+2
	if i+2 < n && text[i+2] == '\'' {
		return false
	}
	return true
}

func nextNonSpace(text string, i int) byte {
	for i < len(text) && (text[i] == ' ' || text[i] == '\t') {
		i++
	}
	if i < len(text) {
		return text[i]
	}
	return 0
}

func isPascalCase(word string) bool {
	if len(word) < 2 || word[0] < 'A' || word[0] > 'Z' {
		return false
	}
	for i := 1; i < len(word); i++ {
		if word[i] >= 'a' && word[i] <= 'z' {
			return true
		}
	}
	return false
}

func isIdentStart(b byte) bool {
	return (b >= 'a' && b <= 'z') || (b >= 'A' && b <= 'Z') || b == '_'
}

func isIdentPart(b byte) bool {
	return isIdentStart(b) || isDigit(b)
}

func isDigit(b byte) bool {
	return b >= '0' && b <= '9'
}

func isHexDigit(b byte) bool {
	return isDigit(b) || (b >= 'a' && b <= 'f') || (b >= 'A' && b <= 'F')
}

func isOperatorByte(b byte) bool {
	switch b {
	case '+', '-', '*', '/', '%', '=', '!', '<', '>', '&', '|', '^', '~', '?', ':':
		return true
	}
	return false
}
