package handlers

import (
	"fmt"
	"strings"
	"sync"
	"time"
)

// A computer has one browser window, one mouse and one phone screen, whichever
// chats of the user are at work. Two runs driving the same one would click into
// each other's pages, so the first keeps it until it ends or leaves it alone
// for screenIdle.
const screenIdle = 2 * time.Minute

type screen struct {
	userID       int64
	device, kind string
}

type screenHold struct {
	run  string
	used time.Time
}

type screens struct {
	mu   sync.Mutex
	held map[screen]screenHold
}

// screenOf is what a tool drives: "browser", "desktop", "android" or nothing.
func screenOf(tool string) string {
	kind, _, _ := strings.Cut(tool, "_")
	switch kind {
	case "browser", "desktop", "android":
		return kind
	}
	return ""
}

// take gives the screen a tool drives to the run, or says who is in the way.
// A run and its sub-agents count as one.
func (s *screens) take(run *Run, tool string, now time.Time) (refusal string) {
	kind, owner := screenOf(tool), run.RunID
	if run.ScreenRun != "" {
		owner = run.ScreenRun
	}
	if kind == "" || owner == "" {
		return ""
	}
	at := screen{run.UserID, run.DeviceTarget, kind}
	s.mu.Lock()
	defer s.mu.Unlock()
	if hold, ok := s.held[at]; ok && hold.run != owner && now.Sub(hold.used) < screenIdle {
		return fmt.Sprintf("The %s is in use by another task of this user right now, and there is only one. Nothing was done. "+
			"Go on with other work or other tools (web_search and web_extract need no browser), try again later, or tell the user what is waiting.", kind)
	}
	if s.held == nil {
		s.held = map[screen]screenHold{}
	}
	s.held[at] = screenHold{owner, now}
	return ""
}

// release frees what a finished run held.
func (s *screens) release(runID string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	for at, hold := range s.held {
		if hold.run == runID {
			delete(s.held, at)
		}
	}
}
