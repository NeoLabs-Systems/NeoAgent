package agent

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"iter"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"
	"unicode/utf8"

	"github.com/NeoLabs-Systems/neoagent/internal/ai/dyn"
	"github.com/NeoLabs-Systems/neolabs-go/llm"
)

// thinkingTurn is one streamed model turn: reasoning deltas, then the end. A
// turn with fail breaks off after its deltas; one with hold waits before it ends.
type thinkingTurn struct {
	deltas []string
	final  llm.Event
	fail   error
	hold   chan struct{}
}

type thinkingProvider struct {
	scriptedProvider
	turnMu sync.Mutex
	script []thinkingTurn
}

func (p *thinkingProvider) Stream(ctx context.Context, msgs []llm.Message, _ []llm.Tool, _ llm.Options) iter.Seq2[llm.Event, error] {
	return func(yield func(llm.Event, error) bool) {
		p.turnMu.Lock()
		p.seen = append(p.seen, append([]llm.Message(nil), msgs...))
		turn := p.script[0]
		p.script = p.script[1:]
		p.turnMu.Unlock()
		for _, delta := range turn.deltas {
			if !yield(llm.Event{Type: llm.EventThinking, Content: delta}, nil) {
				return
			}
		}
		if turn.hold != nil {
			select {
			case <-turn.hold:
			case <-ctx.Done():
				yield(llm.Event{}, ctx.Err())
				return
			}
		}
		if turn.fail != nil {
			yield(llm.Event{}, turn.fail)
			return
		}
		final := turn.final
		final.Type = llm.EventDone
		if len(final.ToolCalls) > 0 {
			final.Type = llm.EventToolCalls
		} else if final.Content != "" && !yield(llm.Event{Type: llm.EventContent, Content: final.Content}, nil) {
			return
		}
		yield(final, nil)
	}
}

func newThinkingStack(t *testing.T, script ...thinkingTurn) (*stack, *thinkingProvider) {
	t.Helper()
	st := newStack(t)
	provider := &thinkingProvider{script: script}
	st.engine.deps.Models = fakeModels{provider}
	return st, provider
}

type thinkingAnswer struct {
	Status          string `json:"status"`
	ReasoningTokens int    `json:"reasoningTokens"`
	Thoughts        []struct {
		ID        string `json:"id"`
		Iteration int    `json:"iteration"`
		AfterStep int    `json:"afterStep"`
		Text      string `json:"text"`
		Status    string `json:"status"`
		Truncated bool   `json:"truncated"`
		StartedAt string `json:"startedAt"`
	} `json:"thoughts"`
}

func (s *stack) thinking(t *testing.T, runID string, userID int64) (int, thinkingAnswer) {
	t.Helper()
	r := httptest.NewRequest("GET", "/api/agents/"+runID+"/thinking", nil)
	r.SetPathValue("runId", runID)
	w := httptest.NewRecorder()
	NewAPI(s.engine, APIDeps{}).handleThinking(w, r, userID)
	var out thinkingAnswer
	if err := json.Unmarshal(w.Body.Bytes(), &out); err != nil {
		t.Fatalf("%s: %v", w.Body, err)
	}
	return w.Code, out
}

func ledgerCall(id string) []llm.ToolCall {
	return []llm.ToolCall{toolCall(id, "task_ledger", map[string]any{"goal": id})}
}

func mustRun(t *testing.T, st *stack, runID string) Result {
	t.Helper()
	result, err := st.engine.Run(context.Background(), 1, "Do the thing", Options{RunID: runID})
	if err != nil {
		t.Fatal(err)
	}
	return result
}

