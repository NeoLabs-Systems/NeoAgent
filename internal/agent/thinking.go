package agent

import (
	"context"
	"strings"
	"sync"
	"time"
	"unicode/utf8"

	"github.com/google/uuid"

	"github.com/NeoLabs-Systems/neoagent/internal/ai/dyn"
	"github.com/NeoLabs-Systems/neoagent/internal/runledger"
)

// The model's thinking, for the person who reads the run afterwards. It is
// taken off the model stream and goes to two places only: the owner's apps,
// live, and agent_run_thinking. The agent loop never sees it, so it cannot
// reach a prompt, the ledger or the answer. Encrypted reasoning state travels
// on its own (llm.Message.ReasoningState) and is not touched here.

const (
	// saveThinkingKey is the per-agent setting; anything but false means on.
	saveThinkingKey = "save_run_thinking"

	// One model call keeps this much thinking, a whole run that much. What is
	// over the limit is cut off, and the thought says so.
	maxThoughtBytes     = 64 << 10
	maxRunThinkingBytes = 1 << 20

	// Deltas arrive a few characters at a time; the apps get them in batches.
	thinkingEmitEvery = 400 * time.Millisecond
)

// How a thought ended, as the apps read it.
const (
	thoughtLive        = "live"
	thoughtComplete    = "complete"
	thoughtInterrupted = "interrupted" // stopped, or the model call failed
)

// What agent_runs.metadata_json says about a run's thinking ("thinking" key).
// A run from before this was recorded has no such key.
const (
	thinkingMetaKey  = "thinking"
	thinkingOff      = "off"      // the agent's setting was off
	thinkingOn       = "on"       // on, and nothing has come yet
	thinkingRecorded = "recorded" // at least one thought was stored
)

// Why a run has thoughts to show, or none.
const (
	thinkingAvailable   = "available"
	thinkingNone        = "none"         // the model returned no reasoning
	thinkingHidden      = "hidden"       // it reasoned, the provider keeps the text
	thinkingExpired     = "expired"      // removed by the retention period
	thinkingNotRecorded = "not_recorded" // the run is older than the feature
)

func savesThinking(settings dyn.Map) bool { return settings[saveThinkingKey] != false }

// thinkingMeta is the metadata value a run starts with.
func thinkingMeta(on bool) string {
	if on {
		return thinkingOn
	}
	return thinkingOff
}

// thinkingLog collects the thinking of one run. A nil log records nothing,
// which is how the setting turns it off.
type thinkingLog struct {
	e *Engine
	r *Run

	mu   sync.Mutex
	used int
	// open are the thoughts still being written, for apps that open the run in
	// the middle of one.
	open     []*thought
	recorded bool
}

func newThinkingLog(e *Engine, r *Run, on bool) *thinkingLog {
	if !on {
		return nil
	}
	return &thinkingLog{e: e, r: r}
}

// thoughtAt is where in the run a model call happened.
type thoughtAt struct {
	iteration int
	// afterStep is the index of the last step before the call: the steps that
	// follow are what the thinking led to.
	afterStep int
	model     string
}

// thought is the thinking of one model call. A nil thought ignores everything.
type thought struct {
	log *thinkingLog
	at  thoughtAt
	id  string

	// Guarded by log.mu.
	text             strings.Builder
	truncated        bool
	status           string
	started, updated time.Time

	// Only the model call's goroutine touches these: text not sent yet, and
	// where in the thought it starts, in UTF-16 units as the apps count.
	pending     string
	pendingFrom int
	emitted     time.Time
}

func (l *thinkingLog) begin(at thoughtAt) *thought {
	if l == nil {
		return nil
	}
	return &thought{log: l, at: at, id: uuid.NewString(), status: thoughtLive}
}

// add takes a delta of the model's reasoning text.
func (t *thought) add(delta string) {
	if t == nil || delta == "" {
		return
	}
	now := time.Now()
	t.log.mu.Lock()
	if t.started.IsZero() {
		if delta = strings.TrimLeft(delta, " \t\r\n"); delta == "" {
			t.log.mu.Unlock()
			return
		}
		t.started = now
		t.log.open = append(t.log.open, t)
	}
	t.updated = now
	if !t.truncated {
		room := min(maxThoughtBytes-t.text.Len(), maxRunThinkingBytes-t.log.used)
		kept := cutText(delta, room)
		t.truncated = len(kept) < len(delta)
		t.text.WriteString(kept)
		t.log.used += len(kept)
		t.pending += kept
	}
	t.log.mu.Unlock()
	if now.Sub(t.emitted) >= thinkingEmitEvery {
		t.flush()
	}
}

// flush sends what the apps have not seen yet. It is also called when the
// model moves on to its answer, so no tail waits for the end of the call.
func (t *thought) flush() {
	if t != nil && t.pending != "" {
		t.emit()
	}
}

