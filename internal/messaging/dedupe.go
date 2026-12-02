package messaging

import (
	"strings"
	"sync"
	"time"
	"unicode"
)

// DefaultDedupeWindow is the rolling time window in which identical or
// near-identical consecutive outbound messages to the same chat are suppressed.
const DefaultDedupeWindow = 60 * time.Second

// OutboundDeduper suppresses identical or near-identical consecutive messages
// sent to the same chat within a short rolling window.
type OutboundDeduper struct {
	mu      sync.Mutex
	window  time.Duration
	now     func() time.Time
	history map[string][]dedupeEntry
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
	return &OutboundDeduper{
		window:  window,
		now:     now,
		history: map[string][]dedupeEntry{},
	}
}

// Check reports whether content duplicates a recent message sent to chatKey.
func (d *OutboundDeduper) Check(chatKey, content string) (bool, string) {
	if d == nil || strings.TrimSpace(content) == "" {
		return false, ""
	}
	now := d.now()
	d.mu.Lock()
	defer d.mu.Unlock()
	entries := d.pruneLocked(chatKey, now)
	for _, e := range entries {
		if dup, reason := MatchDuplicate(e.text, content); dup {
			return true, reason
		}
	}
	return false, ""
}

// Record stores a successfully sent message for future deduplication checks.
func (d *OutboundDeduper) Record(chatKey, content string) {
	if d == nil || strings.TrimSpace(content) == "" {
		return
	}
	now := d.now()
	d.mu.Lock()
	defer d.mu.Unlock()
	entries := d.pruneLocked(chatKey, now)
	// Cap per-chat history to keep memory bounded.
	if len(entries) >= 16 {
		entries = entries[len(entries)-15:]
	}
	d.history[chatKey] = append(entries, dedupeEntry{text: content, at: now})
}

func (d *OutboundDeduper) pruneLocked(chatKey string, now time.Time) []dedupeEntry {
	entries := d.history[chatKey]
	if len(entries) == 0 {
		return nil
	}
	cutoff := now.Add(-d.window)
	kept := entries[:0]
	for _, e := range entries {
		if !e.at.Before(cutoff) {
			kept = append(kept, e)
		}
	}
	if len(kept) == 0 {
		delete(d.history, chatKey)
		return nil
	}
	d.history[chatKey] = kept
	return kept
}

// MatchDuplicate reports whether two outbound messages cover the same content
// (exact match, partial containment, or high token overlap).
func MatchDuplicate(prior, candidate string) (bool, string) {
	a := normalizeForDedupe(prior)
	b := normalizeForDedupe(candidate)
	if a == "" || b == "" {
		return false, ""
	}
	if a == b {
		return true, "exact_duplicate"
	}
	if hasSubstantiveDiff(a, b) {
		return false, ""
	}
	shorter, longer := a, b
	if len(shorter) > len(longer) {
		shorter, longer = longer, shorter
	}
	// A partial version of the same reply (e.g. shorter bubble is a substring
	// covering at least 55% of the longer bubble).
	if len(shorter) >= 12 && strings.Contains(longer, shorter) && float64(len(shorter))/float64(len(longer)) >= 0.55 {
		return true, "near_duplicate_substring"
	}
	ta := dedupeTokens(a)
	tb := dedupeTokens(b)
	if len(ta) >= 4 && len(tb) >= 4 {
		inter := 0
		for tok := range ta {
			if tb[tok] {
				inter++
			}
		}
		union := len(ta) + len(tb) - inter
		if union > 0 && float64(inter)/float64(union) >= 0.75 {
			return true, "near_duplicate_overlap"
		}
	}
	return false, ""
}

var polarityTokens = map[string]bool{
	"not": true, "no": true, "never": true, "none": true, "without": true,
	"cannot": true, "cant": true, "wont": true, "dont": true, "doesnt": true,
	"didnt": true, "isnt": true, "arent": true, "wasnt": true, "werent": true,
	"hasnt": true, "havent": true, "hadnt": true, "unable": true, "failed": true,
	"failing": true, "broken": true, "blocked": true, "denied": true, "rejected": true,
	"cancelled": true, "canceled": true, "disabled": true, "false": true,
}

func hasSubstantiveDiff(a, b string) bool {
	pa, na := extractPolarityAndNumbers(a)
	pb, nb := extractPolarityAndNumbers(b)
	return !equalStringSets(pa, pb) || !equalStringSets(na, nb)
}

func extractPolarityAndNumbers(normalized string) (polarity, numbers map[string]bool) {
	polarity = map[string]bool{}
	numbers = map[string]bool{}
	for _, tok := range strings.Fields(normalized) {
		if polarityTokens[tok] {
			polarity[tok] = true
		}
		for _, r := range tok {
			if unicode.IsDigit(r) {
				numbers[tok] = true
				break
			}
		}
	}
	return polarity, numbers
}

func equalStringSets(a, b map[string]bool) bool {
	if len(a) != len(b) {
		return false
	}
	for k := range a {
		if !b[k] {
			return false
		}
	}
	return true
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

func dedupeTokens(normalized string) map[string]bool {
	fields := strings.Fields(normalized)
	out := make(map[string]bool, len(fields))
	for _, f := range fields {
		out[f] = true
	}
	return out
}
