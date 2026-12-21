package tasks

import (
	"context"
	"errors"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/NeoLabs-Systems/neoagent/internal/tasks/jsv"
)

var errNoModel = errors.New("all models are cooling down")

type outageFailures struct{}

func (outageFailures) IsOutage(err error) bool { return errors.Is(err, errNoModel) }

type keyNotices struct{}

func (keyNotices) Fixed(_ context.Context, _ int64, _, key string, values map[string]string) string {
	return key + values["name"]
}

// sentMessages records what reached a chat.
type sentMessages struct {
	mu   sync.Mutex
	sent []string
}

func (*sentMessages) IsRefusedSharedRecipient(int64, string, Target) bool { return false }
func (*sentMessages) ReachableSharedTarget(_ int64, _ string, t Target) Target {
	return t
}
func (*sentMessages) IsPublicPlatform(string) bool                 { return false }
func (*sentMessages) PlatformConnected(int64, string, string) bool { return true }
func (*sentMessages) CheckInContext(context.Context, int64, string, Target) (ChatContext, error) {
	return ChatContext{}, nil
}
func (*sentMessages) FormatOutgoing(_, content string) string { return content }
func (m *sentMessages) Send(_ context.Context, req SendRequest) (any, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.sent = append(m.sent, req.Message)
	return nil, nil
}
func (*sentMessages) AccessTargets(context.Context, int64, string, string) ([]AccessTarget, error) {
	return nil, nil
}

func (m *sentMessages) messages() []string {
	m.mu.Lock()
	defer m.mu.Unlock()
	return append([]string(nil), m.sent...)
}

type heldState struct {
	slot     string
	attempts int
	retry    string
}

func held(t *testing.T, rt *Runtime, taskID int64) heldState {
	t.Helper()
	var slot, retry *string
	var s heldState
	if err := rt.repo.db.W.QueryRow(`SELECT held_slot, held_attempts, held_retry_at FROM scheduled_tasks WHERE id = ?`, taskID).
		Scan(&slot, &s.attempts, &retry); err != nil {
		t.Fatal(err)
	}
	if slot != nil {
		s.slot = *slot
	}
	if retry != nil {
		s.retry = *retry
	}
	return s
}

