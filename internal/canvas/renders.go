package canvas

import (
	"context"
	"crypto/rand"
	"errors"
	"io"
	"log/slog"
	"slices"
	"sync"
	"time"
)

const (
	// renderLimit is how long a render can take once it is its turn.
	renderLimit = 20 * time.Minute
	// problemShown is how long the page can tell why there is none.
	problemShown = 10 * time.Minute
)

// errStopped is why a render ends that somebody stopped.
var errStopped = errors.New("the render was stopped")

// Render is a picture or a film of a canvas, finished or in the making, as the page
// shows it.
type Render struct {
	ID        string `json:"id"`
	Format    string `json:"format"`
	Version   int    `json:"version"`
	CreatedAt string `json:"createdAt"`
	// Done goes from 0 to 1. Ready says that it can be opened, and Problem why there is
	// nothing to open.
	Done    float64 `json:"done"`
	Ready   bool    `json:"ready"`
	Problem string  `json:"problem,omitempty"`
}

// renders are all that are in the making or just failed. They take the processor one
// after the other. The finished ones are in the store.
type renders struct {
	mu    sync.Mutex
	of    map[string][]*rendering // by canvas
	turn  chan struct{}
	watch watchers
}

type rendering struct {
	Render
	stop context.CancelCauseFunc
}

func newRenders() *renders {
	return &renders{of: map[string][]*rendering{}, turn: make(chan struct{}, 1)}
}

// list is what there is of a canvas.
func (r *renders) list(canvas string) []Render {
	r.mu.Lock()
	defer r.mu.Unlock()
	out := make([]Render, len(r.of[canvas]))
	for i, one := range r.of[canvas] {
		out[i] = one.Render
	}
	return out
}

func (r *renders) begin(state *State, format string, stop context.CancelCauseFunc) *rendering {
	canvas := state.Canvas.ID
	one := &rendering{Render: Render{ID: rand.Text(), Format: format, Version: state.Version.Number, CreatedAt: now()}, stop: stop}
	r.mu.Lock()
	r.of[canvas] = append(r.of[canvas], one)
	r.mu.Unlock()
	r.watch.tell(canvas)
	return one
}

// note changes a render and tells the pages.
func (r *renders) note(canvas string, change func()) {
	r.mu.Lock()
	change()
	r.mu.Unlock()
	r.watch.tell(canvas)
}

func (r *renders) forget(canvas string, one *rendering) {
	r.note(canvas, func() {
		r.of[canvas] = slices.DeleteFunc(r.of[canvas], func(other *rendering) bool { return other == one })
		if len(r.of[canvas]) == 0 {
			delete(r.of, canvas)
		}
	})
}

// halt ends a render that is in the making.
func (r *renders) halt(canvas, id string) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	for _, one := range r.of[canvas] {
		if one.ID == id {
			one.stop(errStopped)
			return nil
		}
	}
	return errNoRender
}

// run does the work of a render when it is its turn.
func (r *renders) run(ctx context.Context, canvas string, one *rendering, work func(ctx context.Context, progress func(float64)) (*File, error)) (*File, error) {
	select {
	case r.turn <- struct{}{}:
		defer func() { <-r.turn }()
	case <-ctx.Done():
		return nil, ended(ctx, ctx.Err())
	}
	ctx, cancel := context.WithTimeout(ctx, renderLimit)
	defer cancel()
	var mu sync.Mutex
	shown := 0
	file, err := work(ctx, func(done float64) {
		mu.Lock()
		defer mu.Unlock()
		if percent := int(100 * done); percent > shown {
			shown = percent
			r.note(canvas, func() { one.Done = float64(percent) / 100 })
		}
	})
	return file, ended(ctx, err)
}

// ended puts the end of a render in words that help.
func ended(ctx context.Context, err error) error {
	switch {
	case err == nil:
		return nil
	case errors.Is(context.Cause(ctx), errStopped):
		return &SourceError{Message: "the user stopped this render"}
	case errors.Is(ctx.Err(), context.DeadlineExceeded):
		return &SourceError{Message: "this took too long and was given up: make it smaller, or a film shorter"}
	}
	return err
}

// Renders lists what there is of a canvas: the finished ones, the newest first, and those
// in the making.
func (s *Service) Renders(ctx context.Context, id string) ([]Render, error) {
	finished, err := s.cfg.Store.renders(ctx, id)
	return append(finished, s.renders.list(id)...), err
}

// render makes a file when it is its turn and keeps it with the canvas.
func (s *Service) render(ctx context.Context, state *State, one *rendering, req ExportRequest) (*File, error) {
	return s.renders.run(ctx, state.Canvas.ID, one, func(ctx context.Context, progress func(float64)) (*File, error) {
		req.Progress = progress
		file, err := s.export(ctx, state, req)
		if err != nil {
			return nil, err
		}
		if err := s.keep(ctx, state.Canvas.UserID, file); err != nil {
			return nil, err
		}
		return file, s.cfg.Store.addRender(ctx, state.Canvas.ID, one.Render, file.Path)
	})
}

// renderAlong renders while the caller waits. The pages see it, too.
func (s *Service) renderAlong(ctx context.Context, state *State, req ExportRequest) (*File, error) {
	ctx, stop := context.WithCancelCause(ctx)
	defer stop(nil)
	one := s.renders.begin(state, req.Format, stop)
	defer s.renders.forget(state.Canvas.ID, one)
	return s.render(ctx, state, one, req)
}

// StartRender renders while the page goes on, and returns the id of the render.
func (s *Service) StartRender(ctx context.Context, userID int64, id string, number int, req ExportRequest) (string, error) {
	state, err := s.Open(ctx, userID, id, number)
	if err != nil {
		return "", err
	}
	if _, _, err := s.format(state, req.Format); err != nil {
		return "", err
	}
	ctx, stop := context.WithCancelCause(context.WithoutCancel(ctx))
	one := s.renders.begin(state, req.Format, stop)
	go func() {
		defer stop(nil)
		_, err := s.render(ctx, state, one, req)
		var mistake *SourceError
		switch {
		case err == nil, errors.Is(context.Cause(ctx), errStopped):
			s.renders.forget(id, one)
			return
		case errors.As(err, &mistake):
			s.renders.note(id, func() { one.Problem = mistake.Error() })
		default:
			slog.Error("a canvas could not be rendered", "canvas", id, "format", req.Format, "err", err)
			s.renders.note(id, func() { one.Problem = "That did not work." })
		}
		time.AfterFunc(problemShown, func() { s.renders.forget(id, one) })
	}()
	return one.ID, nil
}

// StopRender ends a render, whoever started it.
func (s *Service) StopRender(ctx context.Context, userID int64, id, render string) error {
	if _, err := s.cfg.Store.get(ctx, userID, id); err != nil {
		return err
	}
	return s.renders.halt(id, render)
}

// Rendered opens the file of a finished render, and says what to call it.
func (s *Service) Rendered(ctx context.Context, userID int64, id, render string) (name string, file io.ReadSeekCloser, err error) {
	c, err := s.cfg.Store.get(ctx, userID, id)
	if err != nil {
		return "", nil, err
	}
	format, path, err := s.cfg.Store.render(ctx, id, render)
	if err != nil {
		return "", nil, err
	}
	file, err = s.cfg.Open(ctx, userID, path)
	return slug(c.Title) + "." + format, file, err
}
