package canvas

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"hash/maphash"
	"io"
	"log/slog"
	"net/http"
	"regexp"
	"slices"
	"strings"
	"sync"

	"github.com/NeoLabs-Systems/neoagent/internal/canvas/parallel"
	"github.com/NeoLabs-Systems/neolabs-go/apperr"
)

const (
	maxFiles     = 40
	maxFileBytes = 1 << 20 // of all files together
	maxTitle     = 120
)

var fileName = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9_-]*(\.[A-Za-z0-9_-]+)+$`)

// changedEvent is told to the user's apps when a canvas was made, changed or removed.
const changedEvent = "canvas:changed"

// Config is what a Service works with.
type Config struct {
	Store   *Store
	Modules []Module
	// Keep stores a file for the user and returns the path other tools take.
	Keep func(ctx context.Context, userID int64, f File) (string, error)
	// Open reads a file that Keep stored.
	Open func(ctx context.Context, userID int64, path string) (io.ReadSeekCloser, error)
	// Emit tells the user's apps about something; nil tells nobody.
	Emit func(userID int64, event string, payload any)
	// Working says whether a run is still going on; nil takes that for granted.
	Working func(runID string) bool
}

// Service changes, builds and shows canvases.
type Service struct {
	cfg     Config
	builds  *builds
	renders *renders
	watch   watchers
	drafts  drafts
	seed    maphash.Seed
	changes [32]sync.Mutex // one change at a time per canvas
}

// New creates a service.
func New(cfg Config) *Service {
	return &Service{cfg: cfg, builds: newBuilds(), renders: newRenders(), drafts: drafts{open: map[string]*draft{}}, seed: maphash.MakeSeed()}
}

// Kinds describes the modules there are.
func (s *Service) Kinds() []Info {
	out := make([]Info, len(s.cfg.Modules))
	for i, m := range s.cfg.Modules {
		out[i] = m.Info()
	}
	return out
}

// guarded turns a panic of a module into an error: a source it cannot cope with fails
// this one request, not the server.
func guarded[T any](work func() (T, error)) (out T, err error) {
	defer func() {
		if broke := parallel.Caught(recover()); broke != nil {
			slog.Error("a canvas module broke off", "panic", broke.Value, "stack", string(broke.Stack))
			err = fmt.Errorf("the canvas broke off, which is a mistake in the program and not in the source: %v", broke.Value)
		}
	}()
	return work()
}

func (s *Service) module(kind string) (Module, error) {
	for _, m := range s.cfg.Modules {
		if m.Info().Kind == kind {
			return m, nil
		}
	}
	return nil, apperr.New(http.StatusBadRequest, fmt.Sprintf("There is no canvas of kind %q.", kind), "CANVAS_KIND")
}

// List returns a user's canvases, the last changed first.
func (s *Service) List(ctx context.Context, userID int64, f Filter) ([]Canvas, error) {
	return s.cfg.Store.list(ctx, userID, f)
}

// Create starts an empty canvas.
func (s *Service) Create(ctx context.Context, owner Owner, kind, title string) (Canvas, error) {
	if _, err := s.module(kind); err != nil {
		return Canvas{}, err
	}
	c, err := s.cfg.Store.create(ctx, owner, kind, cleanTitle(title))
	if err == nil {
		s.changed(c)
	}
	return c, err
}

// Remove deletes a canvas with all its versions.
func (s *Service) Remove(ctx context.Context, userID int64, id string) error {
	c, err := s.cfg.Store.get(ctx, userID, id)
	if err != nil {
		return err
	}
	if err := s.cfg.Store.remove(ctx, id); err != nil {
		return err
	}
	s.watch.tell(id)
	s.emit(c, map[string]any{"id": id, "removed": true})
	return nil
}

// State is a canvas at one of its versions, built.
type State struct {
	Canvas   Canvas
	Version  Version
	Versions []Version
	// Key names the build for Asset. Result is nil when there is no version yet
	// or this one does not build.
	Key    string
	Result *Result
}

// Open loads a canvas and builds a version of it; 0 is the newest one.
func (s *Service) Open(ctx context.Context, userID int64, id string, number int) (*State, error) {
	c, err := s.cfg.Store.get(ctx, userID, id)
	if err != nil {
		return nil, err
	}
	return s.open(ctx, c, number)
}

// OpenShown is Open for people: while the newest version does not build, they
// see the one before that does.
func (s *Service) OpenShown(ctx context.Context, userID int64, id string) (*State, error) {
	state, err := s.Open(ctx, userID, id, 0)
	if err != nil || state.Version.Problem == "" {
		return state, err
	}
	for _, v := range state.Versions {
		if v.Problem == "" {
			return s.open(ctx, state.Canvas, v.Number)
		}
	}
	return state, nil
}

func (s *Service) open(ctx context.Context, c Canvas, number int) (*State, error) {
	state := &State{Canvas: c}
	if c.Version == 0 {
		return state, nil
	}
	if number == 0 {
		number = c.Version
	}
	var err error
	if state.Version, err = s.cfg.Store.version(ctx, c.ID, number); err != nil {
		return nil, err
	}
	if state.Versions, err = s.cfg.Store.versions(ctx, c.ID); err != nil {
		return nil, err
	}
	if state.Version.Problem != "" {
		return state, nil
	}
	state.Key, state.Result, err = s.build(ctx, c, state.Version.Files, state.Version.Values)
	var mistake *SourceError
	if errors.As(err, &mistake) { // it built once, with an older module
		state.Version.Problem = mistake.Error()
		return state, nil
	}
	return state, err
}

func (s *Service) source(c Canvas, files Files, values Values) Source {
	return Source{UserID: c.UserID, Files: files, Values: values}
}

func (s *Service) build(ctx context.Context, c Canvas, files Files, values Values) (string, *Result, error) {
	m, err := s.module(c.Kind)
	if err != nil {
		return "", nil, err
	}
	src := s.source(c, files, values)
	key, err := buildKey(src)
	if err != nil {
		return "", nil, err
	}
	result, err := s.builds.get(ctx, c.ID+":"+key, func(ctx context.Context) (*Result, error) { return m.Build(ctx, src) })
	return key, result, err
}

// Preview builds the shown version with other control settings, and keeps
// nothing.
func (s *Service) Preview(ctx context.Context, userID int64, id string, number int, values Values) (string, *Result, error) {
	c, err := s.cfg.Store.get(ctx, userID, id)
	if err != nil {
		return "", nil, err
	}
	v, err := s.cfg.Store.version(ctx, id, number)
	if err != nil {
		return "", nil, err
	}
	return s.build(ctx, c, v.Files, merge(v.Values, values))
}

// Asset returns a file of a build the viewer was told about.
func (s *Service) Asset(ctx context.Context, userID int64, id, key, name string) (Asset, error) {
	gone := apperr.New(http.StatusGone, "This build is no longer in memory.", "CANVAS_BUILD_GONE")
	c, err := s.cfg.Store.get(ctx, userID, id)
	if err != nil {
		return Asset{}, err
	}
	result, ok := s.builds.find(c.ID + ":" + key)
	if !ok {
		result, ok = s.findDraft(c.ID, key)
	}
	if !ok {
		return Asset{}, gone
	}
	asset, ok := result.Assets[name]
	if !ok {
		return Asset{}, gone
	}
	return asset, nil
}

// Picture draws an opened canvas.
func (s *Service) Picture(ctx context.Context, state *State, view json.RawMessage) (*Picture, error) {
	m, err := s.module(state.Canvas.Kind)
	if err != nil {
		return nil, err
	}
	return guarded(func() (*Picture, error) {
		return m.Picture(ctx, s.source(state.Canvas, state.Version.Files, state.Version.Values), state.Result, view)
	})
}

// File is an exported canvas.
type File struct {
	Name, ContentType string
	Content           []byte
	// Picture shows the agent what is in it, as a PNG. Often there is none.
	Picture []byte
	// Internal says that the user did not ask for it, such as a picture for the
	// agent to look at.
	Internal bool
	// Path is where it is kept, as Keep returned it, and empty until then.
	Path string
}

// keep stores a file for the user, once.
func (s *Service) keep(ctx context.Context, userID int64, f *File) (err error) {
	if f.Path == "" {
		f.Path, err = s.cfg.Keep(ctx, userID, *f)
	}
	return err
}

// Export makes a file of an opened canvas in one of the formats of its module. One that
// is rendered is also kept for the user, and its page offers to open it.
func (s *Service) Export(ctx context.Context, state *State, req ExportRequest) (*File, error) {
	format, _, err := s.format(state, req.Format)
	if err != nil {
		return nil, err
	}
	if format.Rendered {
		return s.renderAlong(ctx, state, req)
	}
	return s.export(ctx, state, req)
}

// format finds a format of a canvas that has something to save.
func (s *Service) format(state *State, name string) (Export, Module, error) {
	m, err := s.module(state.Canvas.Kind)
	if err != nil {
		return Export{}, nil, err
	}
	exports := m.Info().Exports
	at := slices.IndexFunc(exports, func(e Export) bool { return e.Format == name })
	if at < 0 {
		var known []string
		for _, e := range exports {
			known = append(known, e.Format)
		}
		return Export{}, nil, apperr.New(http.StatusBadRequest, fmt.Sprintf("Unknown format %q. There are: %s.", name, strings.Join(known, ", ")), "CANVAS_FORMAT")
	}
	if state.Result == nil {
		return Export{}, nil, apperr.New(http.StatusConflict, "There is nothing to save yet: the canvas has no version that builds.", "CANVAS_EMPTY")
	}
	return exports[at], m, nil
}

func (s *Service) export(ctx context.Context, state *State, req ExportRequest) (*File, error) {
	format, m, err := s.format(state, req.Format)
	if err != nil {
		return nil, err
	}
	made, err := guarded(func() (*Output, error) {
		return m.Export(ctx, s.source(state.Canvas, state.Version.Files, state.Version.Values), state.Result, req)
	})
	if err != nil {
		return nil, err
	}
	name := state.Canvas.Title
	if req.Part != "" {
		name += " " + req.Part
	}
	return &File{Name: slug(name) + "." + req.Format, ContentType: format.ContentType, Content: made.Content, Picture: made.Picture}, nil
}

// summary is a canvas as the user's apps know it. Runs lets them show it with
// the messages it came up in.
type summary struct {
	Canvas
	Runs []string `json:"runs,omitempty"`
}

func summarize(c Canvas) summary { return summary{Canvas: c, Runs: c.runs} }

// changed tells everyone who shows this canvas.
func (s *Service) changed(c Canvas) {
	s.watch.tell(c.ID)
	s.emit(c, summarize(c))
}

// WorkedOn records that an agent takes up a canvas in a run.
func (s *Service) WorkedOn(ctx context.Context, c Canvas, runID string) error {
	if runID == "" || slices.Contains(c.runs, runID) {
		return nil
	}
	if err := s.cfg.Store.workedOn(ctx, c.ID, runID); err != nil {
		return err
	}
	c.runs = append(c.runs, runID)
	s.changed(c)
	return nil
}

func (s *Service) emit(c Canvas, payload any) {
	if s.cfg.Emit != nil {
		s.cfg.Emit(c.UserID, changedEvent, payload)
	}
}

func cleanTitle(title string) string {
	title = strings.Join(strings.Fields(title), " ")
	if title == "" {
		return "Untitled"
	}
	if r := []rune(title); len(r) > maxTitle {
		return string(r[:maxTitle])
	}
	return title
}

var notInNames = regexp.MustCompile(`[^\p{L}\p{N}]+`)

// slug makes a file name from a title.
func slug(title string) string {
	if out := strings.Trim(notInNames.ReplaceAllString(strings.ToLower(title), "-"), "-"); out != "" {
		return out
	}
	return "canvas"
}
