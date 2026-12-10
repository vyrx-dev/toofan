package syntax

type langSpec struct {
	lineComment       string
	blockCommentStart string
	blockCommentEnd   string
	backtickString    bool
	tripleQuote       bool
	rustLifetimes     bool
	cPreprocessor     bool
	shellVars         bool
	keywords          map[string]bool
	types             map[string]bool
	builtins          map[string]bool
}

func setOf(words ...string) map[string]bool {
	m := make(map[string]bool, len(words))
	for _, w := range words {
		m[w] = true
	}
	return m
}

func specFor(lang string) langSpec {
	switch lang {
	case "go":
		return langSpec{
			lineComment:       "//",
			blockCommentStart: "/*",
			blockCommentEnd:   "*/",
			backtickString:    true,
			keywords: setOf(
				"break", "case", "chan", "const", "continue", "default", "defer",
				"else", "fallthrough", "for", "func", "go", "goto", "if", "import",
				"interface", "map", "package", "range", "return", "select", "struct",
				"switch", "type", "var", "true", "false", "nil", "iota",
			),
			types: setOf(
				"any", "bool", "byte", "comparable", "complex64", "complex128",
				"error", "float32", "float64", "int", "int8", "int16", "int32",
				"int64", "rune", "string", "uint", "uint8", "uint16", "uint32",
				"uint64", "uintptr",
			),
			builtins: setOf(
				"append", "cap", "clear", "close", "complex", "copy", "delete",
				"imag", "len", "make", "max", "min", "new", "panic", "print",
				"println", "real", "recover",
			),
		}

	case "rust", "rs":
		return langSpec{
			lineComment:       "//",
			blockCommentStart: "/*",
			blockCommentEnd:   "*/",
			rustLifetimes:     true,
			keywords: setOf(
				"as", "async", "await", "break", "const", "continue", "crate",
				"dyn", "else", "enum", "extern", "false", "fn", "for", "if",
				"impl", "in", "let", "loop", "match", "mod", "move", "mut",
				"pub", "ref", "return", "self", "Self", "static", "struct",
				"super", "trait", "true", "type", "unsafe", "use", "where", "while",
			),
			types: setOf(
				"bool", "char", "str", "i8", "i16", "i32", "i64", "i128", "isize",
				"u8", "u16", "u32", "u64", "u128", "usize", "f32", "f64",
				"String", "Vec", "Option", "Result", "Box", "Rc", "Arc",
				"HashMap", "HashSet", "BTreeMap", "Some", "None", "Ok", "Err",
			),
		}

	case "python", "py":
		return langSpec{
			lineComment: "#",
			tripleQuote: true,
			keywords: setOf(
				"and", "as", "assert", "async", "await", "break", "case", "class",
				"continue", "def", "del", "elif", "else", "except", "finally",
				"for", "from", "global", "if", "import", "in", "is", "lambda",
				"match", "nonlocal", "not", "or", "pass", "raise", "return",
				"try", "while", "with", "yield", "True", "False", "None",
			),
			types: setOf(
				"int", "float", "str", "bool", "list", "dict", "set", "tuple",
				"bytes", "object", "type", "Exception", "ValueError", "KeyError",
				"TypeError", "Any", "Optional", "Union", "Callable",
			),
			builtins: setOf(
				"print", "len", "range", "open", "enumerate", "zip", "map",
				"filter", "sorted", "sum", "min", "max", "abs", "any", "all",
				"isinstance", "super", "input", "repr", "format",
			),
		}

	case "javascript", "js":
		return langSpec{
			lineComment:       "//",
			blockCommentStart: "/*",
			blockCommentEnd:   "*/",
			backtickString:    true,
			keywords: setOf(
				"async", "await", "break", "case", "catch", "class", "const",
				"continue", "debugger", "default", "delete", "do", "else", "export",
				"extends", "finally", "for", "from", "function", "if", "import",
				"in", "instanceof", "let", "new", "of", "return", "static", "super",
				"switch", "this", "throw", "try", "typeof", "var", "void", "while",
				"with", "yield", "true", "false", "null", "undefined",
			),
			types: setOf(
				"Array", "Boolean", "Date", "Error", "Function", "JSON", "Map",
				"Math", "Number", "Object", "Promise", "RegExp", "Set", "String",
				"Symbol", "BigInt", "console", "window", "document",
			),
		}

	case "typescript", "ts":
		return langSpec{
			lineComment:       "//",
			blockCommentStart: "/*",
			blockCommentEnd:   "*/",
			backtickString:    true,
			keywords: setOf(
				"abstract", "as", "asserts", "async", "await", "break", "case",
				"catch", "class", "const", "continue", "declare", "default",
				"delete", "do", "else", "enum", "export", "extends", "finally",
				"for", "from", "function", "get", "if", "implements", "import",
				"in", "infer", "instanceof", "interface", "is", "keyof", "let",
				"module", "namespace", "new", "of", "override", "private",
				"protected", "public", "readonly", "return", "satisfies", "set",
				"static", "super", "switch", "this", "throw", "try", "type",
				"typeof", "var", "void", "while", "yield", "true", "false",
				"null", "undefined",
			),
			types: setOf(
				"any", "bigint", "boolean", "never", "number", "object", "string",
				"symbol", "unknown", "Array", "Date", "Error", "Map", "Math",
				"Partial", "Pick", "Omit", "Promise", "Record", "Readonly",
				"Required", "Set", "console",
			),
		}

	case "c":
		return langSpec{
			lineComment:       "//",
			blockCommentStart: "/*",
			blockCommentEnd:   "*/",
			cPreprocessor:     true,
			keywords: setOf(
				"auto", "break", "case", "const", "continue", "default", "do",
				"else", "enum", "extern", "for", "goto", "if", "inline", "register",
				"restrict", "return", "sizeof", "static", "struct", "switch",
				"typedef", "union", "volatile", "while", "NULL", "true", "false",
			),
			types: setOf(
				"void", "char", "short", "int", "long", "float", "double",
				"signed", "unsigned", "bool", "size_t", "ssize_t", "uint8_t",
				"uint16_t", "uint32_t", "uint64_t", "int8_t", "int16_t",
				"int32_t", "int64_t", "FILE",
			),
		}

	case "cpp", "c++":
		return langSpec{
			lineComment:       "//",
			blockCommentStart: "/*",
			blockCommentEnd:   "*/",
			cPreprocessor:     true,
			keywords: setOf(
				"alignas", "alignof", "auto", "break", "case", "catch", "class",
				"concept", "const", "consteval", "constexpr", "constinit",
				"continue", "co_await", "co_return", "co_yield", "decltype",
				"default", "delete", "do", "else", "enum", "explicit", "export",
				"extern", "false", "final", "for", "friend", "goto", "if", "inline",
				"mutable", "namespace", "new", "noexcept", "nullptr", "operator",
				"override", "private", "protected", "public", "requires", "return",
				"sizeof", "static", "struct", "switch", "template", "this", "throw",
				"true", "try", "typedef", "typename", "union", "using", "virtual",
				"volatile", "while", "std",
			),
			types: setOf(
				"void", "bool", "char", "short", "int", "long", "float", "double",
				"signed", "unsigned", "size_t", "string", "vector", "map",
				"unordered_map", "set", "optional", "variant", "unique_ptr",
				"shared_ptr", "pair", "tuple", "thread", "future", "mutex",
			),
		}

	case "csharp", "cs":
		return langSpec{
			lineComment:       "//",
			blockCommentStart: "/*",
			blockCommentEnd:   "*/",
			keywords: setOf(
				"abstract", "as", "async", "await", "base", "break", "case",
				"catch", "checked", "class", "const", "continue", "default",
				"delegate", "do", "else", "enum", "event", "explicit", "extern",
				"false", "finally", "fixed", "for", "foreach", "from", "get",
				"goto", "group", "if", "implicit", "in", "init", "interface",
				"internal", "into", "is", "join", "let", "lock", "namespace",
				"new", "null", "operator", "orderby", "out", "override", "params",
				"partial", "private", "protected", "public", "readonly", "record",
				"ref", "return", "sealed", "select", "set", "sizeof", "static",
				"struct", "switch", "this", "throw", "true", "try", "typeof",
				"unchecked", "unsafe", "using", "var", "virtual", "where", "while",
				"yield",
			),
			types: setOf(
				"bool", "byte", "char", "decimal", "double", "dynamic", "float",
				"int", "long", "nint", "nuint", "object", "sbyte", "short",
				"string", "uint", "ulong", "ushort", "void", "Task", "List",
				"Dictionary", "IEnumerable", "Console", "File", "Path", "String",
			),
		}

	case "java":
		return langSpec{
			lineComment:       "//",
			blockCommentStart: "/*",
			blockCommentEnd:   "*/",
			keywords: setOf(
				"abstract", "assert", "break", "case", "catch", "class", "const",
				"continue", "default", "do", "else", "enum", "extends", "final",
				"finally", "for", "goto", "if", "implements", "import",
				"instanceof", "interface", "native", "new", "package", "private",
				"protected", "public", "record", "return", "sealed", "static",
				"super", "switch", "synchronized", "this", "throw", "throws",
				"transient", "try", "var", "volatile", "while", "yield", "true",
				"false", "null",
			),
			types: setOf(
				"boolean", "byte", "char", "double", "float", "int", "long",
				"short", "void", "String", "Integer", "Long", "Double", "Boolean",
				"Object", "List", "Map", "Set", "Optional", "Stream",
				"CompletableFuture", "System", "Collectors", "Arrays",
			),
		}

	case "dart":
		return langSpec{
			lineComment:       "//",
			blockCommentStart: "/*",
			blockCommentEnd:   "*/",
			tripleQuote:       true,
			keywords: setOf(
				"abstract", "as", "assert", "async", "await", "base", "break",
				"case", "catch", "class", "const", "continue", "covariant",
				"default", "deferred", "do", "else", "enum", "export", "extends",
				"extension", "external", "factory", "false", "final", "finally",
				"for", "get", "hide", "if", "implements", "import", "in",
				"interface", "is", "late", "library", "mixin", "new", "null", "on",
				"operator", "part", "required", "rethrow", "return", "sealed",
				"set", "show", "static", "super", "switch", "sync", "this",
				"throw", "true", "try", "typedef", "var", "when", "while", "with",
				"yield",
			),
			types: setOf(
				"bool", "double", "dynamic", "int", "num", "void", "Never",
				"Object", "String", "List", "Map", "Set", "Future", "Stream",
				"Iterable", "Duration", "DateTime",
			),
		}

	case "lua":
		return langSpec{
			lineComment:       "--",
			blockCommentStart: "--[[",
			blockCommentEnd:   "]]",
			keywords: setOf(
				"and", "break", "do", "else", "elseif", "end", "false", "for",
				"function", "goto", "if", "in", "local", "nil", "not", "or",
				"repeat", "return", "then", "true", "until", "while",
			),
			builtins: setOf(
				"print", "pairs", "ipairs", "next", "type", "tostring", "tonumber",
				"pcall", "xpcall", "error", "assert", "require", "select",
				"setmetatable", "getmetatable", "rawget", "rawset", "table",
				"string", "math", "io", "os",
			),
		}

	case "shell", "sh", "bash":
		return langSpec{
			lineComment:    "#",
			backtickString: true,
			shellVars:      true,
			keywords: setOf(
				"if", "then", "else", "elif", "fi", "case", "esac", "for", "select",
				"while", "until", "do", "done", "in", "function", "time", "local",
				"return", "exit", "break", "continue", "true", "false",
			),
			builtins: setOf(
				"echo", "printf", "set", "unset", "export", "read", "shift",
				"source", "eval", "exec", "test", "cd", "pwd", "mkdir", "rm",
				"cp", "mv", "cat", "grep", "awk", "sed", "find", "sort", "uniq",
				"head", "tail", "wc", "cut", "tr", "xargs", "curl", "date", "trap",
			),
		}

	default:
		return langSpec{
			lineComment:       "//",
			blockCommentStart: "/*",
			blockCommentEnd:   "*/",
			backtickString:    true,
		}
	}
}
