package agent

import (
	"context"
	"log/slog"
	"math"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/NeoLabs-Systems/neoagent/internal/ai/tools"
	"github.com/NeoLabs-Systems/neoagent/internal/memory"
)

// keywordEmbedder puts a text on the "weather" axis or the "mail" axis.
type keywordEmbedder struct {
	mu    sync.Mutex
	calls int
}

func (k *keywordEmbedder) Embed(_ context.Context, req memory.EmbedRequest) (*memory.Embedding, error) {
	k.mu.Lock()
	k.calls++
	k.mu.Unlock()
	text := strings.ToLower(req.Text)
	v := []float32{0.01, 0.01}
	if strings.Contains(text, "wetter") || strings.Contains(text, "web search") {
		v[0] = 1
	}
	if strings.Contains(text, "mail") {
		v[1] = 1
	}
	return &memory.Embedding{Vector: v, Provider: "fake", Model: "m", Dimensions: 2}, nil
}

func TestRetrieveToolsByMeaningThenWords(t *testing.T) {
	registry, err := tools.NewRegistry(registryEnv{})
	if err != nil {
		t.Fatal(err)
	}
	all := registry.Definitions()
	dir := t.TempDir()

	// Without an embedder, a word of a tool's own name finds it.
	e := &Engine{vectors: newToolVectors(dir)}
	words := e.retrieveTools(registry, all, "web search for news", e.embedRequest(context.Background(), "web search for news", 1, "a").wait(context.Background()), 1, "a")
	if len(words) == 0 || !math.IsNaN(words[0].Similarity) {
		t.Fatalf("word retrieval %+v", words)
	}

	emb := &keywordEmbedder{}
	e = &Engine{vectors: newToolVectors(dir), deps: Deps{Embedder: emb, DataDir: dir}}
	const request = "wie wird das wetter"
	query := e.embedRequest(context.Background(), request, 1, "a").wait(context.Background())
	// The first run warms the vectors in the background.
	e.retrieveTools(registry, all, request, query, 1, "a")
	deadline := time.Now().Add(5 * time.Second)
	for {
		e.vectors.mu.Lock()
		done := len(e.vectors.warming) == 0 && len(e.vectors.vectors) >= len(all)
		e.vectors.mu.Unlock()
		if done || time.Now().After(deadline) {
			break
		}
		time.Sleep(10 * time.Millisecond)
	}
	ranked := e.retrieveTools(registry, all, request, query, 1, "a")
	if len(ranked) != rankedTools || math.IsNaN(ranked[0].Similarity) || ranked[0].Similarity < 0.9 {
		t.Fatalf("ranked %+v", ranked)
	}
	// The vectors outlive a restart.
	reloaded := newToolVectors(dir)
	reloaded.load()
	if len(reloaded.vectors) < len(all) {
		t.Fatalf("reloaded %d of %d", len(reloaded.vectors), len(all))
	}
}

// slowEmbedder answers when released.
type slowEmbedder struct {
	release chan struct{}
	queries atomic.Int32
}

func (s *slowEmbedder) Embed(ctx context.Context, req memory.EmbedRequest) (*memory.Embedding, error) {
	if req.InputType == "query" {
		s.queries.Add(1)
	}
	select {
	case <-s.release:
		return &memory.Embedding{Vector: []float32{1, 0}, Provider: "fake", Model: "m", Dimensions: 2}, nil
	case <-ctx.Done():
		return nil, ctx.Err()
	}
}

// Recall and tool retrieval share one embedding, and a slow provider costs a
// request its budget once instead of holding it up.
func TestARequestIsEmbeddedOnceWithinABudget(t *testing.T) {
	ctx := context.Background()
	emb := &slowEmbedder{release: make(chan struct{})}
	e := &Engine{deps: Deps{Embedder: emb}, log: slog.New(slog.DiscardHandler)}

	late := e.embedRequest(ctx, "wie wird das wetter", 1, "a")
	late.deadline = time.Now().Add(20 * time.Millisecond)
	started := time.Now()
	for range 2 { // recall and tool retrieval
		if late.wait(ctx) != nil {
			t.Fatal("an embedding that never came")
		}
	}
	if waited := time.Since(started); waited > time.Second {
		t.Errorf("waited %v past the budget", waited)
	}
	close(emb.release)
	<-late.done
	if late.wait(ctx) == nil {
		t.Error("an embedding that arrived later was thrown away")
	}
	if emb.queries.Load() != 1 {
		t.Errorf("%d embedding calls for one request", emb.queries.Load())
	}
	if e.embedRequest(ctx, "  ", 1, "a") != nil || (&Engine{}).embedRequest(ctx, "hi", 1, "a").wait(ctx) != nil {
		t.Error("an embedding without a text or a provider")
	}
}