func TestThinkingIsKeptInRunOrderAndNowhereElse(t *testing.T) {
	const secret = "PRIVATE-THOUGHT"
	st, provider := newThinkingStack(t,
		thinkingTurn{deltas: []string{"\n", secret + " one, ", "then the ledger."}, final: llm.Event{ToolCalls: ledgerCall("c1"),
			ReasoningState: map[string]any{"encrypted_content": "SEALED-STATE"}, Usage: &llm.Usage{InputTokens: 9, OutputTokens: 9, ReasoningTokens: 4}}},
		// Reasoning that only came with the finished call counts too.
		thinkingTurn{final: llm.Event{Content: "All done.", Thinking: secret + " two"}},
	)
	var logs bytes.Buffer
	st.engine.log = slog.New(slog.NewTextHandler(&logs, &slog.HandlerOptions{Level: slog.LevelDebug}))
	result, err := st.engine.Run(context.Background(), 1, "Do the thing", Options{RunID: "r", CaptureContent: true})
	if err != nil || result.Content != "All done." {
		t.Fatalf("%+v %v", result, err)
	}

	code, got := st.thinking(t, "r", 1)
	if code != http.StatusOK || got.Status != "available" || got.ReasoningTokens != 4 || len(got.Thoughts) != 2 {
		t.Fatalf("%d %+v", code, got)
	}
	first, second := got.Thoughts[0], got.Thoughts[1]
	if first.Text != secret+" one, then the ledger." || first.Iteration != 1 || first.AfterStep != 0 || first.Status != "complete" || first.Truncated || first.StartedAt == "" {
		t.Errorf("first thought = %+v", first)
	}
	if second.Text != secret+" two" || second.Iteration != 2 || second.AfterStep != 1 {
		t.Errorf("second thought = %+v", second)
	}

	prompts, _ := json.Marshal(provider.seen)
	if strings.Contains(string(prompts), secret) {
		t.Error("thinking reached a prompt")
	}
	if strings.Contains(logs.String(), secret) {
		t.Error("thinking reached the log")
	}
	for name, query := range map[string]string{
		"run":      `SELECT COALESCE(final_response,'') || COALESCE(metadata_json,'') || COALESCE(metrics_json,'') FROM agent_runs WHERE id = 'r'`,
		"events":   `SELECT group_concat(payload_json) FROM agent_run_events WHERE run_id = 'r'`,
		"captures": `SELECT group_concat(payload_json) FROM agent_run_captures WHERE run_id = 'r'`,
		"steps":    `SELECT group_concat(COALESCE(tool_input,'') || COALESCE(result,'')) FROM agent_steps WHERE run_id = 'r'`,
	} {
		if text := st.scalar(t, query); text == "" || strings.Contains(text, secret) {
			t.Errorf("%s holds thinking, or nothing: %s", name, text)
		}
	}
	if st.scalar(t, `SELECT COUNT(*) FROM agent_run_thinking WHERE content LIKE '%SEALED-STATE%'`) != "0" {
		t.Error("the sealed reasoning state was stored")
	}
}

func TestThinkingEventsAddUpToTheThought(t *testing.T) {
	st, _ := newThinkingStack(t, thinkingTurn{deltas: []string{"Grüße 🙂 ", "und ", "weiter"}, final: llm.Event{Content: "ok"}})
	mustRun(t, st, "r")
	var text string
	var last map[string]any
	for _, ev := range st.events.events {
		if ev.name != "run:thinking" {
			continue
		}
		if ev.payload["runId"] != "r" || ev.payload["offset"] != utf16Length(text) {
			t.Fatalf("event %v does not continue %q", ev.payload, text)
		}
		text += ev.payload["text"].(string)
		last = ev.payload
	}
	if text != "Grüße 🙂 und weiter" || last["status"] != "complete" {
		t.Fatalf("events say %q, last %v", text, last)
	}
	if strings.Contains(st.events.first("run:complete")["content"].(string), "Grüße") {
		t.Fatal("thinking reached the answer")
	}
}

