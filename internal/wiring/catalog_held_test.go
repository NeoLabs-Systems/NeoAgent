package wiring

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"sync"
	"testing"
	"testing/synctest"
	"time"

	"github.com/NeoLabs-Systems/neoagent/internal/neorouterapi"
	"github.com/NeoLabs-Systems/neoagent/internal/settings"
	"github.com/NeoLabs-Systems/neolabs-go/llm"
)

// slowLists is a provider that takes a second to list its models.
type slowLists struct {
	mu     sync.Mutex
	models []string
	err    error
	loads  int
}

func (s *slowLists) load(ctx context.Context) ([]llm.CatalogModel, error) {
	select {
	case <-time.After(time.Second):
	case <-ctx.Done():
		return nil, ctx.Err()
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	s.loads++
	if s.err != nil {
		return nil, s.err
	}
	out := make([]llm.CatalogModel, 0, len(s.models))
	for _, id := range s.models {
		out = append(out, llm.CatalogModel{Model: llm.Model{ID: id}})
	}
	return out, nil
}

func (s *slowLists) set(err error, models ...string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.err, s.models = err, models
}

func (s *slowLists) count() int {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.loads
}

func TestHeldModelLists(t *testing.T) {
	const ttl = 5 * time.Minute
	// ask lists the models and reports what came back and how long it took.
	ask := func(c *catalogCache, s *slowLists, held bool) (string, bool, time.Duration, error) {
		start := time.Now()
		models, stale, err := c.list(context.Background(), "k", ttl, held, s.load)
		var ids []string
		for _, m := range models {
			ids = append(ids, m.ID)
		}
		return strings.Join(ids, ","), stale, time.Since(start), err
	}
	expect := func(t *testing.T, c *catalogCache, s *slowLists, held bool, want string, wantStale bool, wantWait time.Duration) {
		t.Helper()
		got, stale, waited, err := ask(c, s, held)
		if err != nil || got != want || stale != wantStale || waited != wantWait {
			t.Fatalf("got %q stale=%v after %v (%v), want %q stale=%v after %v", got, stale, waited, err, want, wantStale, wantWait)
		}
	}

	t.Run("an old list answers at once and is replaced behind the caller", func(t *testing.T) {
		synctest.Test(t, func(t *testing.T) {
			c, s := &catalogCache{}, &slowLists{models: []string{"a"}}
			expect(t, c, s, true, "a", false, time.Second)
			expect(t, c, s, true, "a", false, 0)
			s.set(nil, "a", "b")
			time.Sleep(8 * time.Hour)
			// Several runs at once start one refresh.
			expect(t, c, s, true, "a", true, 0)
			expect(t, c, s, true, "a", true, 0)
			time.Sleep(2 * time.Second)
			expect(t, c, s, true, "a,b", false, 0)
			if n := s.count(); n != 2 {
				t.Fatalf("loaded %d times, want 2", n)
			}
		})
	})

	t.Run("a screen waits for a new list", func(t *testing.T) {
		synctest.Test(t, func(t *testing.T) {
			c, s := &catalogCache{}, &slowLists{models: []string{"a"}}
			expect(t, c, s, false, "a", false, time.Second)
			s.set(nil, "b")
			time.Sleep(ttl)
			expect(t, c, s, false, "b", false, time.Second)
			expect(t, c, s, true, "b", false, 0)
		})
	})

	t.Run("a list past a day is not used", func(t *testing.T) {
		synctest.Test(t, func(t *testing.T) {
			c, s := &catalogCache{}, &slowLists{models: []string{"a"}}
			expect(t, c, s, true, "a", false, time.Second)
			s.set(nil, "b")
			time.Sleep(maxHeldListAge)
			expect(t, c, s, true, "b", false, time.Second)
		})
	})

	t.Run("a provider that stopped answering is noticed by the next run", func(t *testing.T) {
		synctest.Test(t, func(t *testing.T) {
			c, s := &catalogCache{}, &slowLists{models: []string{"a"}}
			expect(t, c, s, true, "a", false, time.Second)
			down := errors.New("down")
			s.set(down)
			time.Sleep(time.Hour)
			expect(t, c, s, true, "a", true, 0)
			time.Sleep(2 * time.Second)
			if _, _, _, err := ask(c, s, true); !errors.Is(err, down) {
				t.Fatalf("err = %v, want the provider's failure", err)
			}
			s.set(nil, "a")
			expect(t, c, s, true, "a", false, time.Second)
		})
	})

	t.Run("a refresh outlives the run that started it", func(t *testing.T) {
		synctest.Test(t, func(t *testing.T) {
			c, s := &catalogCache{}, &slowLists{models: []string{"a"}}
			expect(t, c, s, true, "a", false, time.Second)
			s.set(nil, "b")
			time.Sleep(time.Hour)
			ctx, cancel := context.WithCancel(context.Background())
			if _, _, err := c.list(ctx, "k", ttl, true, s.load); err != nil {
				t.Fatal(err)
			}
			cancel()
			time.Sleep(2 * time.Second)
			expect(t, c, s, true, "b", false, 0)
		})
	})
}

// A run uses the NeoRouter list in memory; the settings screens and a run that
// misses its model ask NeoRouter.
func TestRunsDoNotWaitForNeoRouterModels(t *testing.T) {
	var mu sync.Mutex
	models, requests := []string{"auto"}, 0
	hold := make(chan struct{})
	close(hold)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		requests++
		wait, ids := hold, slices.Clone(models)
		mu.Unlock()
		<-wait
		var rows []string
		for _, id := range ids {
			rows = append(rows, fmt.Sprintf(`{"id":%q,"priceTier":"cheap"}`, id))
		}
		fmt.Fprintf(w, `{"data":[%s]}`, strings.Join(rows, ","))
	}))
	defer srv.Close()
	nr := neorouterapi.New(neorouterapi.Config{HTTPClient: srv.Client(), Env: envAdapter{getenv: func(k string) string {
		return map[string]string{"NEOROUTER_BASE_URL": srv.URL, "NEOROUTER_API_KEY": "key"}[k]
	}}})
	defer nr.Close()
	catalog := settingsCatalogAdapter{store: &settings.Store{}, nr: nr, serverOnly: true, cache: &catalogCache{}}
	runs := agentModels{catalog: catalog}
	ctx := context.Background()
	ids := func(fresh bool) ([]string, bool) {
		t.Helper()
		list, stale, err := runs.Catalog(ctx, 1, "main", fresh)
		if err != nil {
			t.Fatal(err)
		}
		var out []string
		for _, m := range list {
			if m.Provider == "neorouter" {
				if m.PriceTier != "cheap" {
					t.Fatalf("%s has price tier %q", m.ID, m.PriceTier)
				}
				out = append(out, m.ModelID)
			}
		}
		return out, stale
	}
	if got, stale := ids(false); !slices.Equal(got, []string{"auto"}) || stale {
		t.Fatalf("first run got %v stale=%v", got, stale)
	}

	// NeoRouter stalls: a run still gets its list.
	stalled := make(chan struct{})
	mu.Lock()
	hold, models = stalled, []string{"auto", "new"}
	mu.Unlock()
	if got, stale := ids(false); !slices.Equal(got, []string{"auto"}) || !stale {
		t.Fatalf("run during the stall got %v stale=%v", got, stale)
	}
	close(stalled)

	if got, stale := ids(true); !slices.Equal(got, []string{"auto", "new"}) || stale {
		t.Fatalf("fresh list is %v stale=%v", got, stale)
	}
	mu.Lock()
	models = []string{"auto", "newer"}
	before := requests
	mu.Unlock()
	rows, _, _ := catalog.listModels(ctx, 1, "main")
	if !slices.ContainsFunc(rows, func(r map[string]any) bool { return r["id"] == "neorouter::newer" }) {
		t.Fatal("the settings screen shows an old NeoRouter list")
	}
	mu.Lock()
	defer mu.Unlock()
	if requests <= before {
		t.Fatal("the settings screen did not ask NeoRouter")
	}
}
