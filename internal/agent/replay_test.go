package agent

import (
	"context"
	"fmt"
	"strings"
	"testing"
)

// A later run sees an earlier run's writes but not its reads, and is told so.
func TestReplayedActionsSayThatReadsAreLeftOut(t *testing.T) {
	st := newStack(t)
	if _, err := st.db.W.Exec(`INSERT INTO conversations (id, user_id) VALUES ('c', 1);
		INSERT INTO agent_runs (id, user_id, title, status, conversation_id) VALUES ('run-0', 1, 'x', 'completed', 'c');
		INSERT INTO conversation_messages (conversation_id, role, content, run_id) VALUES ('c', 'user', 'Watch the board.', 'run-0');
		INSERT INTO agent_steps (id, run_id, step_index, type, status, tool_name, tool_input, result) VALUES
		('s1', 'run-0', 1, 'tool', 'completed', 'http_request', '{"method":"GET","url":"https://board.example"}', '{}'),
		('s2', 'run-0', 2, 'tool', 'completed', 'http_request', '{"method":"POST","url":"https://board.example/post"}', '{}'),
		('s3', 'run-0', 3, 'tool', 'completed', 'http_request', '{"method":"POST","url":"https://board.example/post"}', '{}')`); err != nil {
		t.Fatal(err)
	}
	_, messages := st.engine.ConversationContext(context.Background(), "c", 20)
	var receipts []string
	for _, m := range messages {
		if m.Role == "tool" {
			receipts = append(receipts, fmt.Sprint(m.Content))
		}
	}
	if len(receipts) != 2 || !strings.Contains(receipts[0], "also made read calls (1)") || strings.Contains(receipts[1], "note") {
		t.Errorf("receipts: %q", receipts)
	}
}
