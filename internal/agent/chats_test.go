package agent

import (
	"context"
	"encoding/json"
	"testing"
	"time"

	"github.com/NeoLabs-Systems/neolabs-go/llm"

	"github.com/NeoLabs-Systems/neoagent/internal/chats"
)

// appChats are the user's chats as the app lists them, by id.
func (s *stack) appChats(t *testing.T) map[string]chats.Chat {
	t.Helper()
	list, err := (&chats.Service{DB: s.db}).List(context.Background(), 1)
	if err != nil {
		t.Fatal(err)
	}
	byID := map[string]chats.Chat{}
	for _, c := range list {
		byID[c.ID] = c
	}
	return byID
}

func (s *stack) transcript(t *testing.T, chatID string) string {
	t.Helper()
	return s.scalar(t, `SELECT group_concat(content, '|') FROM (SELECT content FROM conversation_history WHERE conversation_id = ? ORDER BY id)`, chatID)
}

// All runs of a task from another agent work in one chat of the agent that
// does it, which ends with the result.
func TestATaskKeepsToOneChat(t *testing.T) {
	st := newStack(t, llm.Event{Content: "Read half of it."}, llm.Event{Content: "The page lists three prices."})
	if _, err := st.db.W.Exec(`INSERT INTO agents (id, user_id, slug, display_name) VALUES ('helper', 1, 'helper', 'Helper')`); err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()
	st.provider.block = make(chan struct{})
	task := st.engine.tasks().insert(ctx, newTask{userID: 1, requester: "main-agent", owner: "helper", goal: "Read the price page", mode: "delegate"})
	st.engine.dispatchTasks()
	waitFor(t, "the task never started", func() bool { return len(st.engine.activeRuns()) == 1 })
	chatID := task.ID + ":helper"
	if waited, works := st.engine.Working(1)[chatID]; !works || !waited {
		t.Error("the chat does not show that the task is being worked on")
	}
	if chat := st.appChats(t)[chatID]; chat.AgentID != "helper" || chat.Title != "Read the price page" {
		t.Errorf("the task's chat: %+v", chat)
	}
	// A message it has not read yet makes it go on in a second run.
	st.engine.tasks().addMessage(ctx, task.ID, "main-agent", "Prices only.")
	close(st.provider.block)
	waitFor(t, "the task's chat never got an answer", func() bool { return st.transcript(t, chatID) != "" })
	if n := st.scalar(t, `SELECT COUNT(*) FROM agent_runs WHERE agent_id = 'helper' AND conversation_id = ?`, chatID); n != "2" {
		t.Errorf("%s runs in the task's chat, want 2", n)
	}
	if got := st.transcript(t, chatID); got != "The page lists three prices." {
		t.Errorf("the task's chat shows %q", got)
	}
}

// An agent that takes a task over works on it in a chat of its own.
func TestATaskHandedOnGetsAChatWithItsNewAgent(t *testing.T) {
	st := newStack(t, llm.Event{Content: "Done by the other."})
	if _, err := st.db.W.Exec(`INSERT INTO agents (id, user_id, slug, display_name, can_delegate) VALUES ('helper', 1, 'helper', 'Helper', 1), ('other', 1, 'other', 'Other', 0)`); err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()
	task := st.engine.tasks().insert(ctx, newTask{userID: 1, requester: "main-agent", owner: "helper", goal: "Read the price page", mode: "delegate"})
	st.engine.openChat(ctx, 1, "helper", taskChat(task), task.Task)
	if result := st.engine.AgentTaskAction(ctx, 1, "helper", "", map[string]any{"action": "handoff", "task_id": task.ID, "agent": "other"}); result["error"] != nil {
		t.Fatal(result)
	}
	waitFor(t, "the new agent's chat never got an answer", func() bool { return st.transcript(t, task.ID+":other") != "" })
	if chat := st.appChats(t)[task.ID+":other"]; chat.AgentID != "other" || st.transcript(t, chat.ID) != "Done by the other." {
		t.Errorf("the new agent's chat: %+v", chat)
	}
	if got := st.transcript(t, task.ID+":helper"); got != "" {
		t.Errorf("the first agent's chat shows %q", got)
	}
}

