package ai

import (
	"context"
	"fmt"
	"strings"
	"testing"

	"github.com/NeoLabs-Systems/neolabs-go/llm"
)

// A summarizer with a smaller window than the run's model gets chunks that
// fit its own window.
func TestCompactionChunksFitTheSummarizersWindow(t *testing.T) {
	const runWindow, summarizerWindow = 400_000, 16_000
	limit := ContextBudgetFor(summarizerWindow, 1600).InputBudget
	var messages []llm.Message
	for i := range 60 {
		messages = append(messages,
			llm.Message{Role: "user", Content: fmt.Sprintf("question %d %s", i, strings.Repeat("words ", 2000))},
			llm.Message{Role: "assistant", Content: fmt.Sprintf("answer %d %s", i, strings.Repeat("reply ", 2000))})
	}
	calls := 0
	p := &ContextPressure{
		Summarize: func(_ context.Context, msgs []llm.Message) (string, error) {
			calls++
			if got := EstimateTokenCount(msgs, nil); got > limit {
				t.Errorf("summary request of %d tokens, summarizer fits %d", got, limit)
			}
			return "summary", nil
		},
		SummaryWindow: func(_ context.Context, run int) int {
			if run != runWindow {
				t.Errorf("run window %d", run)
			}
			return summarizerWindow
		},
	}
	res, err := p.Prepare(context.Background(), PrepareRequest{ContextWindow: runWindow, Messages: messages, Force: true})
	if err != nil || !res.Changed || calls < 2 {
		t.Fatalf("changed=%v calls=%d err=%v", res.Changed, calls, err)
	}
}
