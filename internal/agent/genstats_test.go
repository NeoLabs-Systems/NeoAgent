package agent

import (
	"context"
	"iter"
	"testing"
	"time"

	"github.com/NeoLabs-Systems/neolabs-go/llm"
)

func TestGenerationStatsFigures(t *testing.T) {
	var g GenerationStats
	if _, ok := g.TokensPerSecond(); ok {
		t.Fatal("no calls yet, but a throughput")
	}
	if _, ok := g.CacheHitRate(); ok {
		t.Fatal("no calls yet, but a hit rate")
	}
	if p := g.Payload(); p["tokensPerSecond"] != nil || p["cacheHitRate"] != nil {
		t.Fatalf("unavailable figures must be null: %v", p)
	}

	// Two streamed calls and one that came in one piece, across providers
	// that do and do not report their cache.
	g.add(&llm.Usage{InputTokens: 1000, OutputTokens: 100, CachedReadTokens: 800, CacheReported: true}, 2*time.Second)
	g.add(&llm.Usage{InputTokens: 1000, OutputTokens: 50, CacheReported: true}, time.Second)
	g.add(&llm.Usage{InputTokens: 5000, OutputTokens: 900}, 0)
	if rate, ok := g.TokensPerSecond(); !ok || rate != 50 {
		t.Fatalf("throughput %v %v, want 150 tokens over 3s", rate, ok)
	}
	if hit, ok := g.CacheHitRate(); !ok || hit != 0.4 {
		t.Fatalf("hit rate %v %v, want 800 of the 2000 reported prompt tokens", hit, ok)
	}
	if g.Calls != 3 || g.TimedCalls != 2 || g.CacheCalls != 2 {
		t.Fatalf("%+v", g)
	}

	// A provider that reports its cache and missed is a 0% hit rate, not unknown.
	var miss GenerationStats
	miss.add(&llm.Usage{InputTokens: 10, OutputTokens: 1, CacheReported: true}, 0)
	if hit, ok := miss.CacheHitRate(); !ok || hit != 0 {
		t.Fatalf("miss read as %v %v", hit, ok)
	}
	if _, ok := miss.TokensPerSecond(); ok {
		t.Fatal("an untimed call gave a throughput")
	}
}

type pacedProvider struct {
	scriptedProvider
	firstToken, pause time.Duration
	usage             *llm.Usage
}

func (p *pacedProvider) Stream(context.Context, []llm.Message, []llm.Tool, llm.Options) iter.Seq2[llm.Event, error] {
	return func(yield func(llm.Event, error) bool) {
		time.Sleep(p.firstToken) // queueing and prompt processing: not generation
		if !yield(llm.Event{Type: llm.EventThinking, Content: "hmm"}, nil) {
			return
		}
		time.Sleep(p.pause)
		if !yield(llm.Event{Type: llm.EventContent, Content: "hi"}, nil) {
			return
		}
		time.Sleep(p.pause)
		yield(llm.Event{Type: llm.EventDone, Content: "hi", Usage: p.usage}, nil)
	}
}

// The streamed window starts at the first generated delta, so the wait for
// the first token does not lower the throughput.
func TestStreamTimesGenerationFromTheFirstDelta(t *testing.T) {
	st := newStack(t)
	firstToken, pause := 300*time.Millisecond, 20*time.Millisecond
	r := &Run{ID: "run-g", UserID: 1, AgentID: "main-agent", Delivery: &Delivery{}}
	provider := st.engine.meter(r, &pacedProvider{firstToken: firstToken, pause: pause, usage: &llm.Usage{InputTokens: 10, OutputTokens: 20}}, "fake")
	for _, err := range provider.Stream(context.Background(), []llm.Message{{Role: "user", Content: "x"}}, nil, llm.Options{Model: "m"}) {
		if err != nil {
			t.Fatal(err)
		}
	}
	g := r.Generation()
	if g.TimedCalls != 1 || g.Generating < 2*pause || g.Generating >= firstToken {
		t.Fatalf("window %v over %d timed calls, want about %v", g.Generating, g.TimedCalls, 2*pause)
	}
	if _, ok := g.CacheHitRate(); ok {
		t.Fatal("a provider without cache accounting gave a hit rate")
	}
}
