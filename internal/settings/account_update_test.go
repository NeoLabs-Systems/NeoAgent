package settings_test

import (
	"context"
	"encoding/json"
	"errors"
	"strings"
	"testing"

	"github.com/NeoLabs-Systems/neoagent/internal/settings"
)

func TestAccountOnlyUpdateWithoutAgent(t *testing.T) {
	ctx := context.Background()
	s := newStack(t, nil)
	store := s.api.Store

	t.Run("timezone persists without agent defaults", func(t *testing.T) {
		err := store.Update(ctx, 1, "", settings.Patch{"timezone": json.RawMessage(`"europe/berlin"`)}, "fixture")
		if err != nil {
			t.Fatal(err)
		}
		raw, err := store.ReadValue(ctx, 1, "", "timezone")
		if err != nil || string(raw) != `"Europe/Berlin"` {
			t.Fatalf("stored timezone = %s, error = %v", raw, err)
		}
		var n int
		if err := s.db.R.QueryRowContext(ctx, `SELECT COUNT(*) FROM agent_settings`).Scan(&n); err != nil || n != 0 {
			t.Fatalf("agent settings rows = %d, error = %v", n, err)
		}
	})

	t.Run("mixed patch needs an agent and does not persist", func(t *testing.T) {
		agentID, err := store.Agents.Resolve(ctx, 2, "")
		if err != nil {
			t.Fatal(err)
		}
		if err := store.Update(ctx, 2, agentID, settings.Patch{"default_chat_model": json.RawMessage(`"existing::model"`)}, "fixture"); err != nil {
			t.Fatal(err)
		}

		err = store.Update(ctx, 2, "", settings.Patch{
			"timezone":           json.RawMessage(`"Europe/Berlin"`),
			"default_chat_model": json.RawMessage(`"fixture::model"`),
		}, "fixture")
		var refusal *settings.ValidationError
		if !errors.As(err, &refusal) || !strings.Contains(refusal.Message, "An agent is required") {
			t.Fatalf("expected agent-required validation error, got %v", err)
		}
		raw, err := store.ReadValue(ctx, 2, "", "timezone")
		if err != nil || string(raw) != "null" {
			t.Fatalf("stored timezone = %s, error = %v", raw, err)
		}
		raw, err = store.ReadValue(ctx, 2, agentID, "default_chat_model")
		if err != nil || string(raw) != `"existing::model"` {
			t.Fatalf("stored agent model = %s, error = %v", raw, err)
		}
	})
}
