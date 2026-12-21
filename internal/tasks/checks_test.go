package tasks

import (
	"context"
	"strconv"
	"strings"
	"sync"
	"testing"

	"github.com/NeoLabs-Systems/neoagent/internal/runledger"
	"github.com/NeoLabs-Systems/neoagent/internal/tasks/jsv"
	"github.com/NeoLabs-Systems/neolabs-go/dbx"
)

// scriptedEngine answers each attempt with the next result and records the
// tools that attempt "called" in the run ledger.
type scriptedEngine struct {
	mu      sync.Mutex
	db      *dbx.DB
	answers []string
	tools   [][]runledger.ToolOutcome
	prompts []string
}

func (e *scriptedEngine) RunTask(ctx context.Context, req RunRequest) (RunResult, error) {
	e.mu.Lock()
	defer e.mu.Unlock()
	n := len(e.prompts)
	e.prompts = append(e.prompts, req.Prompt)
	runID := "run-" + strconv.Itoa(n)
	if _, err := e.db.W.ExecContext(ctx, `INSERT INTO agent_runs (id, user_id) VALUES (?, 1)`, runID); err != nil {
		return RunResult{}, err
	}
	if n < len(e.tools) {
		ledger := &runledger.Ledger{DB: e.db}
		for _, t := range e.tools[n] {
			if _, err := ledger.Append(ctx, runledger.Event{RunID: runID, UserID: 1, Type: runledger.EventToolResult,
				Payload: map[string]any{"tool": map[string]any{"name": t.Name}, "outcome": map[string]any{"status": t.Status}}}); err != nil {
				return RunResult{}, err
			}
		}
	}
	answer := ""
	if n < len(e.answers) {
		answer = e.answers[n]
	}
	return RunResult{RunID: runID, Result: jsv.NewObject().Set("content", answer)}, nil
}

func runChecked(t *testing.T, eng *scriptedEngine, checks any) *jsv.Object {
	t.Helper()
	rt, db, _ := newTestRuntime(t, eng)
	eng.db = db
	ctx := context.Background()
	created, err := rt.CreateTask(ctx, 1, "main", jsv.NewObject().Set("name", "Checked").
		Set("triggerType", "manual").Set("checks", checks).
		Set("taskConfig", jsv.NewObject().Set("prompt", "Do it")))
	if err != nil {
		t.Fatalf("CreateTask: %v", err)
	}
	if _, err := rt.RunTaskNow(ctx, int64(jsv.Number(created.Val("id"))), 1); err != nil {
		t.Fatal(err)
	}
	rt.Wait()
	return created
}

func parseChecks(t *testing.T, raw string) any {
	t.Helper()
	v, err := jsv.Decode([]byte(raw))
	if err != nil {
		t.Fatal(err)
	}
	return v
}

func TestFailedCheckRetriesWithTheReason(t *testing.T) {
	eng := &scriptedEngine{answers: []string{"Nothing found.", "The price is 42 EUR."}}
	created := runChecked(t, eng, parseChecks(t, `[{"type":"result_text","contains":"eur"}]`))
	if len(eng.prompts) != 2 {
		t.Fatalf("attempts = %d, want 2", len(eng.prompts))
	}
	if !strings.Contains(eng.prompts[0], `What you send must contain "eur".`) {
		t.Errorf("the run was not told its checks:\n%s", eng.prompts[0])
	}
	if !strings.Contains(eng.prompts[1], `The result does not contain "eur".`) {
		t.Errorf("the retry was not told why:\n%s", eng.prompts[1])
	}
	stored, _ := created.Val("taskConfig").(*jsv.Object)
	if list, _ := stored.Val("checks").([]any); len(list) != 1 {
		t.Errorf("stored checks = %v", stored.Val("checks"))
	}
}

func TestToolCheckReadsTheRunLedger(t *testing.T) {
	eng := &scriptedEngine{
		answers: []string{"Booked.", "Booked."},
		tools: [][]runledger.ToolOutcome{
			{{Name: "calendar_create", Status: "failed"}},
			{{Name: "calendar_create", Status: "failed"}, {Name: "calendar_create", Status: "success"}},
		},
	}
	runChecked(t, eng, parseChecks(t, `{"type":"tool_succeeded","tool":"calendar_create"}`))
	if len(eng.prompts) != 2 || !strings.Contains(eng.prompts[1], "called calendar_create successfully 0 time(s)") {
		t.Fatalf("prompts = %q", eng.prompts)
	}
}

func TestSilenceCanBeRequiredOrAllowed(t *testing.T) {
	eng := &scriptedEngine{answers: []string{"[NO RESPONSE]", "Here it is."}}
	runChecked(t, eng, parseChecks(t, `[{"type":"result_text","contains":"never"},{"type":"delivers"}]`))
	if len(eng.prompts) != 2 || !strings.Contains(eng.prompts[1], "stayed silent") {
		t.Fatalf("prompts = %q", eng.prompts)
	}

	// A silent run passes a text check by itself.
	quiet := &scriptedEngine{answers: []string{"[NO RESPONSE]"}}
	runChecked(t, quiet, parseChecks(t, `[{"type":"result_text","contains":"never"}]`))
	if len(quiet.prompts) != 1 {
		t.Fatalf("attempts = %d, want 1", len(quiet.prompts))
	}
}

func TestAnsweredCheckStillAppliesWithoutChecks(t *testing.T) {
	eng := &scriptedEngine{answers: []string{"", ""}}
	runChecked(t, eng, nil)
	if len(eng.prompts) != 2 || !strings.Contains(eng.prompts[1], errNotAnswered.Error()) {
		t.Fatalf("prompts = %q", eng.prompts)
	}
}

func TestChecksAreValidated(t *testing.T) {
	for _, raw := range []string{
		`"result_text"`,
		`[{"type":"telepathy"}]`,
		`[{"type":"result_text"}]`,
		`[{"type":"result_text","pattern":"("}]`,
		`[{"type":"tool_succeeded"}]`,
		`[{"type":"url_ok","url":"http://localhost:8080"}]`,
		`[{"type":"url_ok","url":"https://example.com","status":42}]`,
		`[` + strings.Repeat(`{"type":"delivers"},`, maxChecks) + `{"type":"delivers"}]`,
	} {
		_, err := normalizeChecks(parseChecks(t, raw))
		if err == nil || !IsChecksError(err) {
			t.Errorf("%s: err = %v", raw, err)
		}
	}
	got, err := normalizeChecks(parseChecks(t, `[{"type":"url_ok","url":"https://example.com/health","status":204}]`))
	if err != nil || jsv.Stringify(got) != `[{"type":"url_ok","url":"https://example.com/health","status":204,"contains":""}]` {
		t.Errorf("normalized = %s, %v", jsv.Stringify(got), err)
	}
}

func TestURLCheckUsesTheWeb(t *testing.T) {
	web := &stubWeb{codes: map[string]int{}}
	web.set("https://example.com/health", "ok: true")
	ev := &runEvidence{web: web}
	config, _ := normalizeChecks(parseChecks(t, `{"type":"url_ok","url":"https://example.com/health","contains":"OK"}`))
	cfg := config[0].(*jsv.Object)
	if reason, _ := urlCheck.Verify(context.Background(), ev, cfg); reason != "" {
		t.Errorf("healthy address failed: %s", reason)
	}
	web.codes["https://example.com/health"] = 503
	if reason, _ := urlCheck.Verify(context.Background(), ev, cfg); !strings.Contains(reason, "HTTP 503") {
		t.Errorf("reason = %q", reason)
	}
}
