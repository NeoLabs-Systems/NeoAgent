package ai

import (
	"sync"
	"time"
)

// A model writes a few characters at a time, and every update carries the whole
// text so far, so that an app can join in the middle. Passing each one on would
// cost the square of the answer's length: 50 MB per device for 20,000 characters.
const (
	liveTextEvery = 100 * time.Millisecond
	// A long text is shown less often, so that no answer takes more than this.
	liveTextBytesPerSecond = 64 << 10
)

// liveText shows the text of one model call while it is written. What came
// since the last time is shown together, and at the latest when flush returns;
// nothing is shown after that.
type liveText struct {
	show func(text string)

	mu   sync.Mutex
	text string
	next time.Time
	// pending is set while there is text that was not shown.
	pending *time.Timer
}

// update takes the whole text so far.
func (l *liveText) update(text string) {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.text = text
	if l.pending == nil {
		l.pending = time.AfterFunc(time.Until(l.next), l.flush)
	}
}

func (l *liveText) flush() {
	l.mu.Lock()
	defer l.mu.Unlock()
	if l.pending == nil {
		return
	}
	l.pending.Stop()
	l.pending = nil
	l.show(l.text)
	l.next = time.Now().Add(max(liveTextEvery, time.Duration(len(l.text))*time.Second/liveTextBytesPerSecond))
}
