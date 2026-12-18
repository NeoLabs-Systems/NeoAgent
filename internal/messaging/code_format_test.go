package messaging

import (
	"strings"
	"testing"
)

func TestChatFormattingDoesNotEditCode(t *testing.T) {
	const tick = "`"
	inline := tick + "[]Box<T>" + tick
	block := tick + tick + tick + "sh\nprintf 'one' | wc -c\n# embedded comment\nif test 1 -lt 2; then echo '<ok>'; fi\n" + tick + tick + tick
	input := "# Example\n\nUse " + inline + " with <b>plain prose</b>.\n\n" + block
	for _, platform := range []string{"discord", "telegram", "slack"} {
		t.Run(platform, func(t *testing.T) {
			normalized := NormalizeOutgoingMessage(platform, input, false)
			got, _ := FormatForChannel(platform, normalized, nil)
			if !strings.Contains(got, inline) || !strings.Contains(got, block) {
				t.Errorf("the code changed in transit: %q", got)
			}
			if strings.Contains(got, "<b>") || strings.HasPrefix(got, "#") || !strings.Contains(got, "plain prose") {
				t.Errorf("ordinary prose wasn't adapted: %q", got)
			}
		})
	}
}
