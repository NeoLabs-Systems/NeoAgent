package agent

import (
	"context"
	"iter"
	"slices"
	"testing"
	"time"

	"github.com/NeoLabs-Systems/neoagent/internal/ai"
	"github.com/NeoLabs-Systems/neolabs-go/llm"
)

// writingProvider writes the calls of its names, piece by piece.
type writingProvider struct {
	scriptedProvider
	names  []string
	pieces int
	pause  time.Duration
}

func (p *writingProvider) Stream(ctx context.Context, _ []llm.Message, _ []llm.Tool, opt llm.Options) iter.Seq2[llm.Event, error] {
	return func(yield func(llm.Event, error) bool) {
		var calls []llm.ToolCall
		for _, name := range p.names {
			call := llm.ToolCall{ID: name, Function: llm.FunctionCall{Name: name}}
			for range p.pieces {
				select {
				case <-time.After(p.pause):
				case <-ctx.Done():
					yield(llm.Event{}, context.Cause(ctx))
					return
				}
				call.Function.Arguments += "x"
				if opt.ToolDeltas && !yield(llm.Event{Type: llm.EventToolDelta, ToolCalls: []llm.ToolCall{call}}, nil) {
					return
				}
			}
			calls = append(calls, call)
		}
		yield(llm.Event{Type: llm.EventToolCalls, ToolCalls: calls}, nil)
	}
}

type watchingBackend struct {
	fakeBackend
	watched []string
}

func (b *watchingBackend) Writing(_ context.Context, s *ai.Session, call llm.ToolCall) {
	b.watched = append(b.watched, s.RunID+" "+call.Function.Name+" "+call.Function.Arguments)
}

// A model that writes a long call is at work, however long it takes, and the backend can
// follow what it writes.
func TestLongCallsAreFollowedAndNotTakenForSilence(t *testing.T) {
	st := newStack(t)
	backend := &watchingBackend{}
	st.engine.SetBackend(backend)
	r := &Run{ID: "run-w", UserID: 1, AgentID: "main-agent", Delivery: &Delivery{}, session: &ai.Session{RunID: "run-w"},
		Options: Options{ModelCallTimeout: 200 * time.Millisecond}}
	stream := func(names ...string) (last llm.Event) {
		t.Helper()
		provider := st.engine.meter(r, &writingProvider{names: names, pieces: 10, pause: 50 * time.Millisecond}, "fake")
		for event, err := range provider.Stream(t.Context(), []llm.Message{{Role: "user", Content: "x"}}, []llm.Tool{{Name: "canvas_edit"}}, llm.Options{Model: "m"}) {
			if err != nil {
				t.Fatal(err)
			}
			if event.Type == llm.EventToolDelta {
				t.Error("the loop gets a call that is not whole")
			}
			last = event
		}
		return last
	}
	if last := stream("canvas_edit"); len(last.ToolCalls) != 1 || last.ToolCalls[0].Function.Arguments != "xxxxxxxxxx" {
		t.Fatalf("the call arrives as %+v", last)
	}
	if !slices.Equal(backend.watched, []string{"run-w canvas_edit x"}) {
		t.Errorf("within a second the backend hears %q, want only the first piece", backend.watched)
	}
	if stream("no_such_tool"); len(backend.watched) != 1 {
		t.Errorf("the backend hears of a tool the model was not offered: %q", backend.watched)
	}
}
