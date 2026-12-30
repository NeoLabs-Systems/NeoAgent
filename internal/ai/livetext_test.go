package ai

import (
	"context"
	"iter"
	"slices"
	"strings"
	"testing"
	"testing/synctest"
	"time"

	"github.com/NeoLabs-Systems/neolabs-go/llm"
)

// slowWriter streams chunks with a pause after each.
type slowWriter struct {
	fakeProvider
	chunks []string
	pause  time.Duration
	// tail is how long the call goes on after its last text, as it does while
	// a tool's arguments are written.
	tail time.Duration
}

func (p *slowWriter) Stream(context.Context, []llm.Message, []llm.Tool, llm.Options) iter.Seq2[llm.Event, error] {
	return func(yield func(llm.Event, error) bool) {
		for _, chunk := range p.chunks {
			if !yield(llm.Event{Type: llm.EventContent, Content: chunk}, nil) {
				return
			}
			time.Sleep(p.pause)
		}
		time.Sleep(p.tail)
		yield(llm.Event{Type: llm.EventDone, Content: strings.Join(p.chunks, "")}, nil)
	}
}

type shownText struct {
	recordingJournal
	started time.Time
	texts   []string
	at      []time.Duration
}

func (j *shownText) Stream(text string, _ int) {
	j.texts, j.at = append(j.texts, text), append(j.at, time.Since(j.started))
}

func streamedTurn(t *testing.T, provider *slowWriter) *shownText {
	t.Helper()
	r := newRig(t, nil, nil)
	journal := &shownText{started: time.Now()}
	provider.window = 128000
	r.session.Model.Provider, r.session.Env.Journal = provider, journal
	turn, err := r.session.callModel(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	if want := strings.Join(provider.chunks, ""); turn.Response.Content != want || journal.texts[len(journal.texts)-1] != want {
		t.Errorf("answer of %d characters, last shown %d, want %d", len(turn.Response.Content), len(journal.texts[len(journal.texts)-1]), len(want))
	}
	return journal
}

func TestALongAnswerIsNotShownForEveryChunk(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		shown := streamedTurn(t, &slowWriter{chunks: slices.Repeat([]string{"word"}, 5000), pause: 5 * time.Millisecond})
		bytes := 0
		for _, text := range shown.texts {
			bytes += len(text)
		}
		// 25 seconds of writing; chunk by chunk it would be 50 MB.
		if limit := 26 * liveTextBytesPerSecond; bytes > limit {
			t.Errorf("showed %d times, %d bytes, want at most %d bytes", len(shown.texts), bytes, limit)
		}
		for i := 1; i < len(shown.at)-1; i++ {
			if gap := shown.at[i] - shown.at[i-1]; gap < liveTextEvery || gap > time.Second/2 {
				t.Fatalf("update %d came %s after the one before", i, gap)
			}
		}
	})
}

func TestTextIsShownWhileTheCallGoesOn(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		shown := streamedTurn(t, &slowWriter{chunks: []string{"Let me ", "look ", "that up."}, pause: time.Millisecond, tail: 30 * time.Second})
		if want := []string{"Let me ", "Let me look that up."}; !slices.Equal(shown.texts, want) {
			t.Errorf("showed %q, want %q", shown.texts, want)
		}
		if shown.at[0] != 0 || shown.at[1] > time.Second {
			t.Errorf("shown after %v", shown.at)
		}
	})
}
