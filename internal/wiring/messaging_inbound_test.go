package wiring

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/NeoLabs-Systems/neoagent/internal/agentscope"
	aimodels "github.com/NeoLabs-Systems/neoagent/internal/ai/models"
	"github.com/NeoLabs-Systems/neoagent/internal/messaging"
	"github.com/NeoLabs-Systems/neoagent/internal/schema/schematest"
	"github.com/NeoLabs-Systems/neoagent/internal/settings"
	"github.com/NeoLabs-Systems/neolabs-go/secretbox"
)

// TestIncomingPromptMatchesNode compares the prompt of a direct message with
// buildIncomingPrompt of the Node server.
func TestIncomingPromptMatchesNode(t *testing.T) {
	raw, err := os.ReadFile("testdata/incoming_prompt.json")
	if err != nil {
		t.Fatal(err)
	}
	var vector struct {
		Msg    messaging.Message `json:"msg"`
		Prompt string            `json:"prompt"`
	}
	if err := json.Unmarshal(raw, &vector); err != nil {
		t.Fatal(err)
	}
	if got := incomingPrompt(vector.Msg); got != vector.Prompt {
		t.Fatalf("prompt differs:\n got: %q\nwant: %q", got, vector.Prompt)
	}
}

// Someone who writes after the usage limit is used up is told so, in the
// owner's language and with the time to try again. Other failures stay out of
// the chat.
func TestUsedUpLimitIsAnsweredInTheChat(t *testing.T) {
	ctx := context.Background()
	db := schematest.Open(t, filepath.Join(t.TempDir(), "limit.db"))
	if _, err := db.W.Exec(`INSERT INTO users (id,username,password) VALUES (1,'user','x');
		INSERT INTO agents (id,user_id,slug,display_name,is_default) VALUES ('main',1,'main','Main',1);
		INSERT INTO user_settings (user_id,key,value) VALUES (1,'ui_language','"de"')`); err != nil {
		t.Fatal(err)
	}
	box, err := secretbox.New("enc:v1:", "0123456789012345678901234567890123456789")
	if err != nil {
		t.Fatal(err)
	}
	chat := &chatStub{}
	manager := messaging.NewManager(messaging.ManagerConfig{DB: db, Box: box, Agents: agentScopeAdapter{r: agentscope.Resolver{DB: db}}, DataDir: t.TempDir(),
		Factories: map[string]messaging.Factory{"discord": func(messaging.Config, messaging.Events) (messaging.Platform, error) { return chat, nil }}})
	defer manager.Stop()
	if _, err := manager.ConnectPlatform(ctx, 1, "main", "discord", map[string]any{}, true); err != nil {
		t.Fatal(err)
	}
	h := &inboundHandler{db: db, manager: func() *messaging.Manager { return manager }, messages: fixedMessages{&settings.Store{DB: db}}}
	message := &messaging.Message{Platform: "discord", ChatID: "42"}

	h.replyToUsageLimit(ctx, 1, "main", message, errors.New("provider down"))
	if len(chat.sent) != 0 {
		t.Fatalf("another failure was sent: %q", chat.sent)
	}
	soon := time.Now().Add(110 * time.Minute).UTC().Format(time.RFC3339)
	limit := &aimodels.RateLimitExceeded{Window: "fourHour"}
	limit.Snapshot.RecoversAt.FourHour = &soon
	h.replyToUsageLimit(ctx, 1, "main", message, fmt.Errorf("run: %w", limit))
	if len(chat.sent) != 1 || !strings.HasPrefix(chat.sent[0], "Ich habe mein Nutzungslimit erreicht") || !strings.Contains(chat.sent[0], "in 2 Stunden") {
		t.Fatalf("sent %q", chat.sent)
	}
}
