package agent

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/NeoLabs-Systems/neolabs-go/llm"

	"github.com/NeoLabs-Systems/neoagent/internal/agentsapi"
)

// The app lists the work between agents by name, goal and result, and stopping
// it there stops the agent at work.
func TestTheAppListsAndStopsAgentTasks(t *testing.T) {
	st := newStack(t, llm.Event{Content: "Never said."})
	if _, err := st.db.W.Exec(`INSERT INTO agents (id, user_id, slug, display_name) VALUES ('helper', 1, 'helper', 'Helper');
		INSERT INTO users (id, username, password) VALUES (2, 'other', 'x')`); err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()
	user := int64(1)
	mux := http.NewServeMux()
	agentsapi.New(agentsapi.Config{DB: st.db, Tasks: st.engine, UserID: func(*http.Request) (int64, bool) { return user, true }}).Routes(mux)
	type agentRef struct{ ID, Name string }
	type task struct {
		ID, Mode, Goal, Status, Result, Error, UpdatedAt string
		Requester, Owner                                 agentRef
	}
	request := func(method, path string, status int, into any) {
		t.Helper()
		rec := httptest.NewRecorder()
		mux.ServeHTTP(rec, httptest.NewRequest(method, "/api/agent-profiles/tasks"+path, nil))
		if rec.Code != status {
			t.Fatalf("%s %s: %d %s", method, path, rec.Code, rec.Body)
		}
		if err := json.Unmarshal(rec.Body.Bytes(), into); err != nil {
			t.Fatal(err)
		}
	}
	list := func() []task {
		t.Helper()
		var out struct{ Tasks []task }
		request(http.MethodGet, "", http.StatusOK, &out)
		if out.Tasks == nil {
			t.Fatal("no list of tasks")
		}
		return out.Tasks
	}
	if got := list(); len(got) != 0 {
		t.Fatalf("tasks before there are any: %+v", got)
	}

	insert := func(goal string) *AgentTask {
		return st.engine.tasks().insert(ctx, newTask{userID: 1, requester: "main-agent", owner: "helper", goal: goal, mode: "delegate"})
	}
	done := insert("Read the price page")
	st.engine.tasks().update(ctx, done.ID, taskUpdate{status: ptr("completed"), result: ptr("Three **prices**.")})
	st.provider.block = make(chan struct{})
	open := insert("Watch the page")
	st.engine.dispatchTasks()
	waitFor(t, "the task never started", func() bool { return len(st.engine.activeRuns()) == 1 })

	got := list()
	if len(got) != 2 || got[0].ID != open.ID || got[1].ID != done.ID {
		t.Fatalf("open work does not come first: %+v", got)
	}
	if w := got[0]; w.Goal != "Watch the page" || w.Status != "working" || w.Mode != "delegate" || w.UpdatedAt == "" ||
		w.Requester.ID != "main-agent" || w.Requester.Name == "" || w.Owner != (agentRef{"helper", "Helper"}) {
		t.Errorf("the open task: %+v", w)
	}
	if got[1].Status != "completed" || got[1].Result != "Three **prices**." {
		t.Errorf("the finished task: %+v", got[1])
	}

	// Another user neither sees nor stops it.
	user = 2
	if got := list(); len(got) != 0 {
		t.Errorf("another user sees %+v", got)
	}
	var answer task
	request(http.MethodPost, "/"+open.ID+"/cancel", http.StatusNotFound, &answer)
	user = 1

	request(http.MethodPost, "/"+open.ID+"/cancel", http.StatusOK, &answer)
	if answer.ID != open.ID || answer.Status != "cancelled" || answer.Error == "" {
		t.Errorf("stopping answers %+v", answer)
	}
	waitFor(t, "the agent works on after its task was stopped", func() bool { return len(st.engine.activeRuns()) == 0 })

	// What is finished stays finished.
	request(http.MethodPost, "/"+done.ID+"/cancel", http.StatusOK, &answer)
	if answer.Status != "completed" || answer.Result != "Three **prices**." {
		t.Errorf("stopping a finished task answers %+v", answer)
	}
}