func TestThinkingIsReadableWhileTheModelStillThinks(t *testing.T) {
	hold := make(chan struct{})
	st, _ := newThinkingStack(t, thinkingTurn{deltas: []string{"Half a ", "thought"}, hold: hold, final: llm.Event{Content: "ok"}})
	done := make(chan struct{})
	go func() {
		defer close(done)
		_, _ = st.engine.Run(context.Background(), 1, "Go", Options{RunID: "r"})
	}()
	deadline := time.Now().Add(5 * time.Second)
	for {
		if st.scalar(t, `SELECT COUNT(*) FROM agent_runs WHERE id = 'r'`) == "1" {
			if _, got := st.thinking(t, "r", 1); len(got.Thoughts) == 1 && got.Thoughts[0].Text == "Half a thought" {
				if got.Status != "available" || got.Thoughts[0].Status != "live" {
					t.Errorf("live thought = %+v", got)
				}
				break
			}
		}
		if time.Now().After(deadline) {
			t.Fatal("the thought never became readable")
		}
		time.Sleep(5 * time.Millisecond)
	}
	close(hold)
	<-done
	if _, got := st.thinking(t, "r", 1); len(got.Thoughts) != 1 || got.Thoughts[0].Status != "complete" {
		t.Fatalf("after the run: %+v", got)
	}
}

func TestThinkingOfAFailedCallIsKeptAsInterrupted(t *testing.T) {
	st, _ := newThinkingStack(t,
		thinkingTurn{deltas: []string{"cut off"}, fail: &llm.Error{Provider: "fake", Status: 503, Message: "busy", Retryable: true}},
		thinkingTurn{deltas: []string{"again"}, final: llm.Event{Content: "ok"}},
	)
	st.engine.deps.Getenv = func(name string) string {
		if strings.Contains(name, "DELAY") {
			return "1"
		}
		return ""
	}
	mustRun(t, st, "r")
	_, got := st.thinking(t, "r", 1)
	if len(got.Thoughts) != 2 || got.Thoughts[0].Status != "interrupted" || got.Thoughts[0].Text != "cut off" || got.Thoughts[1].Status != "complete" {
		t.Fatalf("%+v", got)
	}
}

func TestThinkingSizeLimits(t *testing.T) {
	st, _ := newThinkingStack(t)
	log := newThinkingLog(st.engine, &Run{ID: "none", UserID: 1}, true)
	one := log.begin(thoughtAt{})
	// Three bytes a character, so the limit falls inside one.
	one.add(strings.Repeat("€", maxThoughtBytes))
	one.add("more")
	if text := one.text.String(); !one.truncated || len(text) > maxThoughtBytes || len(text) < maxThoughtBytes-3 || !utf8.ValidString(text) {
		t.Fatalf("one thought kept %d bytes, truncated %v", len(text), one.truncated)
	}
	total := one.text.Len()
	for range 20 {
		next := log.begin(thoughtAt{})
		next.add(strings.Repeat("x", maxThoughtBytes))
		total += next.text.Len()
	}
	if total != maxRunThinkingBytes {
		t.Fatalf("a run kept %d bytes, want %d", total, maxRunThinkingBytes)
	}
	over := log.begin(thoughtAt{})
	over.add("nothing fits any more")
	if !over.truncated || over.text.Len() != 0 {
		t.Fatalf("over the limit: %q truncated %v", over.text.String(), over.truncated)
	}
}

