package canvas

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"hash/maphash"
	"maps"
	"net/http"
	"reflect"
	"regexp"
	"slices"
	"strings"
	"sync"

	"github.com/NeoLabs-Systems/neoagent/internal/workspace"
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
	// Emit tells the user's apps about something; nil tells nobody.
	Emit func(userID int64, event string, payload any)
}

// Service changes, builds and shows canvases.
type Service struct {
	cfg     Config
	builds  *builds
	watch   watchers
	seed    maphash.Seed
	changes [32]sync.Mutex // one change at a time per canvas
}

// New creates a service.
func New(cfg Config) *Service {
	return &Service{cfg: cfg, builds: newBuilds(), seed: maphash.MakeSeed()}
}

// Kinds describes the modules there are.
func (s *Service) Kinds() []Info {
	out := make([]Info, len(s.cfg.Modules))
	for i, m := range s.cfg.Modules {
		out[i] = m.Info()
	}
	return out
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
	return m.Picture(ctx, s.source(state.Canvas, state.Version.Files, state.Version.Values), state.Result, view)
}

// File is an exported canvas.
type File struct {
	Name, ContentType string
	Content           []byte
}

// Export saves an opened canvas in one of the formats of its module.
func (s *Service) Export(ctx context.Context, state *State, req ExportRequest) (*File, error) {
	m, err := s.module(state.Canvas.Kind)
	if err != nil {
		return nil, err
	}
	info := m.Info()
	at := slices.IndexFunc(info.Exports, func(e Export) bool { return e.Format == req.Format })
	if at < 0 {
		var known []string
		for _, e := range info.Exports {
			known = append(known, e.Format)
		}
		return nil, apperr.New(http.StatusBadRequest, fmt.Sprintf("Unknown format %q. There are: %s.", req.Format, strings.Join(known, ", ")), "CANVAS_FORMAT")
	}
	if state.Result == nil {
		return nil, apperr.New(http.StatusConflict, "There is nothing to save yet: the canvas has no version that builds.", "CANVAS_EMPTY")
	}
	content, err := m.Export(ctx, s.source(state.Canvas, state.Version.Files, state.Version.Values), state.Result, req)
	if err != nil {
		return nil, err
	}
	name := state.Canvas.Title
	if req.Part != "" {
		name += " " + req.Part
	}
	return &File{Name: slug(name) + "." + req.Format, ContentType: info.Exports[at].ContentType, Content: content}, nil
}

// Change is what someone does to a canvas; empty fields leave things as they
// are.
type Change struct {
	Title string
	Note  string
	// Files replaces whole files; nil removes one.
	Files map[string]*string
	// Edits replaces exact text in files, after Files. The name may be empty
	// when the canvas has only one file.
	Edits map[string][]workspace.Edit
	// Values sets controls; nil sets one back to its default.
	Values Values
	// Hand is a direct edit in the viewer, for modules that take them.
	Hand json.RawMessage
	// Restore goes back to an older version.
	Restore int
}

// Change makes a new version. A version that does not build is kept too, with
// the reason in Version.Problem, so that its author can go on from there.
func (s *Service) Change(ctx context.Context, userID int64, id, author string, change Change) (*State, error) {
	lock := &s.changes[maphash.String(s.seed, id)%uint64(len(s.changes))]
	lock.Lock()
	defer lock.Unlock()
	c, err := s.cfg.Store.get(ctx, userID, id)
	if err != nil {
		return nil, err
	}
	if change.Title != "" && change.Title != c.Title {
		c.Title = cleanTitle(change.Title)
		if err := s.cfg.Store.rename(ctx, c.ID, c.Title); err != nil {
			return nil, err
		}
		s.changed(c)
	}
	head := Version{Files: Files{}, Values: Values{}}
	if c.Version > 0 {
		if head, err = s.cfg.Store.version(ctx, id, c.Version); err != nil {
			return nil, err
		}
	}
	next, err := s.apply(ctx, c, head, change)
	if err != nil {
		return nil, err
	}
	sameFiles := maps.Equal(next.Files, head.Files)
	if sameFiles && reflect.DeepEqual(next.Values, head.Values) {
		return s.open(ctx, c, 0)
	}
	if author == ByAgent && len(change.Files) > 0 {
		if err := s.unseen(ctx, c, change.Files); err != nil {
			return nil, err
		}
	}
	next.Number, next.Author, next.Note, next.CreatedAt = c.Version+1, author, change.Note, now()
	key, result, err := s.build(ctx, c, next.Files, next.Values)
	var mistake *SourceError
	if errors.As(err, &mistake) {
		next.Problem = mistake.Error()
	} else if err != nil {
		return nil, err
	}
	// Someone who tries out a control makes one version, not one per try.
	replaces := 0
	if author == ByUser && sameFiles && head.Author == ByUser && head.Note == change.Note && change.Restore == 0 {
		replaces = head.Number
	}
	if err := s.cfg.Store.add(ctx, c, next, replaces); err != nil {
		return nil, err
	}
	c.Version, c.UpdatedAt = next.Number, next.CreatedAt
	versions, err := s.cfg.Store.versions(ctx, c.ID)
	if err != nil {
		return nil, err
	}
	s.changed(c)
	return &State{Canvas: c, Version: next, Versions: versions, Key: key, Result: result}, nil
}

