package email

import (
	"regexp"
	"strings"
)

// quoteStarts are the lines mail clients put above the message a reply
// quotes: "On Mon, … wrote:" (and its translations), Outlook's header block,
// and forwarded-message markers.
var quoteStarts = []*regexp.Regexp{
	regexp.MustCompile(`(?i)^(on|am|le|el|il|op|em|den|dne|w dniu)\b.{0,200}(wrote|schrieb|a écrit|escribió|ha scritto|schreef|escreveu|skrev|napisał|napísal|kirjoitti).{0,100}:\s*$`),
	regexp.MustCompile(`(?i)^-{2,}\s*(original message|ursprüngliche nachricht|message d'origine|mensaje original|forwarded message|weitergeleitete nachricht)\s*-{2,}`),
	regexp.MustCompile(`(?i)^_{10,}\s*$`),
	regexp.MustCompile(`(?i)^(from|von|de|da|van|od):\s.+`),
}

// signatureStart is the standard signature separator.
const signatureStart = "-- "

// withoutQuote is a reply's own text: the quoted thread and the signature
// under it are cut. A message that is only a quote keeps everything.
func withoutQuote(body string) string {
	body = strings.ReplaceAll(body, "\r\n", "\n")
	lines := strings.Split(body, "\n")
	cut := len(lines)
	// A reply written between quoted lines keeps them: they are its context.
	interleaved := false
	for i, line := range lines {
		trimmed := strings.TrimSpace(line)
		if strings.HasPrefix(trimmed, ">") && !quotedToEnd(lines[i:]) {
			interleaved = true
		}
		if line == signatureStart || !interleaved && strings.HasPrefix(trimmed, ">") && quotedToEnd(lines[i:]) {
			cut = i
			break
		}
		if matchesAny(trimmed) {
			cut = i
			break
		}
	}
	own := strings.TrimSpace(strings.Join(lines[:cut], "\n"))
	if own == "" {
		return strings.TrimSpace(body)
	}
	return own
}

func matchesAny(line string) bool {
	for _, re := range quoteStarts {
		if re.MatchString(line) {
			return true
		}
	}
	return false
}

// quotedToEnd reports whether every line left is quoted or blank, so a
// quote in the middle of a message (an inline reply) stays.
func quotedToEnd(lines []string) bool {
	for _, line := range lines {
		if t := strings.TrimSpace(line); t != "" && !strings.HasPrefix(t, ">") {
			return false
		}
	}
	return true
}