func TestThinkingStatusSaysWhyThereIsNone(t *testing.T) {
	ctx := context.Background()
	usage := func(reasoning int) *llm.Usage {
		return &llm.Usage{InputTokens: 5, OutputTokens: 50, ReasoningTokens: reasoning}
	}
	st, _ := newThinkingStack(t,
		thinkingTurn{final: llm.Event{Content: "ok", Usage: usage(0)}},
		thinkingTurn{final: llm.Event{Content: "ok", Usage: usage(40), ReasoningState: map[string]any{"encrypted_content": "x"}}},
		thinkingTurn{deltas: []string{"hm"}, final: llm.Event{Content: "ok"}},
	)
	expect := func(runID, want string) {
		t.Helper()
		if _, got := st.thinking(t, runID, 1); got.Status != want || (want != "available") != (len(got.Thoughts) == 0) {
			t.Errorf("%s: %+v, want %s", runID, got, want)
		}
	}
	mustRun(t, st, "plain")
	expect("plain", "none")
	mustRun(t, st, "sealed")
	expect("sealed", "hidden")
	mustRun(t, st, "open")
	expect("open", "available")
	if _, err := st.db.W.ExecContext(ctx, `DELETE FROM agent_run_thinking`); err != nil {
		t.Fatal(err)
	}
	expect("open", "expired")
	if _, err := st.db.W.ExecContext(ctx, `INSERT INTO agent_runs (id, user_id) VALUES ('old', 1)`); err != nil {
		t.Fatal(err)
	}
	expect("old", "not_recorded")
}

func TestThinkingSettingOffRecordsAndSendsNothing(t *testing.T) {
	st, _ := newThinkingStack(t, thinkingTurn{deltas: []string{"hm"}, final: llm.Event{Content: "ok", Thinking: "hm"}})
	st.engine.deps.Settings = fakeSettings{extra: dyn.Map{saveThinkingKey: false}}
	mustRun(t, st, "r")
	if _, got := st.thinking(t, "r", 1); got.Status != "off" || len(got.Thoughts) != 0 {
		t.Errorf("%+v", got)
	}
	if strings.Contains(strings.Join(st.events.names(), ","), "run:thinking") {
		t.Error("thinking was sent to the apps")
	}
}

func TestThinkingBelongsToTheRunsOwnerAndGoesWithTheRun(t *testing.T) {
	st, _ := newThinkingStack(t, thinkingTurn{deltas: []string{"mine"}, final: llm.Event{Content: "ok"}})
	if _, err := st.db.W.Exec(`INSERT INTO users (id, username, password) VALUES (2, 'other', 'x')`); err != nil {
		t.Fatal(err)
	}
	mustRun(t, st, "r")
	if code, got := st.thinking(t, "r", 2); code != http.StatusNotFound || len(got.Thoughts) != 0 {
		t.Fatalf("another account got %d %+v", code, got)
	}
	remove := func(userID int64) int {
		r := httptest.NewRequest("DELETE", "/api/agents/r", nil)
		r.SetPathValue("runId", "r")
		w := httptest.NewRecorder()
		NewAPI(st.engine, APIDeps{}).handleDelete(w, r, userID)
		return w.Code
	}
	if remove(2) != http.StatusNotFound || st.scalar(t, `SELECT COUNT(*) FROM agent_run_thinking`) != "1" {
		t.Fatal("another account removed the thinking")
	}
	if remove(1) != http.StatusOK || st.scalar(t, `SELECT COUNT(*) FROM agent_run_thinking`) != "0" {
		t.Fatal("the thinking outlived its run")
	}
}

func TestThinkingOfAStoppedRunStays(t *testing.T) {
	st, _ := newThinkingStack(t, thinkingTurn{deltas: []string{"going in circles"}, hold: make(chan struct{})})
	done := make(chan error, 1)
	go func() {
		_, err := st.engine.Run(context.Background(), 1, "Go", Options{RunID: "r"})
		done <- err
	}()
	deadline := time.Now().Add(5 * time.Second)
	for st.events.first("run:thinking") == nil {
		if time.Now().After(deadline) {
			t.Fatal("no thinking arrived")
		}
		time.Sleep(5 * time.Millisecond)
	}
	st.engine.Abort("r", 1, "")
	if err := <-done; err != nil && !errors.Is(err, context.Canceled) {
		t.Fatal(err)
	}
	if _, got := st.thinking(t, "r", 1); len(got.Thoughts) != 1 || got.Thoughts[0].Status != "interrupted" {
		t.Fatalf("%+v", got)
	}
}
