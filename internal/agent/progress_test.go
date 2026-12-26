package agent

import (
	"context"
	"testing"
	"time"

	"github.com/NeoLabs-Systems/neolabs-go/llm"
)

// slowChat holds every side call until it is cancelled.
type slowChat struct {
	*scriptedProvider
	asked, released chan struct{}
}

func (p slowChat) Chat(ctx context.Context, _ []llm.Message, _ []llm.Tool, _ llm.Options) (*llm.Result, error) {
	close(p.asked)
	<-ctx.Done()
	close(p.released)
	return nil, ctx.Err()
}

// A tool turn never waits for a progress update, and the update a run was still
// writing ends with the run.
func TestProgressUpdatesRunBesideTheLoop(t *testing.T) {
	st := newStack(t)
	provider := slowChat{st.provider, make(chan struct{}), make(chan struct{})}
	r := &Run{ID: "run-p", UserID: 1, Delivery: &Delivery{}, status: "running"}
	r.setModel(selectedModel{Provider: provider, Model: "model-1"}.handle())
	st.engine.runs[r.ID] = r
	b := newProgressBroker(st.engine, r, func(int) progressDelta {
		return progressDelta{Completed: []string{"read a page"}, Evidence: "read a page", Through: 1}
	})
	b.acceptedAt = time.Now().Add(-time.Hour)

	b.nudge() // nothing listens in a background run
	b.start(context.Background())
	b.nudge()
	select {
	case <-provider.asked:
	case <-time.After(5 * time.Second):
		t.Fatal("no update was written")
	}
	b.nudge()
	b.halt()
	select {
	case <-provider.released:
	case <-time.After(5 * time.Second):
		t.Fatal("the update outlived the run")
	}
}