// apply works out the sources a change leads to.
func (s *Service) apply(ctx context.Context, c Canvas, head Version, change Change) (Version, error) {
	if change.Restore > 0 {
		var err error
		if head, err = s.cfg.Store.version(ctx, c.ID, change.Restore); err != nil {
			return head, err
		}
	}
	next := Version{Files: maps.Clone(head.Files), Values: merge(head.Values, change.Values)}
	for name, content := range change.Files {
		if content == nil {
			delete(next.Files, name)
			continue
		}
		if !fileName.MatchString(name) {
			return next, &SourceError{Message: fmt.Sprintf("%q cannot be a file name: use letters, digits, - and _, and an ending", name)}
		}
		next.Files[name] = *content
	}
	for name, edits := range change.Edits {
		if name == "" && len(next.Files) == 1 {
			for name = range next.Files { // the only one there is
			}
		}
		content, ok := next.Files[name]
		if !ok {
			return next, &SourceError{Message: fmt.Sprintf("there is no file %q to edit. There are: %s", name, strings.Join(slices.Sorted(maps.Keys(next.Files)), ", "))}
		}
		edited := workspace.ApplyEdits(content, edits)
		if !edited.Modified {
			return next, &EditError{File: name, Report: edited.Report}
		}
		next.Files[name] = edited.Content
	}
	m, err := s.module(c.Kind)
	if err != nil {
		return next, err
	}
	if adopter, ok := m.(Adopter); ok && len(change.Files)+len(change.Edits) > 0 {
		next.Files = adopter.Adopt(ctx, c.UserID, next.Files)
	}
	if len(change.Hand) > 0 {
		editor, ok := m.(HandEditor)
		if !ok {
			return next, apperr.New(http.StatusBadRequest, "This canvas cannot be edited by hand.", "CANVAS_HAND_EDIT")
		}
		if next.Files, err = editor.HandEdit(next.Files, change.Hand); err != nil {
			return next, err
		}
	}
	var size int
	for _, content := range next.Files {
		size += len(content)
	}
	if len(next.Files) > maxFiles || size > maxFileBytes {
		return next, &SourceError{Message: fmt.Sprintf("the canvas is too large: at most %d files and %d KB of text together", maxFiles, maxFileBytes>>10)}
	}
	return next, nil
}

// EditError is an edit that did not match its file.
type EditError struct {
	File   string
	Report []workspace.EditReport
}

func (e *EditError) Error() string { return "the edits to " + e.File + " do not match it" }

// unseen refuses to write over files that the user changed without the agent
// knowing.
func (s *Service) unseen(ctx context.Context, c Canvas, files map[string]*string) error {
	since, err := s.userVersions(ctx, c)
	if err != nil || len(since) == 0 || c.agentVersion == 0 {
		return err
	}
	seen, err := s.cfg.Store.version(ctx, c.ID, c.agentVersion)
	if err != nil {
		return err
	}
	head, err := s.cfg.Store.version(ctx, c.ID, c.Version)
	if err != nil {
		return err
	}
	for name := range files {
		if seen.Files[name] != head.Files[name] {
			return &SourceError{
				Message: fmt.Sprintf("the user has changed %s since you last saw it, and writing it anew would undo that", name),
				Hint:    "Look at it with canvas_read first.",
			}
		}
	}
	return nil
}

// userVersions lists what the user did since the agent last looked.
func (s *Service) userVersions(ctx context.Context, c Canvas) ([]Version, error) {
	if c.Version <= c.agentVersion {
		return nil, nil
	}
	all, err := s.cfg.Store.versions(ctx, c.ID)
	return slices.DeleteFunc(all, func(v Version) bool { return v.Number <= c.agentVersion || v.Author != ByUser }), err
}

// changed tells everyone who shows this canvas.
func (s *Service) changed(c Canvas) {
	s.watch.tell(c.ID)
	s.emit(c, map[string]any{"id": c.ID, "kind": c.Kind, "title": c.Title, "version": c.Version,
		"agentId": c.AgentID, "conversationId": c.ConversationID})
}

func (s *Service) emit(c Canvas, payload map[string]any) {
	if s.cfg.Emit != nil {
		s.cfg.Emit(c.UserID, changedEvent, payload)
	}
}

// merge puts new settings over old ones; nil takes one out.
func merge(old, set Values) Values {
	out := maps.Clone(old)
	if out == nil {
		out = Values{}
	}
	for name, value := range set {
		if value == nil {
			delete(out, name)
		} else {
			out[name] = value
		}
	}
	return out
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
