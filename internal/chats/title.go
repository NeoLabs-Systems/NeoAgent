package chats

import (
	"strings"
	"unicode"
)

// titleLength is where a title taken from a message is cut.
const titleLength = 48

// titleFrom names a chat after its first message: the first line with words in
// it, without Markdown marks, cut between words.
func titleFrom(message string) string {
	for _, line := range strings.Split(message, "\n") {
		line = strings.Join(strings.Fields(strings.TrimLeft(line, "#>*-+` \t")), " ")
		line = strings.NewReplacer("**", "", "`", "").Replace(line)
		if strings.IndexFunc(line, func(r rune) bool { return unicode.IsLetter(r) || unicode.IsNumber(r) }) < 0 {
			continue
		}
		return cut(line, titleLength)
	}
	return ""
}

// cut shortens text to limit characters, between words when a word ends in its
// second half, and marks that it did.
func cut(text string, limit int) string {
	runes := []rune(text)
	if len(runes) <= limit {
		return text
	}
	head := string(runes[:limit-1])
	if i := strings.LastIndex(head, " "); i > len(head)/2 {
		head = head[:i]
	}
	return strings.TrimRight(head, " ,;:.-") + "…"
}
