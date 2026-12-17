package messaging

import (
	"slices"
	"strings"
	"sync"
	"time"
	"unicode"
)

// DefaultDedupeWindow is how long a sent message blocks the same message from
// being sent again by the same run.
const DefaultDedupeWindow = 60 * time.Second

// OutboundDeduper is a last safeguard against a run sending the very same
// message to the same chat twice, as a retry loop would. It is not what
// decides whether a reply is owed: the run ledger and the run's delivery
// state do that. It only matches exact repeats (after normalizing case,
// punctuation and spacing), so a correction, a changed number or a negation
// in any language always goes out.
type OutboundDeduper struct {
	mu        sync.Mutex
	window    time.Duration
	now       func() time.Time
	history   map[string][]*dedupeEntry
	nextSweep time.Time
}

type dedupeEntry struct {
	text string
	at   time.Time
}

// NewOutboundDeduper creates an OutboundDeduper with the given window and clock.
func NewOutboundDeduper(window time.Duration, now func() time.Time) *OutboundDeduper {
	if window <= 0 {
		window = DefaultDedupeWindow
	}
	if now == nil {
		now = time.Now
	}
	return &OutboundDeduper{window: window, now: now, history: map[string][]*dedupeEntry{}}
}

// Claim reserves content for key in one step, so two concurrent sends of the
// same message cannot both pass. It returns false with a reason when the same
// message was claimed within the window. Otherwise the caller must call
// release once the send is over: release(false) gives the claim back so a
// send that did not go out can be retried.
func (d *OutboundDeduper) Claim(key, content string) (bool, string, func(sent bool)) {
	noop := func(bool) {}
	if d == nil || strings.TrimSpace(content) == "" {
		return true, "", noop
	}
	normalized := normalizeForDedupe(content)
	now := d.now()
	d.mu.Lock()
	defer d.mu.Unlock()
	// One-off keys almost never appear again, so their entries cannot rely
	// on another claim for the same key to expire. Sweep at most once per
	// window instead of starting a dedicated goroutine for the manager.
	if !now.Before(d.nextSweep) {
		for oldKey := range d.history {
			d.pruneLocked(oldKey, now)
		}
		d.nextSweep = now.Add(d.window)
	}
	entries := d.pruneLocked(key, now)
	for _, e := range entries {
		if e.text == normalized {
			return false, "exact_duplicate", noop
		}
	}
	if len(entries) >= 16 {
		clear(entries[:len(entries)-15])
		entries = entries[len(entries)-15:]
	}
	entry := &dedupeEntry{text: normalized, at: now}
	d.history[key] = append(entries, entry)
	return true, "", func(sent bool) {
		if sent {
			return
		}
		d.mu.Lock()
		defer d.mu.Unlock()
		d.storeLocked(key, slices.DeleteFunc(d.history[key], func(e *dedupeEntry) bool {
			return e == entry
		}))
	}
}

func (d *OutboundDeduper) pruneLocked(key string, now time.Time) []*dedupeEntry {
	cutoff := now.Add(-d.window)
	kept := slices.DeleteFunc(d.history[key], func(e *dedupeEntry) bool {
		return e.at.Before(cutoff)
	})
	d.storeLocked(key, kept)
	return kept
}

func (d *OutboundDeduper) storeLocked(key string, entries []*dedupeEntry) {
	if len(entries) == 0 {
		delete(d.history, key)
		return
	}
	d.history[key] = entries
}

// MatchDuplicate reports whether two messages are the same message: equal
// once case, punctuation and spacing are set aside. Anything else, however
// similar, is a different message.
func MatchDuplicate(prior, candidate string) (bool, string) {
	a, b := normalizeForDedupe(prior), normalizeForDedupe(candidate)
	if a == "" || a != b {
		return false, ""
	}
	return true, "exact_duplicate"
}

func normalizeForDedupe(s string) string {
	var b strings.Builder
	b.Grow(len(s))
	lastSpace := true
	for _, r := range strings.ToLower(s) {
		if unicode.IsLetter(r) || unicode.IsDigit(r) {
			b.WriteRune(r)
			lastSpace = false
		} else if !lastSpace {
			b.WriteByte(' ')
			lastSpace = true
		}
	}
	return strings.TrimSpace(b.String())
}
