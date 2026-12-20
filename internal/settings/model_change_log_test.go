package settings_test

import (
	"bytes"
	"log/slog"
	"net/http"
	"strings"
	"testing"

	"github.com/NeoLabs-Systems/neoagent/internal/settings"
)

func TestModelChangeLogOnlyDescribesCommittedUpdates(t *testing.T) {
	var log bytes.Buffer
	s := newStack(t, func(cfg *settings.Config) { cfg.Log = slog.New(slog.NewTextHandler(&log, nil)) })
	set := func(label string) int {
		return s.call(t, http.MethodPut, "/api/settings/default_chat_model", 1,
			`{"value":"`+label+`"}`, nil).status
	}
	if got := set("first"); got != http.StatusOK {
		t.Fatalf("initial setup returned %d", got)
	}
	log.Reset()
	s.exec(t, `CREATE TRIGGER reject_model_change BEFORE UPDATE OF value ON agent_settings
		WHEN NEW.key = 'default_chat_model' AND NEW.value = 'blocked' BEGIN SELECT RAISE(ABORT, 'simulated write failure'); END`)
	if got := set("blocked"); got != http.StatusInternalServerError {
		t.Fatalf("expected rollback, got %d", got)
	}
	if strings.Contains(log.String(), "default model changed") {
		t.Fatal("reported model change despite rollback")
	}
	log.Reset()
	for _, name := range []string{"second", "second"} {
		if got := set(name); got != http.StatusOK {
			t.Fatalf("save returned %d", got)
		}
	}
	text := log.String()
	if strings.Count(text, "default model changed") != 1 || !strings.Contains(text, "from=first") || !strings.Contains(text, "to=second") {
		t.Errorf("expected only the committed first→second change, got %s", text)
	}
}
