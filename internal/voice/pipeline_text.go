package voice

import (
	"regexp"
	"strings"
	"unicode"
)

// Lengths that decide when a streamed answer is handed to text-to-speech. The
// first piece goes out at the first clause that is long enough, so the owner
// hears something soon; later pieces wait for whole sentences, which sound
// more natural.
const (
	firstPieceMinChars    = 24
	sentenceMinChars      = 12
	clauseFallbackAtChars = 160
)

// sentenceSplitter cuts a streamed answer into pieces worth speaking.
type sentenceSplitter struct {
	buf    strings.Builder
	spoken bool
}

// Push adds streamed text and returns the pieces that are complete.
func (s *sentenceSplitter) Push(delta string) []string {
	s.buf.WriteString(delta)
	var out []string
	for {
		text := s.buf.String()
		cut := s.cutAt(text)
		if cut <= 0 {
			return out
		}
		if piece := strings.TrimSpace(text[:cut]); piece != "" {
			out = append(out, piece)
			s.spoken = true
		}
		rest := text[cut:]
		s.buf.Reset()
		s.buf.WriteString(rest)
	}
}

// Flush returns whatever is left once the answer is complete.
func (s *sentenceSplitter) Flush() string {
	rest := strings.TrimSpace(s.buf.String())
	s.buf.Reset()
	return rest
}

// Reset drops what was streamed so far (the model's reasoning, it turned out).
func (s *sentenceSplitter) Reset() { s.buf.Reset() }

// cutAt is where the first speakable piece of text ends, or 0 for none yet.
func (s *sentenceSplitter) cutAt(text string) int {
	runes := []rune(text)
	clause := 0
	for i := 0; i+1 < len(runes); i++ {
		if !unicode.IsSpace(runes[i+1]) {
			continue
		}
		end := len(string(runes[:i+1]))
		switch runes[i] {
		case '.':
			// "3.5" or "z.B." are no sentence ends.
			if i > 0 && (unicode.IsDigit(runes[i-1]) || runes[i-1] == '.') {
				continue
			}
			fallthrough
		case '!', '?', '…', '\n':
			if end >= sentenceMinChars || runes[i] == '\n' {
				return end
			}
		case ',', ';', ':', '—':
			// The first words go out at the first clause long enough to
			// sound natural, so the owner hears the answer start soon.
			if !s.spoken && end >= firstPieceMinChars {
				return end
			}
			if clause == 0 {
				clause = end
			}
		}
	}
	// A very long sentence is broken at its first clause.
	if clause > 0 && len(text) >= clauseFallbackAtChars {
		return clause
	}
	return 0
}

var (
	markdownLink   = regexp.MustCompile(`\[([^\]]+)\]\([^)]*\)`)
	markdownMarks  = regexp.MustCompile("[*_`#>|~]+")
	bareURL        = regexp.MustCompile(`https?://\S+`)
	listBullet     = regexp.MustCompile(`(?m)^\s*(?:[-•]|\d+[.)])\s+`)
	repeatedSpaces = regexp.MustCompile(`\s+`)
)

// spokenText is a piece of the answer as text-to-speech should read it: the
// words of links, no markdown marks, no list bullets and no web addresses.
func spokenText(text string) string {
	text = markdownLink.ReplaceAllString(text, "$1")
	text = bareURL.ReplaceAllString(text, "")
	text = listBullet.ReplaceAllString(text, "")
	text = markdownMarks.ReplaceAllString(text, "")
	return strings.TrimSpace(repeatedSpaces.ReplaceAllString(text, " "))
}
