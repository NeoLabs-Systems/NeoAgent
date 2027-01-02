package ai

import (
	"regexp"
	"strings"

	"github.com/NeoLabs-Systems/neoagent/internal/ai/textx"
)

// Some models write a tool call out as text (<invoke name="...">) instead of
// making it. These helpers recover the call, or hide the markup from the reply.

var (
	toolWrapper        = regexp.MustCompile(`</?[A-Za-z0-9_.-]+:tool_call>`)
	completeInlineCall = regexp.MustCompile(`(?s)(?:[A-Za-z0-9_.-]+:tool_call\s*)?<invoke\s+name="[^"]+">.*?</invoke>`)
	trailingToolCall   = regexp.MustCompile(`(?:^|\s)[A-Za-z0-9_.-]+:tool_call\s*$`)
	blankRuns          = regexp.MustCompile(`\n{3,}`)
)

const invokeClose = "</invoke>"

func trimLooseControlText(text string) string {
	text = toolWrapper.ReplaceAllString(text, "")
	text = trailingToolCall.ReplaceAllString(text, "")
	return textx.Trim(text)
}

// SanitizeStreamingToolCallText hides complete and half-written inline tool
// calls from text that is being streamed to a person.
func SanitizeStreamingToolCallText(text string) string {
	visible := completeInlineCall.ReplaceAllString(text, "")
	visible = toolWrapper.ReplaceAllString(visible, "")
	partialStart := max(strings.LastIndex(visible, "<invoke"), strings.LastIndex(visible, ":tool_call"))
	if partialStart >= 0 && !strings.Contains(visible[partialStart:], invokeClose) {
		visible = visible[:partialStart]
	}
	return blankRuns.ReplaceAllString(trimLooseControlText(visible), "\n\n")
}
