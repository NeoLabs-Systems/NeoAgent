package agent

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/NeoLabs-Systems/neolabs-go/llm"
)

func TestMultiStepRunUsesOnlyOwnedConversations(t *testing.T) {
	st := newStack(t, llm.Event{Content: "Done."})
	for _, q := range []string{
		`INSERT INTO users (id, username, password) VALUES (2, 'other', 'x')`,
		`INSERT INTO conversations (id, user_id, agent_id, platform) VALUES ('mine', 1, 'main-agent', 'web'), ('theirs', 2, NULL, 'web')`,
		`INSERT INTO conversation_messages (conversation_id, role, content) VALUES ('theirs', 'user', 'private words')`,
	} {
		if _, err := st.db.W.Exec(q); err != nil {
			t.Fatal(err)
		}
	}
	api := NewAPI(st.engine, APIDeps{OwnedConversation: func(ctx context.Context, userID int64, id string) (string, error) {
		if userID == 1 && id == "mine" {
			return "main-agent", nil
		}
		return "", errors.New("Conversation not found.")
	}})
	post := func(conversationID string) *httptest.ResponseRecorder {
		w := httptest.NewRecorder()
		r := httptest.NewRequest("POST", "/api/agents/multi-step", strings.NewReader(`{"task":"Go on","options":{"conversationId":"`+conversationID+`"}}`))
		api.handleMultiStep(w, r, 1)
		return w
	}

	if w := post("theirs"); w.Code == http.StatusOK {
		t.Errorf("another account's conversation was accepted: %s", w.Body)
	}
	if len(st.provider.seen) != 0 {
		t.Error("a run started in another account's conversation")
	}
	if got := st.scalar(t, `SELECT COUNT(*) FROM conversation_messages WHERE conversation_id = 'theirs'`); got != "1" {
		t.Errorf("messages in the other account's conversation = %s, want 1", got)
	}
	if t.Failed() {
		return
	}
	if w := post("mine"); w.Code != http.StatusOK {
		t.Fatalf("own conversation: %d %s", w.Code, w.Body)
	}
	if got := st.scalar(t, `SELECT COUNT(*) FROM conversation_messages WHERE conversation_id = 'mine'`); got != "2" {
		t.Fatalf("messages in the own conversation = %s, want 2", got)
	}
}
