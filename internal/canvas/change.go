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
	"slices"
	"strings"

	"github.com/NeoLabs-Systems/neoagent/internal/workspace"
	"github.com/NeoLabs-Systems/neolabs-go/apperr"
)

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
	m, err := s.module(c.Kind)
	if err != nil {
		return nil, err
	}
	head, err := s.head(ctx, c)
	if err != nil {
		return nil, err
	}
	next, err := s.apply(ctx, m, c, head, change)
	if err != nil {
		return nil, err
	}
	if adopter, ok := m.(Adopter); ok && len(change.Files)+len(change.Edits) > 0 {
		next.Files = adopter.Adopt(ctx, c.UserID, next.Files)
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
	if author == ByAgent {
		s.settle(c.ID, true)
	}
	s.changed(c)
	return &State{Canvas: c, Version: next, Versions: versions, Key: key, Result: result}, nil
}

// head is the newest version, or an empty one.
func (s *Service) head(ctx context.Context, c Canvas) (Version, error) {
	if c.Version == 0 {
		return Version{Files: Files{}, Values: Values{}}, nil
	}
	return s.cfg.Store.version(ctx, c.ID, c.Version)
}

// apply works out the sources a change leads to.
func (s *Service) apply(ctx context.Context, m Module, c Canvas, head Version, change Change) (Version, error) {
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
	if len(change.Hand) > 0 {
		editor, ok := m.(HandEditor)
		if !ok {
			return next, apperr.New(http.StatusBadRequest, "This canvas cannot be edited by hand.", "CANVAS_HAND_EDIT")
		}
		var err error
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
