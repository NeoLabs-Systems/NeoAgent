// Package runwatch lets a caller follow the events of one run (its stream,
// tool steps, approvals and end) as they are emitted to the account's apps.
// Protocol bridges that drive a run themselves (A2A, ACP) read it here.
package runwatch

import "sync"

// Event is one emitted event of a watched run.
type Event struct {
	Name    string
	Payload map[string]any
}

// buffer holds events a slow reader has not taken yet; past it, events are
// dropped. The run's own result never depends on a watcher.
const buffer = 512

// Hub fans run events out to watchers.
type Hub struct {
	mu       sync.Mutex
	watchers map[string]map[chan Event]struct{}
}

// Watch delivers runID's events until stop is called.
func (h *Hub) Watch(runID string) (events <-chan Event, stop func()) {
	ch := make(chan Event, buffer)
	h.mu.Lock()
	if h.watchers == nil {
		h.watchers = map[string]map[chan Event]struct{}{}
	}
	if h.watchers[runID] == nil {
		h.watchers[runID] = map[chan Event]struct{}{}
	}
	h.watchers[runID][ch] = struct{}{}
	h.mu.Unlock()
	var once sync.Once
	return ch, func() {
		once.Do(func() {
			h.mu.Lock()
			delete(h.watchers[runID], ch)
			if len(h.watchers[runID]) == 0 {
				delete(h.watchers, runID)
			}
			h.mu.Unlock()
		})
	}
}

// Publish hands an emitted event to the watchers of its run.
func (h *Hub) Publish(event string, payload any) {
	m, ok := payload.(map[string]any)
	if !ok {
		return
	}
	runID, _ := m["runId"].(string)
	if runID == "" {
		return
	}
	h.mu.Lock()
	defer h.mu.Unlock()
	for ch := range h.watchers[runID] {
		select {
		case ch <- Event{Name: event, Payload: m}:
		default:
		}
	}
}
