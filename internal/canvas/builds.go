package canvas

import (
	"container/list"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"sync"
)

// keptBuilds is how many results stay in memory: enough for everyone who is
// looking at a canvas right now.
const keptBuilds = 24

// builds remembers results. The same source always gives the same result, so a
// result is found by a digest of its source, and never made twice at once.
type builds struct {
	mu     sync.Mutex
	byKey  map[string]*list.Element
	recent *list.List // of *build, the latest first
}

type build struct {
	key    string
	done   chan struct{}
	result *Result
	err    error
}

func newBuilds() *builds { return &builds{byKey: map[string]*list.Element{}, recent: list.New()} }

// buildKey is a digest of a source.
func buildKey(src Source) (string, error) {
	raw, err := json.Marshal([]any{src.Files, src.Values, src.Draft})
	if err != nil {
		return "", err
	}
	sum := sha256.Sum256(raw)
	return hex.EncodeToString(sum[:]), nil
}

// get returns the result for a key, making it if needed. The work goes on when
// the first caller leaves, since others may be waiting for it.
func (b *builds) get(ctx context.Context, key string, run func(context.Context) (*Result, error)) (*Result, error) {
	b.mu.Lock()
	entry, ok := b.byKey[key]
	if ok {
		b.recent.MoveToFront(entry)
	} else {
		entry = b.recent.PushFront(&build{key: key, done: make(chan struct{})})
		b.byKey[key] = entry
		for b.recent.Len() > keptBuilds {
			b.drop(b.recent.Back())
		}
	}
	b.mu.Unlock()
	made := entry.Value.(*build)
	if !ok {
		go func() {
			made.result, made.err = guarded(func() (*Result, error) { return run(context.WithoutCancel(ctx)) })
			close(made.done)
			if _, mistake := made.err.(*SourceError); made.err != nil && !mistake {
				b.mu.Lock()
				b.drop(entry)
				b.mu.Unlock()
			}
		}()
	}
	select {
	case <-made.done:
		return made.result, made.err
	case <-ctx.Done():
		return nil, ctx.Err()
	}
}

func (b *builds) drop(entry *list.Element) {
	if key := entry.Value.(*build).key; b.byKey[key] == entry {
		delete(b.byKey, key)
		b.recent.Remove(entry)
	}
}

// find returns a finished result that is still remembered.
func (b *builds) find(key string) (*Result, bool) {
	b.mu.Lock()
	entry, ok := b.byKey[key]
	b.mu.Unlock()
	if !ok {
		return nil, false
	}
	made := entry.Value.(*build)
	select {
	case <-made.done:
		return made.result, made.err == nil
	default:
		return nil, false
	}
}
