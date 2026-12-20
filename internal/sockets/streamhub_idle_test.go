package sockets

import (
	"log/slog"
	"testing"
)

func TestAutomaticStopChecksTheActiveStreamAndSubscribers(t *testing.T) {
	const userID, platform, device = 1, "desktop", "fixture"
	key := streamKey(userID, platform, device)
	for _, tc := range []struct {
		name    string
		prepare func(*testing.T, *StreamHub)
	}{
		{"replacement started", func(t *testing.T, h *StreamHub) {
			h.MarkStarted(userID, device, platform, 20, 90, func(reason string) error {
				t.Errorf("replacement was stopped: %s", reason)
				return nil
			})
		}},
		{"viewer arrived", func(_ *testing.T, h *StreamHub) {
			h.Subscribe(userID, device, platform, "viewer")
		}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			hub := NewStreamHub(nil, 0, slog.Default())
			hub.MarkStarted(userID, device, platform, 10, 70, func(reason string) error {
				t.Errorf("active stream was stopped: %s", reason)
				return nil
			})
			original := hub.active[key]
			tc.prepare(t, hub)
			// Run the already queued callback after the stream has changed.
			if hub.stopUnwatched(key, original, "no_subscribers_initial") {
				t.Error("an obsolete automatic stop still acted")
			}
			if !hub.Status(userID, platform, device).Streaming {
				t.Error("the current stream is not active")
			}
		})
	}
}

func TestAutomaticStopRetiresAnUnwatchedStreamOnce(t *testing.T) {
	const userID, platform, device = 1, "desktop", "fixture"
	const reason = "no_subscribers_initial"
	hub := NewStreamHub(nil, 0, slog.Default())
	var calls []string
	hub.MarkStarted(userID, device, platform, 10, 70, func(why string) error {
		calls = append(calls, why)
		return nil
	})
	key := streamKey(userID, platform, device)
	stream := hub.active[key]
	if hub.stopUnwatched(key, nil, reason) {
		t.Fatal("an automatic stop must identify the observed stream")
	}
	if !hub.stopUnwatched(key, stream, reason) || hub.stopUnwatched(key, stream, reason) {
		t.Fatal("automatic stop must retire an unwatched stream exactly once")
	}
	if len(calls) != 1 || calls[0] != reason || hub.Status(userID, platform, device).Streaming {
		t.Fatalf("wrong final state: %v", calls)
	}
}
