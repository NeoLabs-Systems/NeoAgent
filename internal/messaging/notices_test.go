package messaging

import (
	"testing"
	"time"
)

func TestUsageLimitNoticeMatchesNode(t *testing.T) {
	for _, c := range loadVectors(t).Usage {
		lang := ""
		if c.Lang != nil {
			lang = *c.Lang
		}
		recoversAt := ""
		if c.RateLimit != nil {
			recoversAt = c.RateLimit.RecoversAt[c.RateLimit.Window]
		}
		got := UsageLimitNotice(lang, recoversAt, time.UnixMilli(c.Now))
		if got != c.Result {
			t.Errorf("%q %+v:\n got  %q\n want %q", lang, c.RateLimit, got, c.Result)
		}
	}
}

func TestFixedMessagesMatchNode(t *testing.T) {
	if got := FixedMessage("de", "unknownCommand", map[string]string{"command": "foo"}); got != "Unbekannter Befehl: /foo. Mit /help siehst du, was verfügbar ist." {
		t.Errorf("got %q", got)
	}
	if got := FixedMessage("xx", "commandFailed", nil); got != "That command didn’t work: {error}" {
		t.Errorf("unknown language and missing value: got %q", got)
	}
	if got := FixedMessage("en", "stopped", nil); got != "Stopped." {
		t.Errorf("got %q", got)
	}
}