// A task that comes to nothing says so in its chat; one that never started has
// none.
func TestATaskThatEndsWithoutAResultSaysWhy(t *testing.T) {
	st := newStack(t)
	ctx := context.Background()
	insert := func() *AgentTask {
		return st.engine.tasks().insert(ctx, newTask{userID: 1, requester: "main-agent", owner: "main-agent", goal: "Read the price page", mode: "handoff"})
	}
	started, queued := insert(), insert()
	st.engine.openChat(ctx, 1, "main-agent", taskChat(started), started.Task)
	st.engine.cancelTask(ctx, started, "Not needed any more.")
	st.engine.cancelTask(ctx, queued, "Not needed any more.")
	if got := st.transcript(t, taskChat(started)); got != "Not needed any more." {
		t.Errorf("the task's chat shows %q", got)
	}
	if list := st.appChats(t); len(list) != 1 {
		t.Errorf("chats %+v", list)
	}
}

// News of work goes to the chat the work belongs to. Work that belongs to none
// gets one of its own, and so does work whose chat was deleted.
func TestReportsFindTheirChat(t *testing.T) {
	route := func(conversationID string) string {
		raw, err := json.Marshal(routeOf(Options{TriggerType: "user", TriggerSource: "web", AgentID: "main-agent", ConversationID: conversationID}))
		if err != nil {
			t.Fatal(err)
		}
		return string(raw)
	}
	for name, c := range map[string]struct{ route, chat, title string }{
		"its chat":       {route("open"), "open", "Trip"},
		"a deleted chat": {route("deleted"), "deleted", "Update: make site"},
		"no chat":        {route(""), "run-1", "Update: make site"},
		"no route":       {"", "run-1", "Update: make site"},
	} {
		t.Run(name, func(t *testing.T) {
			st := newStack(t, llm.Event{Content: "Built."}, llm.Event{Content: "Built again."})
			replies := make(chan string, 1)
			st.engine.StoreWebReply = func(_ int64, agentID, conversationID string, _ Result) { replies <- agentID + "/" + conversationID }
			ctx := context.Background()
			if err := st.engine.deps.OpenChat(ctx, 1, "main-agent", "open", "Trip"); err != nil {
				t.Fatal(err)
			}
			// Later news of the same work lands in the same chat.
			for range 2 {
				st.engine.startRunOnRoute(ctx, reportRun{userID: 1, route: c.route, agentID: "main-agent", runID: "run-1", triggerType: "background_job",
					title: "Update: make site", message: "The command ended."}, func(err error) { t.Error(err) })
				if got := <-replies; got != "main-agent/"+c.chat {
					t.Fatalf("reported to %s, want %s", got, c.chat)
				}
			}
			if chat := st.appChats(t)[c.chat]; chat.Title != c.title {
				t.Errorf("chat %+v, want it named %q", chat, c.title)
			}
		})
	}
}

// Going back in a chat stops what was started since, and has it over with
// before the messages go. Background work from before goes on.
func TestStopSince(t *testing.T) {
	st := newStack(t, llm.Event{Content: "one"}, llm.Event{Content: "two"})
	if _, err := st.db.W.Exec(`INSERT INTO conversations (id, user_id, platform) VALUES ('chat', 1, 'web'), ('other', 1, 'web')`); err != nil {
		t.Fatal(err)
	}
	earlier := st.startBlocked(t, Options{RunID: "earlier", TriggerSource: "web", ConversationID: "chat"})
	r, _ := st.engine.RunInfo("earlier")
	if !st.engine.moveToBackground(r) {
		t.Fatal("not moved")
	}
	going := func() (ids []string) {
		for _, r := range st.engine.activeRuns() {
			ids = append(ids, r.ID)
		}
		return ids
	}
	st.engine.StopSince(t.Context(), 1, "chat", time.Now())
	st.engine.StopSince(t.Context(), 1, "other", time.Time{})
	st.engine.StopSince(t.Context(), 2, "chat", time.Time{})
	if got := going(); len(got) != 1 {
		t.Fatalf("earlier background work was stopped: %v", got)
	}
	st.engine.StopSince(t.Context(), 1, "chat", r.StartedAt)
	if got := going(); len(got) != 0 {
		t.Errorf("still going: %v", got)
	}
	if got := earlier(); got.Status != "stopped" {
		t.Errorf("ended %q", got.Status)
	}

	// The run the user waits for goes whenever it started: what is taken back
	// may be a follow-up it has read.
	waited := st.startBlocked(t, Options{RunID: "waited", TriggerSource: "web", ConversationID: "chat"})
	waitFor(t, "the run never started", func() bool { return len(going()) == 1 })
	st.engine.StopSince(t.Context(), 1, "chat", time.Now().Add(time.Hour))
	if got := going(); len(got) != 0 {
		t.Errorf("still going: %v", got)
	}
	if got := waited(); got.Status != "stopped" {
		t.Errorf("ended %q", got.Status)
	}
}
