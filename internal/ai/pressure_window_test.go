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

func TestUnspecifiedOutputBudgetLeavesRoomForAnOrdinarySmallModelChat(t *testing.T) {
	for _, window := range []int{1024, 4096, 8000, 16000, 32000, 128000} {
		budget := ContextBudgetFor(window, 0)
		if budget.InputBudget < window/2 || budget.InputBudget+budget.OutputReserve+budget.SafetyReserve != window || budget.OutputReserve > DefaultMaxOutputTokens {
			t.Fatalf("unbalanced budget for %d: %+v", window, budget)
		}
		p := &ContextPressure{Summarize: func(context.Context, []llm.Message) (string, error) {
			t.Fatal("short chat should not be summarized")
			return "", nil
		}}
		res, err := p.Prepare(context.Background(), PrepareRequest{ContextWindow: window, Messages: []llm.Message{{Role: "user", Content: "Remember the blue folder"}, {Role: "assistant", Content: "The blue folder."}, {Role: "user", Content: "Which folder?"}}})
		if err != nil || res.Changed || res.Irreducible {
			t.Fatalf("window=%d: %+v, %v", window, res, err)
		}
	}
}

func TestProactiveCompactionTriggersBeforeInputBudgetFull(t *testing.T) {
	const window = 32_000
	budget := ContextBudgetFor(window, 1600)
	if budget.CompactThreshold() >= budget.InputBudget {
		t.Fatalf("expected proactive threshold below InputBudget: %+v", budget)
	}
	// Build a transcript between CompactThreshold (88%) and InputBudget (100%).
	var messages []llm.Message
	for i := range 20 {
		messages = append(messages,
			llm.Message{Role: "user", Content: fmt.Sprintf("turn %d %s", i, strings.Repeat("a", 2600))},
			llm.Message{Role: "assistant", Content: fmt.Sprintf("reply %d %s", i, strings.Repeat("b", 2600))})
	}
	est := EstimateTokenCount(messages, nil)
	if est <= budget.CompactThreshold() || est >= budget.InputBudget {
		t.Fatalf("test setup tokens=%d must sit between CompactThreshold=%d and InputBudget=%d", est, budget.CompactThreshold(), budget.InputBudget)
	}
	summarized := false
	p := &ContextPressure{
		Summarize: func(context.Context, []llm.Message) (string, error) {
			summarized = true
			return "compact summary", nil
		},
	}
	res, err := p.Prepare(context.Background(), PrepareRequest{ContextWindow: window, MaxOutputTokens: 1600, Messages: messages})
	if err != nil || !res.Changed || !summarized {
		t.Fatalf("expected proactive compaction: changed=%v summarized=%v err=%v", res.Changed, summarized, err)
	}
}