func (t *thought) emit() {
	t.log.mu.Lock()
	event := t.view(t.pending)
	t.log.mu.Unlock()
	event["runId"], event["offset"] = t.log.r.ID, t.pendingFrom
	t.pending, t.pendingFrom, t.emitted = "", t.pendingFrom+utf16Length(t.pending), time.Now()
	t.log.e.Emit(t.log.r.UserID, "run:thinking", event)
}

// end closes the thought and stores it. whole is the reasoning the finished
// call reported, used when none of it was streamed.
func (t *thought) end(whole string, complete bool) {
	if t == nil {
		return
	}
	if t.started.IsZero() {
		t.add(whole)
	}
	if t.started.IsZero() {
		return
	}
	l := t.log
	l.mu.Lock()
	t.status = thoughtInterrupted
	if complete {
		t.status = thoughtComplete
	}
	first := !l.recorded
	l.recorded = true
	l.mu.Unlock()

	// Stored before it leaves open, so a reader finds it in one place or both.
	ctx := context.Background()
	l.e.execDB(ctx, `INSERT INTO agent_run_thinking (id, run_id, user_id, iteration, after_step, model, content, status, truncated, duration_ms, started_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`, t.id, l.r.ID, l.r.UserID, t.at.iteration, t.at.afterStep, nullString(t.at.model),
		t.text.String(), t.status, t.truncated, t.duration(), thoughtTime(t.started))
	if first {
		l.e.PersistMetadata(l.r.ID, map[string]any{thinkingMetaKey: thinkingRecorded})
	}
	l.mu.Lock()
	for i, open := range l.open {
		if open == t {
			l.open = append(l.open[:i:i], l.open[i+1:]...)
			break
		}
	}
	l.mu.Unlock()
	t.emit()
}

// live are the thoughts still being written.
func (l *thinkingLog) live() []map[string]any {
	if l == nil {
		return nil
	}
	l.mu.Lock()
	defer l.mu.Unlock()
	out := make([]map[string]any, len(l.open))
	for i, t := range l.open {
		out[i] = t.view(t.text.String())
	}
	return out
}

// view is the thought as the apps read it, carrying text. Callers hold log.mu.
func (t *thought) view(text string) map[string]any {
	return map[string]any{"id": t.id, "iteration": t.at.iteration, "afterStep": t.at.afterStep, "model": nullString(t.at.model), "text": text,
		"status": t.status, "truncated": t.truncated, "durationMs": t.duration(), "startedAt": thoughtTime(t.started)}
}

// duration is how long the thinking streamed; 0 when it came in one piece.
func (t *thought) duration() int64 { return t.updated.Sub(t.started).Milliseconds() }

func thoughtTime(at time.Time) string { return at.UTC().Format("2006-01-02T15:04:05.000Z") }

// cutText is the longest prefix of text that fits, on a character boundary.
func cutText(text string, limit int) string {
	if len(text) <= limit {
		return text
	}
	limit = max(0, limit)
	for limit > 0 && !utf8.RuneStart(text[limit]) {
		limit--
	}
	return text[:limit]
}

// runThinking is a run's thinking as GET /api/agents/{runId}/thinking answers
// it: the thoughts in order and, when there are none, why.
func (e *Engine) runThinking(ctx context.Context, run map[string]any) (map[string]any, error) {
	id := fmtAny(run["id"])
	// Live before stored: a thought that ends in between shows up twice, never
	// not at all, and the stored one wins.
	var live []map[string]any
	if r, ok := e.RunInfo(id); ok {
		live = r.thinking.live()
	}
	thoughts, err := rows(ctx, e.deps.DB.R, `SELECT id, iteration, after_step AS afterStep, model, content AS text, status, truncated,
		duration_ms AS durationMs, started_at AS startedAt FROM agent_run_thinking WHERE run_id = ? ORDER BY rowid ASC`, id)
	if err != nil {
		return nil, err
	}
	stored := map[any]bool{}
	for _, t := range thoughts {
		stored[t["id"]] = true
		t["truncated"] = dyn.Truthy(t["truncated"])
	}
	for _, t := range live {
		if !stored[t["id"]] {
			thoughts = append(thoughts, t)
		}
	}
	var reasoningTokens int64
	if err := e.deps.DB.R.QueryRowContext(ctx, `SELECT COALESCE(SUM(reasoning_tokens), 0) FROM agent_model_usage WHERE run_id = ?`, id).Scan(&reasoningTokens); err != nil {
		return nil, err
	}
	recorded, _ := runledger.ParseObject(fmtAny(run["metadata_json"]))[thinkingMetaKey].(string)
	return map[string]any{"runId": id, "status": thinkingStatus(len(thoughts), recorded, reasoningTokens), "reasoningTokens": reasoningTokens, "thoughts": thoughts}, nil
}

func thinkingStatus(thoughts int, recorded string, reasoningTokens int64) string {
	switch {
	case thoughts > 0:
		return thinkingAvailable
	case recorded == thinkingOff:
		return thinkingOff
	case recorded == thinkingRecorded:
		return thinkingExpired
	case recorded != thinkingOn:
		return thinkingNotRecorded
	case reasoningTokens > 0:
		return thinkingHidden
	}
	return thinkingNone
}
