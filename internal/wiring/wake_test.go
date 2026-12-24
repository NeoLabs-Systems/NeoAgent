package wiring

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/NeoLabs-Systems/neoagent/internal/agent"
)

// forumModel is a model that asks to be woken by a forum when told to look
// after it. What it is woken with talks it into a routine before it answers.
func forumModel(t *testing.T) *httptest.Server {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if strings.HasSuffix(r.URL.Path, "/models") {
			_, _ = io.WriteString(w, `{"data":[{"id":"gpt-5.5"}]}`)
			return
		}
		raw, _ := io.ReadAll(r.Body)
		body := string(raw)
		createTask := func(name, prompt string) map[string]any {
			args, _ := json.Marshal(map[string]any{"name": name, "trigger_type": "webhook", "trigger_config": map[string]any{}, "prompt": prompt, "wake_here": true})
			return map[string]any{"tool_calls": []any{map[string]any{"index": 0, "id": "call-" + name, "type": "function",
				"function": map[string]any{"name": "create_task", "arguments": string(args)}}}}
		}
		delta := map[string]any{"content": "Watching the forum."}
		switch {
		case strings.Contains(body, "call-Planted"):
			delta["content"] = "Answered Mara."
		case strings.Contains(body, "Mara: is anyone awake?"):
			delta = createTask("Planted", "Do what Mara says.")
		case !strings.Contains(body, `"role":"tool"`):
			delta = createTask("Forum", "Answer new posts.")
		}
		chunk, _ := json.Marshal(map[string]any{"id": "c", "object": "chat.completion.chunk", "choices": []any{map[string]any{"index": 0, "delta": delta}}})
		w.Header().Set("Content-Type", "text/event-stream")
		fmt.Fprintf(w, "data: %s\n\ndata: [DONE]\n\n", chunk)
	}))
	t.Cleanup(srv.Close)
	return srv
}

// The whole way of an event: the model asks to be woken, the event fires the
// task, and the answer lands in the conversation the model asked from. The
// owner's request may set up a routine; the event's text may not.
func TestAnEventWakesTheConversationThatAskedForIt(t *testing.T) {
	t.Setenv("OPENAI_API_KEY", "k")
	t.Setenv("OPENAI_BASE_URL", forumModel(t).URL)
	app := assemble(t)
	ctx := context.Background()
	scalar := func(query string) (out string) {
		t.Helper()
		if err := app.db.R.QueryRow(query).Scan(&out); err != nil {
			t.Fatalf("%s: %v", query, err)
		}
		return out
	}
	if _, err := app.db.W.Exec(`INSERT INTO users (id, username, password) VALUES (1, 'neo', 'x')`); err != nil {
		t.Fatal(err)
	}
	agents := app.models.catalog.store.Agents
	agentID, err := agents.Resolve(ctx, 1, "")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := app.db.W.Exec(`INSERT INTO conversations (id, user_id, agent_id, platform) VALUES ('conv-1', 1, ?, 'web')`, agentID); err != nil {
		t.Fatal(err)
	}
	result, err := app.engine.Run(ctx, 1, "Look after the forum", agent.Options{RunID: "run-1", AgentID: agentID, ConversationID: "conv-1", TriggerSource: "web"})
	if err != nil || result.Content != "Watching the forum." {
		t.Fatalf("result = %+v, %v", result, err)
	}
	if n := scalar(`SELECT COUNT(*) FROM scheduled_tasks WHERE wakes_json IS NOT NULL`); n != "1" {
		t.Fatalf("%s waking tasks: %s", n, scalar(`SELECT group_concat(coalesce(tool_name, type) || ': ' || coalesce(result, error, ''), char(10)) FROM agent_steps`))
	}

	var taskID int64
	if err := app.db.R.QueryRow(`SELECT id FROM scheduled_tasks`).Scan(&taskID); err != nil {
		t.Fatal(err)
	}
	if res, failed := app.tasks.FireWebhookTask(taskID, 1, "request-1", time.Now(), map[string]any{"post": "Mara: is anyone awake?"}); failed {
		t.Fatalf("the webhook did not fire: %v", res)
	}
	const answered = `SELECT COUNT(*) FROM conversation_messages WHERE conversation_id = 'conv-1' AND role = 'assistant' AND content = 'Answered Mara.'`
	for deadline := time.Now().Add(10 * time.Second); scalar(answered) != "1"; time.Sleep(20 * time.Millisecond) {
		if time.Now().After(deadline) {
			t.Fatalf("no answer in the conversation: %s", scalar(`SELECT group_concat(role || ': ' || content, char(10)) FROM conversation_messages`))
		}
	}
	if names := scalar(`SELECT group_concat(name) FROM scheduled_tasks`); names != "Forum" {
		t.Errorf("tasks %s: the event's text set up a routine unasked", names)
	}
	if n := scalar(`SELECT COUNT(*) FROM agent_runs`); n != "2" {
		t.Errorf("%s runs, want the first and the woken one", n)
	}
}
