package canvas

import "sync"

// watchers wakes everyone who has a canvas open when it changes.
type watchers struct {
	mu   sync.Mutex
	open map[string]map[chan struct{}]bool
}

// add returns a channel that gets a value after every change, and a function
// that ends this.
func (w *watchers) add(id string) (<-chan struct{}, func()) {
	ch := make(chan struct{}, 1) // one is enough: the receiver reads the newest state
	w.mu.Lock()
	defer w.mu.Unlock()
	if w.open == nil {
		w.open = map[string]map[chan struct{}]bool{}
	}
	if w.open[id] == nil {
		w.open[id] = map[chan struct{}]bool{}
	}
	w.open[id][ch] = true
	return ch, func() {
		w.mu.Lock()
		defer w.mu.Unlock()
		if delete(w.open[id], ch); len(w.open[id]) == 0 {
			delete(w.open, id)
		}
	}
}

// any says whether somebody has the canvas open.
func (w *watchers) any(id string) bool {
	w.mu.Lock()
	defer w.mu.Unlock()
	return len(w.open[id]) > 0
}

func (w *watchers) tell(id string) {
	w.mu.Lock()
	defer w.mu.Unlock()
	for ch := range w.open[id] {
		select {
		case ch <- struct{}{}:
		default:
		}
	}
}