// A daily routine no model can run waits for one: the owner hears once, in
// their language, the occurrence runs late once a model answers, and a
// failure of the routine's own is reported as one.
func TestRoutinesWaitForAModelAndCatchUp(t *testing.T) {
	eng := &stubEngine{err: errNoModel}
	rt, db, _ := newTestRuntime(t, eng)
	chat := &sentMessages{}
	rt.cfg.Failures, rt.cfg.Notices, rt.cfg.Messaging = outageFailures{}, keyNotices{}, chat
	ctx := context.Background()

	routine := func(name string) int64 {
		res, err := db.W.Exec(`INSERT INTO scheduled_tasks (user_id, agent_id, name, trigger_type, trigger_config, task_type, task_config, enabled)
			VALUES (1, 'main', ?, 'schedule', '{"cronExpression":"0 7 * * *"}', 'agent_prompt', '{"prompt":"news","notifyPlatform":"whatsapp","notifyTo":"me"}', 1)`, name)
		if err != nil {
			t.Fatal(err)
		}
		id, _ := res.LastInsertId()
		return id
	}
	news, recap := routine("News"), routine("Recap")
	// Hours late, as a catch-up is: only the catch-up may start this late.
	slot := jsv.ISO(time.Now().Add(-3 * time.Hour))
	scheduled := execMeta{scheduledAt: jsv.ISO(time.Now()), triggerType: "schedule", triggerSource: "schedule"}

	for _, id := range []int64{news, recap} {
		result := asObject(rt.executeTask(ctx, id, 1, scheduled))
		if result.Val("reason") != "models_unavailable" {
			t.Fatalf("outage result %v", jsv.Stringify(result))
		}
	}
	if got := chat.messages(); len(got) != 1 || got[0] != "routinesWaiting" {
		t.Fatalf("sent %q, want the waiting notice once", got)
	}
	if len(eng.runs) != 2 {
		t.Fatalf("%d engine runs: an outage is not retried at once", len(eng.runs))
	}
	h := held(t, rt, news)
	retry, _ := jsv.ParseDate(h.retry)
	if h.slot == "" || h.attempts != 0 || time.Until(retry) < 19*time.Minute {
		t.Fatalf("held %+v", h)
	}

	// The model answers again: the due catch-up runs for its own occurrence.
	db.W.Exec(`UPDATE scheduled_tasks SET held_slot = ?, held_retry_at = ? WHERE id = ?`, slot, jsv.ISO(time.Now().Add(-time.Minute)), news)
	eng.mu.Lock()
	eng.err, eng.resp = nil, RunResult{RunID: "late", Result: jsv.NewObject().Set("content", "Headlines")}
	eng.mu.Unlock()
	if err := rt.runDueCatchUps(ctx); err != nil {
		t.Fatal(err)
	}
	rt.Wait()
	last := eng.runs[len(eng.runs)-1]
	if last.ScheduledAt != slot || !strings.Contains(last.Prompt, "catches up on the occurrence due at "+slot) {
		t.Fatalf("catch-up ran as %q for %s", last.Prompt, last.ScheduledAt)
	}
	if h := held(t, rt, news); h.slot != "" {
		t.Fatalf("still held after it ran: %+v", h)
	}
	if got := chat.messages(); got[len(got)-1] != "Headlines" {
		t.Fatalf("catch-up delivered %q", got)
	}
	// Claimed once: a second poll starts nothing.
	runs := len(eng.runs)
	rt.runDueCatchUps(ctx)
	rt.Wait()
	if len(eng.runs) != runs {
		t.Fatal("catch-up started twice")
	}

	// A failure of the routine's own ends its hold and is reported.
	eng.mu.Lock()
	eng.err = errors.New("tool exploded")
	eng.mu.Unlock()
	rt.executeTask(ctx, recap, 1, scheduled)
	if h := held(t, rt, recap); h.slot != "" {
		t.Fatalf("recap still held: %+v", h)
	}
	if got := chat.messages(); got[len(got)-1] != "routineFailedRecap" {
		t.Fatalf("failure notice %q", got)
	}
}

// Held occurrences stop retrying after the last backoff step, and a catch-up
// the next occurrence would overtake is never planned.
func TestCatchUpsStopBeforeTheNextOccurrence(t *testing.T) {
	eng := &stubEngine{err: errNoModel}
	rt, db, _ := newTestRuntime(t, eng)
	rt.cfg.Failures = outageFailures{}
	ctx := context.Background()
	res, _ := db.W.Exec(`INSERT INTO scheduled_tasks (user_id, agent_id, name, trigger_type, trigger_config, task_type, task_config, enabled)
		VALUES (1, 'main', 'Every ten', 'schedule', '{"cronExpression":"*/10 * * * *"}', 'agent_prompt', '{"prompt":"x"}', 1)`)
	id, _ := res.LastInsertId()
	rt.executeTask(ctx, id, 1, execMeta{scheduledAt: jsv.ISO(time.Now()), triggerType: "schedule", triggerSource: "schedule"})
	if h := held(t, rt, id); h.slot == "" || h.retry != "" {
		t.Fatalf("every ten minutes: %+v, want held without a catch-up", h)
	}

	db.W.Exec(`UPDATE scheduled_tasks SET trigger_config = '{"cronExpression":"0 7 1 1 *"}', held_attempts = ? WHERE id = ?`, len(catchUpBackoff)-1, id)
	rt.executeTask(ctx, id, 1, execMeta{scheduledAt: jsv.ISO(time.Now()), triggerType: "schedule", triggerSource: "catch_up", catchUp: true})
	if h := held(t, rt, id); h.attempts != len(catchUpBackoff) || h.retry != "" {
		t.Fatalf("after the last attempt: %+v", h)
	}
}
