package canvas

import (
	"context"
	"crypto/rand"
	"errors"
	"log/slog"
	"net/http"
	"slices"
	"sync"
	"time"

	"github.com/NeoLabs-Systems/neolabs-go/apperr"
)

const (
	// renderLimit is how long a render can take once it is its turn.
	renderLimit = 20 * time.Minute
	// renderKept is how long the page can fetch a finished one. In the library it stays.
	renderKept = 10 * time.Minute
)

// errStopped is why a render ends that somebody stopped.
var errStopped = errors.New("the render was stopped")

// Render is a picture or a film in the making, as the page shows it.
type Render struct {
	ID     string `json:"id"`
	Format string `json:"format"`
	// Done goes from 0 to 1. Ready says that there is a file, and Problem why there is
	// none.
	Done    float64 `json:"done"`
	Ready   bool    `json:"ready"`
	Problem string  `json:"problem,omitempty"`
}

// renders are all that are in the making or just finished. They take the processor one
// after the other.
type renders struct {
	mu    sync.Mutex
	of    map[string][]*rendering // by canvas
	turn  chan struct{}
	watch watchers
}

type rendering struct {
	Render
	stop context.CancelCauseFunc
	file *File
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

func (r *renders) begin(canvas, format string, stop context.CancelCauseFunc) *rendering {
	one := &rendering{Render: Render{ID: rand.Text(), Format: format}, stop: stop}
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

// find returns what there is of a render at this moment.
func (r *renders) find(canvas, id string) (rendering, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	for _, one := range r.of[canvas] {
		if one.ID == id {
			return *one, nil
		}
	}
	return rendering{}, apperr.New(http.StatusGone, "This render is no longer here. Look for it in the library.", "CANVAS_RENDER_GONE")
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

// StartRender makes a file of a canvas while the page goes on. It is kept for the user,
// and the page can fetch it with Rendered.
func (s *Service) StartRender(ctx context.Context, userID int64, id string, number int, req ExportRequest) (string, error) {
	state, err := s.Open(ctx, userID, id, number)
	if err != nil {
		return "", err
	}
	if _, _, err := s.format(state, req.Format); err != nil {
		return "", err
	}
	ctx, stop := context.WithCancelCause(context.WithoutCancel(ctx))
	one := s.renders.begin(id, req.Format, stop)
	go func() {
		defer stop(nil)
		file, err := s.renders.run(ctx, id, one, func(ctx context.Context, progress func(float64)) (*File, error) {
			req.Progress = progress
			file, err := s.export(ctx, state, req)
			if err == nil {
				_, err = s.cfg.Keep(ctx, userID, *file)
			}
			return file, err
		})
		var mistake *SourceError
		switch {
		case err == nil:
			s.renders.note(id, func() { one.Done, one.Ready, one.file = 1, true, file })
		case errors.Is(context.Cause(ctx), errStopped):
			s.renders.forget(id, one)
			return
		case errors.As(err, &mistake):
			s.renders.note(id, func() { one.Problem = mistake.Error() })
		default:
			slog.Error("a canvas could not be rendered", "canvas", id, "format", req.Format, "err", err)
			s.renders.note(id, func() { one.Problem = "That did not work." })
		}
		time.AfterFunc(renderKept, func() { s.renders.forget(id, one) })
	}()
	return one.ID, nil
}

// Rendered is the file of a finished render.
func (s *Service) Rendered(ctx context.Context, userID int64, id, render string) (*File, error) {
	if _, err := s.cfg.Store.get(ctx, userID, id); err != nil {
		return nil, err
	}
	one, err := s.renders.find(id, render)
	if err == nil && one.file == nil {
		err = apperr.New(http.StatusConflict, "This render is not finished.", "CANVAS_RENDER_UNFINISHED")
	}
	return one.file, err
}

// StopRender ends a render, whoever started it.
func (s *Service) StopRender(ctx context.Context, userID int64, id, render string) error {
	if _, err := s.cfg.Store.get(ctx, userID, id); err != nil {
		return err
	}
	one, err := s.renders.find(id, render)
	if err != nil {
		return err
	}
	one.stop(errStopped)
	return nil
}

// renderAlong renders while the caller waits. The pages see it, too.
func (s *Service) renderAlong(ctx context.Context, state *State, req ExportRequest) (*File, error) {
	ctx, stop := context.WithCancelCause(ctx)
	defer stop(nil)
	id := state.Canvas.ID
	one := s.renders.begin(id, req.Format, stop)
	defer s.renders.forget(id, one)
	return s.renders.run(ctx, id, one, func(ctx context.Context, progress func(float64)) (*File, error) {
		req.Progress = progress
		return s.export(ctx, state, req)
	})
}
