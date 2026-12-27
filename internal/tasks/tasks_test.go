package tasks

import (
	"context"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/NeoLabs-Systems/neoagent/internal/schema"
	"github.com/NeoLabs-Systems/neoagent/internal/tasks/jsv"
	"github.com/NeoLabs-Systems/neolabs-go/dbx"
	"github.com/NeoLabs-Systems/neolabs-go/secretbox"
)

type stubAgents struct{}

func (stubAgents) Resolve(_ context.Context, _ int64, candidate string) (string, error) {
	if candidate == "" {
		return "main", nil
	}
	return candidate, nil
}
func (stubAgents) IsMain(_ context.Context, _ int64, agentID string) (bool, error) {
	return agentID == "" || agentID == "main", nil
}

type stubEmitter struct {
	mu     sync.Mutex
	events []string
}

func (e *stubEmitter) EmitToUser(_ int64, event string, _ any) {
	e.mu.Lock()
	defer e.mu.Unlock()
	e.events = append(e.events, event)
}

type stubEngine struct {
	mu   sync.Mutex
	runs []RunRequest
	resp RunResult
	err  error
}

func (e *stubEngine) RunTask(_ context.Context, req RunRequest) (RunResult, error) {
	e.mu.Lock()
	defer e.mu.Unlock()
	e.runs = append(e.runs, req)
	if e.err != nil {
		return RunResult{}, e.err
	}
	return e.resp, nil
}

func newTestRuntime(t *testing.T, eng Engine) (*Runtime, *dbx.DB, *stubEmitter) {
	t.Helper()
	ctx := context.Background()
	db, err := dbx.Open(ctx, t.TempDir()+"/tasks.db", dbx.Options{})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = db.Close() })
	if err := schema.Ensure(ctx, db.W); err != nil {
		t.Fatal(err)
	}
	_, err = db.W.ExecContext(ctx, `INSERT INTO users (id, username, email, password) VALUES (1, 'alice', 'alice@example.com', 'hash')`)
	if err != nil {
		t.Fatal(err)
	}
	_, err = db.W.ExecContext(ctx, `INSERT INTO agents (id, user_id, slug, display_name, is_default) VALUES ('main', 1, 'main', 'Main', 1)`)
	if err != nil {
		t.Fatal(err)
	}
	box, err := secretbox.New("test-secret-key-for-tasks-32bytes!", "fallback-secret-key-32bytes!")
	if err != nil {
		t.Fatal(err)
	}
	em := &stubEmitter{}
	rt := New(Config{
		DB:      db,
		Box:     box,
		Agents:  stubAgents{},
		Emitter: em,
		Engine:  eng,
		UserID:  func(*http.Request) (int64, bool) { return 1, true },
	})
	return rt, db, em
}

func TestTasksCRUDAndRunNow(t *testing.T) {
	eng := &stubEngine{resp: RunResult{RunID: "run-1", Result: jsv.NewObject().Set("content", "All good")}}
	rt, _, _ := newTestRuntime(t, eng)
	ctx := context.Background()
	if err := rt.Start(ctx); err != nil {
		t.Fatal(err)
	}
	defer rt.Stop()

	// Create a scheduled task
	created, err := rt.CreateTask(ctx, 1, "main", jsv.NewObject().
		Set("name", "Morning check").
		Set("triggerType", "schedule").
		Set("triggerConfig", jsv.NewObject().Set("cronExpression", "0 9 * * *")).
		Set("taskType", "agent_prompt").
		Set("taskConfig", jsv.NewObject().Set("prompt", "Check status")).
		Set("enabled", true))
	if err != nil {
		t.Fatalf("CreateTask: %v", err)
	}
	taskID := int64(jsv.Number(created.Val("id")))
	if taskID <= 0 {
		t.Fatalf("unexpected created task: %v", created)
	}

	// List tasks
	listed, err := rt.ListTasks(ctx, 1, "main")
	if err != nil || len(listed) != 1 || jsv.Text(listed[0].Val("name")) != "Morning check" {
		t.Fatalf("ListTasks: %v, %v", listed, err)
	}

	// Run task now
	res, err := rt.RunTaskNow(ctx, taskID, 1)
	if err != nil || !jsv.Truthy(res.Val("running")) {
		t.Fatalf("RunTaskNow: %v, %v", res, err)
	}
	rt.Wait()

	eng.mu.Lock()
	runCount := len(eng.runs)
	eng.mu.Unlock()
	if runCount != 1 {
		t.Fatalf("expected 1 run, got %d", runCount)
	}
}

func TestHandleEventDeduplicatesFingerprint(t *testing.T) {
	eng := &stubEngine{resp: RunResult{RunID: "run-2", Result: jsv.NewObject().Set("content", "Welcomed")}}
	rt, _, _ := newTestRuntime(t, eng)
	if err := rt.Start(context.Background()); err != nil {
		t.Fatal(err)
	}
	defer rt.Stop()

	ctx := context.Background()
	_, err := rt.repo.create(ctx, 1, normalizedTask{
		AgentID:    "main",
		Name:       "Welcome",
		Triggers:   []normalizedTrigger{{Type: "messaging_member_joined", Config: jsv.NewObject().Set("platform", "discord")}},
		TaskType:   "agent_prompt",
		TaskConfig: jsv.NewObject().Set("prompt", "Say hi"),
		Enabled:    true,
	})
	if err != nil {
		t.Fatal(err)
	}

	ev := map[string]any{
		"userId":     float64(1),
		"platform":   "discord",
		"spaceId":    "guild-1",
		"memberId":   "user-9",
		"occurredAt": time.Now().UTC().Format(time.RFC3339),
	}
	rt.HandleEvent("messaging", "member_joined", ev)
	rt.Wait()
	// Same fingerprint should be skipped
	rt.HandleEvent("messaging", "member_joined", ev)
	rt.Wait()

	eng.mu.Lock()
	defer eng.mu.Unlock()
	if len(eng.runs) != 1 {
		t.Fatalf("expected 1 run (deduped), got %d", len(eng.runs))
	}
}

