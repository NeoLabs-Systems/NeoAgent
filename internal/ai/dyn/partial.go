package dyn

// Partial reads the beginning of a JSON object that is still being written. An
// unfinished text counts as far as it goes. What is unfinished in a list is left out,
// since half an entry can mean something else than a whole one, and so are names and
// numbers that may go on.
func Partial(text string) (Map, bool) {
	var open []container // what has not ended yet, from the outside in
	in := func() *container { return &open[len(open)-1] }
	for i := 0; i < len(text); i++ {
		if len(open) == 0 {
			if text[i] == '{' {
				open = append(open, container{end: '}', whole: i + 1})
			}
			continue
		}
		switch c := text[i]; c {
		case '"':
			from := i
			solid := i + 1 // up to where the text can be cut
			for i++; i < len(text) && text[i] != '"'; i++ {
				if text[i] == '\\' {
					if i++; i < len(text) && text[i] == 'u' {
						i += 4
					}
				}
				if i < len(text) {
					solid = i + 1
				}
			}
			if i >= len(text) {
				return closed(text, open, from, solid)
			}
			if in().value || in().end == ']' {
				in().whole = i + 1
			}
		case '{', '[':
			end := byte('}')
			if c == '[' {
				end = ']'
			}
			open = append(open, container{end: end, whole: i + 1})
		case ':':
			in().value = true
		case ',':
			in().value, in().whole = false, i
		case '}', ']':
			if open = open[:len(open)-1]; len(open) == 0 {
				return object(text[:i+1])
			}
			in().whole = i + 1
		}
	}
	return closed(text, open, len(text), len(text))
}

// container is an object or a list. whole is where what is complete in it ends, value
// says that a name in it has been read and its value follows.
type container struct {
	end   byte
	whole int
	value bool
}

// closed ends everything that is open. A text that starts at from and has not ended is
// kept up to solid if it is the value of a name.
func closed(text string, open []container, from, solid int) (Map, bool) {
	if len(open) == 0 {
		return nil, false
	}
	depth := len(open) - 1
	for i, c := range open {
		if c.end == ']' { // the entry being written goes, with all in it
			depth = i
			break
		}
	}
	last := open[depth]
	out := text[:last.whole]
	if from < len(text) && last.value && last.end == '}' {
		out = text[:solid] + `"`
	}
	for i := depth; i >= 0; i-- {
		out += string(open[i].end)
	}
	return object(out)
}

func object(text string) (Map, bool) {
	value, ok := Parse(text)
	m, isMap := value.(Map)
	return m, ok && isMap
}
