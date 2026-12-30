package canvas

import (
	"context"
	"slices"
	"sync"
)

// keptDrafts is how many drafts of a canvas stay, for pages still loading an older one.
const keptDrafts = 3

// drafts are the canvases that runs are at work on. From when they make or change it until
// those runs end a canvas is unfinished, also between two versions, and shows what is written so
// far. Nothing of this is stored.
type drafts struct {
	mu   sync.Mutex
	open map[string]*draft // by canvas
}

type draft struct {
	runs   []string           // those at work on it
	wanted *sketch            // the newest change that waits to be drawn
	stop   context.CancelFunc // ends the drawing that is going on; nil without one
	drawn  []drawing          // the newest last
	shown  bool               // whether the newest is ahead of the newest version
}

// sketch is a change as far as it is written.
type sketch struct {
	canvas Canvas
	change Change
}

type drawing struct {
	key    string
	result *Result
}

// rest gives up what is not drawn yet.
func (d *draft) rest() {
	d.wanted = nil
	if d.stop != nil {
		d.stop()
	}
}

// takeUp marks a canvas as unfinished until these runs end.
func (s *Service) takeUp(id string, runs ...string) {
	runs = slices.DeleteFunc(runs, func(run string) bool { return run == "" })
	if len(runs) == 0 {
		return
	}
	s.drafts.mu.Lock()
	d, known := s.drafts.open[id]
	if !known {
		d = &draft{}
		s.drafts.open[id] = d
	}
	for _, run := range runs {
		if !slices.Contains(d.runs, run) {
			d.runs = append(d.runs, run)
		}
	}
	s.drafts.mu.Unlock()
	if !known {
		s.watch.tell(id)
	}
	for _, run := range runs {
		if s.cfg.Working != nil && !s.cfg.Working(run) {
			s.RunEnded(run) // before it was entered here
		}
	}
}

// RunEnded says that nothing more comes from a run: what it alone worked on is finished.
func (s *Service) RunEnded(runID string) {
	var done []string
	s.drafts.mu.Lock()
	for id, d := range s.drafts.open {
		at := slices.Index(d.runs, runID)
		if at < 0 {
			continue
		}
		if d.runs = slices.Delete(d.runs, at, at+1); len(d.runs) == 0 {
			d.rest()
			delete(s.drafts.open, id)
			done = append(done, id)
		}
	}
	s.drafts.mu.Unlock()
	for _, id := range done {
		s.watch.tell(id)
	}
}

// Draft shows a change that a run is still writing to those who have the canvas open. It
// returns at once. A draft that does not build is passed over, as the next one may.
func (s *Service) Draft(c Canvas, change Change) {
	if !s.watch.any(c.ID) {
		return
	}
	s.drafts.mu.Lock()
	defer s.drafts.mu.Unlock()
	d := s.drafts.open[c.ID]
	if d == nil {
		return
	}
	d.wanted = &sketch{c, change}
	if d.stop == nil {
		ctx, stop := context.WithCancel(context.Background())
		d.stop = stop
		go s.draw(ctx, d)
	}
}

// draw makes drafts one after the other, always the newest.
func (s *Service) draw(ctx context.Context, d *draft) {
	for {
		s.drafts.mu.Lock()
		next := d.wanted
		d.wanted = nil
		if next == nil {
			d.stop()
			d.stop = nil
			s.drafts.mu.Unlock()
			return
		}
		if ctx.Err() != nil { // that was for the one before
			ctx, d.stop = context.WithCancel(context.Background())
		}
		s.drafts.mu.Unlock()

		key, result, err := s.sketch(ctx, next)

		s.drafts.mu.Lock()
		current := err == nil && ctx.Err() == nil
		if current {
			d.drawn = append(d.drawn[max(0, len(d.drawn)-keptDrafts+1):], drawing{key, result})
			d.shown = true
		}
		s.drafts.mu.Unlock()
		if current {
			s.watch.tell(next.canvas.ID)
		}
	}
}

func (s *Service) sketch(ctx context.Context, next *sketch) (string, *Result, error) {
	m, err := s.module(next.canvas.Kind)
	if err != nil {
		return "", nil, err
	}
	head, err := s.head(ctx, next.canvas)
	if err != nil {
		return "", nil, err
	}
	version, err := s.apply(ctx, m, next.canvas, head, next.change)
	if err != nil {
		return "", nil, err
	}
	src := s.source(next.canvas, version.Files, version.Values)
	src.Draft = true
	key, err := buildKey(src)
	if err != nil {
		return "", nil, err
	}
	result, err := guarded(func() (*Result, error) { return m.Build(ctx, src) })
	return key, result, err
}

// settle ends the drafts of a change that is written now. They stay on show until its
// version is there.
func (s *Service) settle(id string, made bool) {
	s.drafts.mu.Lock()
	defer s.drafts.mu.Unlock()
	if d := s.drafts.open[id]; d != nil {
		d.rest()
		d.shown = d.shown && !made
	}
}

// unfinished says whether a run is still at work on a canvas.
func (s *Service) unfinished(id string) bool {
	s.drafts.mu.Lock()
	defer s.drafts.mu.Unlock()
	return s.drafts.open[id] != nil
}

// OpenLive is OpenShown with the draft in place of the version it will change.
func (s *Service) OpenLive(ctx context.Context, userID int64, id string) (*State, error) {
	state, err := s.OpenShown(ctx, userID, id)
	if err != nil {
		return nil, err
	}
	s.drafts.mu.Lock()
	defer s.drafts.mu.Unlock()
	if d := s.drafts.open[id]; d != nil && d.shown {
		newest := d.drawn[len(d.drawn)-1]
		state.Key, state.Result = newest.key, newest.result
	}
	return state, nil
}

func (s *Service) findDraft(id, key string) (*Result, bool) {
	s.drafts.mu.Lock()
	defer s.drafts.mu.Unlock()
	d := s.drafts.open[id]
	if d == nil {
		return nil, false
	}
	at := slices.IndexFunc(d.drawn, func(one drawing) bool { return one.key == key })
	if at < 0 {
		return nil, false
	}
	return d.drawn[at].result, true
}
