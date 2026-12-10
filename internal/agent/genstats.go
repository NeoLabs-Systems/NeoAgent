package agent

import (
	"math"
	"time"

	"github.com/NeoLabs-Systems/neolabs-go/llm"
)

// GenerationStats sums a run's model calls into the two figures the chat
// shows: how fast the model generated, and how much of its prompts the
// provider served from its cache.
//
// Throughput is generated tokens (reasoning included) over the time from a
// call's first streamed token to its end, so queueing and prompt processing do
// not count. A call that delivered its output in one piece cannot be timed and
// is left out. The hit rate is cached prompt tokens over prompt tokens, over
// the calls whose provider reported cache accounting. A figure no call could
// give is unavailable, which is not the same as zero.
type GenerationStats struct {
	GeneratedTokens int
	Generating      time.Duration
	TimedCalls      int
	PromptTokens    int
	CachedTokens    int
	CacheCalls      int
	Calls           int
}

// add counts one finished model call; window is how long its output streamed.
func (g *GenerationStats) add(u *llm.Usage, window time.Duration) {
	g.Calls++
	if u == nil {
		return
	}
	if window > 0 && u.OutputTokens > 0 {
		g.GeneratedTokens += u.OutputTokens
		g.Generating += window
		g.TimedCalls++
	}
	if u.CacheReported && u.InputTokens > 0 {
		g.PromptTokens += u.InputTokens
		g.CachedTokens += min(u.CachedReadTokens, u.InputTokens)
		g.CacheCalls++
	}
}

// TokensPerSecond is the throughput, ok false when no call could be timed.
func (g GenerationStats) TokensPerSecond() (float64, bool) {
	if g.TimedCalls == 0 || g.Generating <= 0 {
		return 0, false
	}
	return float64(g.GeneratedTokens) / g.Generating.Seconds(), true
}

// CacheHitRate is the cached share of prompt tokens (0..1), ok false when no
// call reported cache accounting.
func (g GenerationStats) CacheHitRate() (float64, bool) {
	if g.CacheCalls == 0 || g.PromptTokens == 0 {
		return 0, false
	}
	return math.Min(1, float64(g.CachedTokens)/float64(g.PromptTokens)), true
}

// Payload is the stats as the app reads them; an unavailable figure is null.
func (g GenerationStats) Payload() map[string]any {
	var rate, hit any
	if v, ok := g.TokensPerSecond(); ok {
		rate = v
	}
	if v, ok := g.CacheHitRate(); ok {
		hit = v
	}
	return map[string]any{
		"tokensPerSecond": rate, "generatedTokens": g.GeneratedTokens, "generatingMs": g.Generating.Milliseconds(), "timedCalls": g.TimedCalls,
		"cacheHitRate": hit, "promptTokens": g.PromptTokens, "cachedTokens": g.CachedTokens, "cacheCalls": g.CacheCalls,
		"modelCalls": g.Calls,
	}
}

// noteGeneration adds a finished model call to the run's stats.
func (r *Run) noteGeneration(u *llm.Usage, window time.Duration) {
	r.mu.Lock()
	r.generation.add(u, window)
	r.mu.Unlock()
}

// Generation is the run's stats so far.
func (r *Run) Generation() GenerationStats {
	r.mu.Lock()
	defer r.mu.Unlock()
	return r.generation
}