func TestCreateTaskFromHTTPJSON(t *testing.T) {
	rt, _, _ := newTestRuntime(t, &stubEngine{})
	mux := http.NewServeMux()
	rt.Routes(mux)
	req := httptest.NewRequest(http.MethodPost, "/api/tasks", strings.NewReader(`{"name":"Check","triggerType":"schedule","triggerConfig":{"mode":"recurring","cronExpression":"*/15 * * * *"},"taskConfig":{"loopPaused":true},"prompt":"Check status","enabled":true}`))
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, req)
	if rec.Code != http.StatusCreated {
		t.Fatalf("status %d: %s", rec.Code, rec.Body.String())
	}
	if !strings.Contains(rec.Body.String(), `"cronExpression":"*/15 * * * *"`) {
		t.Fatalf("missing schedule: %s", rec.Body.String())
	}
}

func TestCreateTaskFromHTTPJSONHonorsBodyAgentID(t *testing.T) {
	rt, db, _ := newTestRuntime(t, &stubEngine{})
	_, err := db.W.ExecContext(context.Background(), `INSERT INTO agents (id, user_id, slug, display_name, is_default) VALUES ('agent-ops', 1, 'ops', 'Ops', 0)`)
	if err != nil {
		t.Fatal(err)
	}
	mux := http.NewServeMux()
	rt.Routes(mux)

	req := httptest.NewRequest(
		http.MethodPost,
		"/api/tasks",
		strings.NewReader(`{"name":"Ops Check","agentId":"agent-ops","triggerType":"manual","triggerConfig":{},"prompt":"Run ops check","enabled":true}`),
	)
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, req)
	if rec.Code != http.StatusCreated {
		t.Fatalf("status %d: %s", rec.Code, rec.Body.String())
	}
	if !strings.Contains(rec.Body.String(), `"agentId":"agent-ops"`) {
		t.Fatalf("expected task on agent-ops, got: %s", rec.Body.String())
	}

	// Verify it appears under agent-ops and not main
	opsTasks, err := rt.ListTasks(context.Background(), 1, "agent-ops")
	if err != nil || len(opsTasks) != 1 {
		t.Fatalf("expected 1 task on agent-ops, got %d (err=%v)", len(opsTasks), err)
	}
	mainTasks, err := rt.ListTasks(context.Background(), 1, "main")
	if err != nil || len(mainTasks) != 0 {
		t.Fatalf("expected 0 tasks on main, got %d (err=%v)", len(mainTasks), err)
	}
}

// rescheduleEngine moves the task it runs to another time, as the user or the
// agent itself can while the run is going.
type rescheduleEngine struct {
	rt     *Runtime
	config *jsv.Object
}

func (e *rescheduleEngine) RunTask(ctx context.Context, req RunRequest) (RunResult, error) {
	if e.config != nil {
		if _, err := e.rt.UpdateTask(ctx, req.TaskID, 1, jsv.NewObject().Set("triggerConfig", e.config)); err != nil {
			return RunResult{}, err
		}
	}
	return RunResult{RunID: "run-1", Result: jsv.NewObject().Set("content", "Done")}, nil
}

func TestOneTimeTaskRescheduledDuringItsRunIsKept(t *testing.T) {
	later := time.Now().Add(24 * time.Hour).UTC().Format(time.RFC3339)
	for _, tc := range []struct {
		name   string
		config *jsv.Object
		kept   int
	}{
		{"left alone", nil, 0},
		{"another time", jsv.NewObject().Set("mode", "one_time").Set("runAt", later), 1},
		{"made recurring", jsv.NewObject().Set("mode", "recurring").Set("cronExpression", "0 9 * * *"), 1},
	} {
		t.Run(tc.name, func(t *testing.T) {
			eng := &rescheduleEngine{config: tc.config}
			rt, db, em := newTestRuntime(t, eng)
			eng.rt = rt
			ctx := context.Background()
			if _, err := rt.CreateTask(ctx, 1, "main", jsv.NewObject().
				Set("name", "Remind me").
				Set("triggerType", "schedule").
				Set("triggerConfig", jsv.NewObject().Set("mode", "one_time").Set("runAt", later)).
				Set("taskType", "agent_prompt").
				Set("taskConfig", jsv.NewObject().Set("prompt", "Remind me")).
				Set("enabled", true)); err != nil {
				t.Fatal(err)
			}
			if _, err := db.W.Exec(`UPDATE task_triggers SET config = json_set(config, '$.runAt', strftime('%Y-%m-%dT%H:%M:%fZ', 'now', '-1 minute'))`); err != nil {
				t.Fatal(err)
			}
			due, err := rt.repo.listDueOneTime(ctx)
			if err != nil || len(due) != 1 {
				t.Fatalf("due = %v, %v", due, err)
			}
			rt.runOneTimeTask(ctx, due[0])

			var kept int
			if err := db.W.QueryRow(`SELECT COUNT(*) FROM scheduled_tasks`).Scan(&kept); err != nil {
				t.Fatal(err)
			}
			if kept != tc.kept {
				t.Fatalf("tasks left = %d, want %d", kept, tc.kept)
			}
			if deleted := slices.Contains(em.events, "tasks:task_deleted"); deleted != (tc.kept == 0) {
				t.Fatalf("events = %v", em.events)
			}
		})
	}
}
