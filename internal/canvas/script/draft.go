package script

import (
	"encoding/json"
	"strings"
)

// sketched is the code that runs a script which is still being written: the statements
// that are whole, up to the first that fails.
func sketched(code string) string {
	quoted, _ := json.Marshal(whole(code)) // a string always goes
	return "try { (0, eval)(" + string(quoted) + ") } catch { /* what was made before stays */ }"
}

// whole is a script up to its last statement, which may still go on. Statements start at
// the beginning of a line; those of a file in which they do not are never whole.
func whole(code string) string {
	depth, last := 0, 0
	var templates []int       // the depths at which the ${} that are open began
	text := func(i int) int { // a template from i on, up to its end or next ${
		for ; i < len(code); i++ {
			switch {
			case code[i] == '\\':
				i++
			case code[i] == '`':
				return i
			case strings.HasPrefix(code[i:], "${"):
				templates = append(templates, depth)
				depth++
				return i + 1
			}
		}
		return i
	}
	for i := 0; i < len(code); i++ {
		if depth == 0 && (i == 0 || code[i-1] == '\n') && !strings.ContainsRune(" \t\r\n)]}.,;:?&|+-*=<>%^", rune(code[i])) {
			last = i
		}
		switch c := code[i]; {
		case c == '"' || c == '\'':
			for i++; i < len(code) && code[i] != c && code[i] != '\n'; i++ {
				if code[i] == '\\' {
					i++
				}
			}
		case c == '`':
			i = text(i + 1)
		case strings.HasPrefix(code[i:], "//"):
			i = until(code, i, "\n") - 1
		case strings.HasPrefix(code[i:], "/*"):
			i = until(code, i+2, "*/") + 1
		case strings.IndexByte("([{", c) >= 0:
			depth++
		case strings.IndexByte(")]}", c) >= 0:
			depth--
			if n := len(templates); c == '}' && n > 0 && templates[n-1] == depth {
				templates = templates[:n-1]
				i = text(i + 1)
			}
		}
	}
	return code[:last]
}

// until is where what comes next begins, or the end.
func until(code string, from int, next string) int {
	if at := strings.Index(code[min(from, len(code)):], next); at >= 0 {
		return from + at
	}
	return len(code)
}
