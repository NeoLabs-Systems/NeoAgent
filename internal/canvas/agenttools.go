package canvas

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"slices"
	"strings"

	"github.com/NeoLabs-Systems/neoagent/internal/workspace"
)

// AgentTools is what an agent does with canvases.
type AgentTools struct{ Service *Service }

// Caller is the run a tool call belongs to.
type Caller struct {
	Owner
	// RunID is the run whose answer the user reads.
	RunID string
	// HelperID is the helper of that run that makes the call, if one does.
	HelperID string
	// Chat is true when the user reads along in a messenger, which shows no
	// canvas.
	Chat bool
}

// Answer is what the agent reads after every call.
type Answer struct {
	ID      string `json:"id,omitempty"`
	Kind    string `json:"kind,omitempty"`
	Title   string `json:"title,omitempty"`
	Version int    `json:"version,omitempty"`
	Success bool   `json:"success"`
	// Error is a mistake to fix, with the place it is at.
	Error  string                 `json:"error,omitempty"`
	Edits  []workspace.EditReport `json:"edits,omitempty"`
	Guide  string                 `json:"guide,omitempty"`
	ByUser []string               `json:"changed_by_user,omitempty"`

	Files    Files          `json:"files,omitempty"`
	Controls map[string]any `json:"controls,omitempty"`
	Facts    any            `json:"facts,omitempty"`
	Findings []Finding      `json:"findings,omitempty"`
	Versions []Version      `json:"versions,omitempty"`
	Picture  string         `json:"picture,omitempty"`
	Path     string         `json:"path,omitempty"`
	Note     string         `json:"note,omitempty"`

	Kinds    []kindOffer `json:"kinds,omitempty"`
	Canvases []Canvas    `json:"canvases,omitempty"`
}

type kindOffer struct {
	Kind string `json:"kind"`
	For  string `json:"for"`
}

// OpenRequest is canvas_open: an existing canvas by id, a new one by kind, or
// neither to see what there is.
type OpenRequest struct{ ID, Kind, Title string }

// Open answers canvas_open.
func (t *AgentTools) Open(ctx context.Context, caller Caller, req OpenRequest) (*Answer, error) {
	if req.ID != "" {
		c, err := t.Service.cfg.Store.get(ctx, caller.UserID, req.ID)
		if err != nil {
			return nil, err
		}
		if err := t.Service.WorkedOn(ctx, c, caller.RunID); err != nil {
			return nil, err
		}
		return t.Read(ctx, caller, ReadRequest{ID: req.ID, Guide: true})
	}
	if req.Kind == "" {
		canvases, err := t.Service.List(ctx, caller.UserID, Filter{AgentID: caller.AgentID})
		return &Answer{Success: true, Kinds: t.offers(), Canvases: canvases}, err
	}
	module, err := t.Service.module(req.Kind)
	if err != nil {
		return &Answer{Error: err.Error(), Kinds: t.offers()}, nil
	}
	c, err := t.Service.Create(ctx, caller.Owner, req.Kind, req.Title)
	if err != nil {
		return nil, err
	}
	if _, err := t.begin(ctx, caller, c.ID); err != nil {
		return nil, err
	}
	info := module.Info()
	return &Answer{Success: true, ID: c.ID, Kind: c.Kind, Title: c.Title, Guide: info.Guide,
		Note: fmt.Sprintf("The canvas is open and empty. Fill it with canvas_edit; the main file is %s. %s", info.Main, seeing(caller))}, nil
}

func (t *AgentTools) offers() []kindOffer {
	var out []kindOffer
	for _, info := range t.Service.Kinds() {
		out = append(out, kindOffer{Kind: info.Kind, For: info.Purpose})
	}
	return out
}

// check is what there is to look at before a result of this kind is done.
func (t *AgentTools) check(kind string) string {
	module, err := t.Service.module(kind)
	if err != nil {
		return ""
	}
	return module.Info().Check
}

// seeing says what the user has in front of them.
func seeing(caller Caller) string {
	if caller.Chat {
		return "The user cannot see the canvas in this chat: when it is ready, save a png with canvas_export and send it with send_message and media_path."
	}
	return "The user sees every version beside the chat as you make it, and can set its controls."
}

// ReadRequest is canvas_read. Files names the files to return, all without any.
type ReadRequest struct {
	ID      string
	Version int
	Files   []string
	View    json.RawMessage
	Guide   bool
}

// Read answers canvas_read.
func (t *AgentTools) Read(ctx context.Context, caller Caller, req ReadRequest) (*Answer, error) {
	state, err := t.Service.Open(ctx, caller.UserID, req.ID, req.Version)
	if err != nil {
		return nil, err
	}
	answer, err := t.describe(ctx, state, req.View)
	if err != nil {
		return nil, err
	}
	if answer.ByUser, err = t.byUser(ctx, state.Canvas); err != nil {
		return nil, err
	}
	answer.Files = maps.Clone(state.Version.Files)
	if len(req.Files) > 0 {
		maps.DeleteFunc(answer.Files, func(name, _ string) bool { return !slices.Contains(req.Files, name) })
	}
	answer.Versions = state.Versions[:min(len(state.Versions), 12)]
	if req.Guide {
		module, err := t.Service.module(state.Canvas.Kind)
		if err != nil {
			return nil, err
		}
		answer.Guide, answer.Note = module.Info().Guide, seeing(caller)
	}
	if req.Version == 0 || req.Version == state.Canvas.Version {
		err = t.Service.cfg.Store.seenByAgent(ctx, req.ID, state.Canvas.Version)
	}
	return answer, err
}

// begin finds a canvas to work on. The user sees from the start that it is worked on.
func (t *AgentTools) begin(ctx context.Context, caller Caller, id string) (Canvas, error) {
	c, err := t.Service.cfg.Store.get(ctx, caller.UserID, id)
	if err != nil {
		return c, err
	}
	t.Service.takeUp(id, caller.RunID, caller.HelperID)
	return c, t.Service.WorkedOn(ctx, c, caller.RunID)
}

// Draft takes the change of a canvas_edit that the agent is still writing. As long as it
// has not said which canvas it means, that is the only one of its run.
func (t *AgentTools) Draft(ctx context.Context, caller Caller, id string, change Change) {
	if id == "" {
		if all, err := t.Service.cfg.Store.ofRun(ctx, caller.UserID, caller.RunID); err == nil && len(all) == 1 {
			id = all[0].ID
		}
	}
	if c, err := t.begin(ctx, caller, id); err == nil {
		t.Service.Draft(c, change)
	}
}

// RunEnded says that nothing more comes from a run.
func (t *AgentTools) RunEnded(runID string) { t.Service.RunEnded(runID) }

// Edit answers canvas_edit.
func (t *AgentTools) Edit(ctx context.Context, caller Caller, id string, change Change) (*Answer, error) {
	c, err := t.begin(ctx, caller, id)
	if err != nil {
		return nil, err
	}
	t.Service.settle(id, false)
	byUser, err := t.byUser(ctx, c)
	if err != nil {
		return nil, err
	}
	state, err := t.Service.Change(ctx, caller.UserID, id, ByAgent, change)
	var mismatch *EditError
	var mistake *SourceError
	switch {
	case errors.As(err, &mismatch):
		return &Answer{ID: id, Version: c.Version, Error: mismatch.Error() + "; nothing was changed", Edits: mismatch.Report, ByUser: byUser}, nil
	case errors.As(err, &mistake):
		return &Answer{ID: id, Version: c.Version, Error: mistake.Error(), ByUser: byUser}, nil
	case err != nil:
		return nil, err
	}
	if err := t.Service.cfg.Store.seenByAgent(ctx, id, state.Canvas.Version); err != nil {
		return nil, err
	}
	answer, err := t.describe(ctx, state, nil)
	if err != nil {
		return nil, err
	}
	answer.ByUser = byUser
	if state.Version.Problem != "" {
		answer.Note = "This version is saved but does not build, so the user still sees the last one that did."
	} else if answer.Note == "" {
		answer.Note = t.check(c.Kind)
	}
	return answer, nil
}

// Export answers canvas_export.
func (t *AgentTools) Export(ctx context.Context, caller Caller, id string, req ExportRequest) (*Answer, error) {
	state, err := t.Service.OpenShown(ctx, caller.UserID, id)
	if err != nil {
		return nil, err
	}
	file, err := t.Service.Export(ctx, state, req)
	var mistake *SourceError
	if errors.As(err, &mistake) {
		return &Answer{ID: id, Error: mistake.Error()}, nil
	}
	if err != nil {
		return nil, err
	}
	answer := &Answer{Success: true, ID: id, Version: state.Version.Number,
		Note: file.Name + " is saved. Send it with send_message and media_path; in the app the user can also save it from the canvas."}
	if answer.Path, err = t.Service.cfg.Keep(ctx, caller.UserID, *file); err != nil {
		return nil, err
	}
	switch {
	case file.Picture == nil:
	case bytes.Equal(file.Picture, file.Content):
		answer.Picture = answer.Path
	default:
		answer.Picture, err = t.look(ctx, state.Canvas, file.Picture)
	}
	return answer, err
}

// look keeps a picture for the agent to look at.
func (t *AgentTools) look(ctx context.Context, c Canvas, png []byte) (string, error) {
	return t.Service.cfg.Keep(ctx, c.UserID, File{Name: slug(c.Title) + ".png", ContentType: "image/png", Content: png, Internal: true})
}

// describe tells the agent how a version came out, with a picture of it.
func (t *AgentTools) describe(ctx context.Context, state *State, view json.RawMessage) (*Answer, error) {
	c := state.Canvas
	answer := &Answer{ID: c.ID, Kind: c.Kind, Title: c.Title, Version: state.Version.Number, Success: true}
	if state.Version.Problem != "" {
		answer.Success, answer.Error = false, state.Version.Problem
		return answer, nil
	}
	if state.Result == nil {
		return answer, nil
	}
	if controls := state.Result.Controls; len(controls) > 0 {
		answer.Controls = map[string]any{}
		for _, control := range controls {
			answer.Controls[control.Name] = control.Value
		}
	}
	answer.Facts, answer.Findings = state.Result.Facts, slices.Clone(state.Result.Findings)
	picture, err := t.Service.Picture(ctx, state, view)
	var mistake *SourceError
	if errors.As(err, &mistake) {
		answer.Note = "The user sees the canvas, but there is no picture of it for you: " + mistake.Error()
		return answer, nil
	}
	if err != nil {
		return nil, err
	}
	answer.Findings = append(answer.Findings, picture.Findings...)
	if picture.Facts != nil {
		answer.Facts = picture.Facts
	}
	answer.Picture, err = t.look(ctx, c, picture.PNG)
	if err == nil && len(view) == 0 {
		err = t.Service.cfg.Store.setPicture(ctx, c.ID, answer.Picture)
	}
	return answer, err
}

// byUser says in words what the user did since the agent last looked.
func (t *AgentTools) byUser(ctx context.Context, c Canvas) ([]string, error) {
	since, err := t.Service.userVersions(ctx, c)
	if err != nil || len(since) == 0 {
		return nil, err
	}
	head, err := t.Service.cfg.Store.version(ctx, c.ID, c.Version)
	if err != nil {
		return nil, err
	}
	before := Version{}
	if c.agentVersion > 0 {
		if before, err = t.Service.cfg.Store.version(ctx, c.ID, c.agentVersion); err != nil {
			return nil, err
		}
	}
	var out []string
	for _, name := range slices.Sorted(maps.Keys(head.Files)) {
		if head.Files[name] != before.Files[name] {
			out = append(out, "file "+name)
		}
	}
	for _, name := range slices.Sorted(maps.Keys(head.Values)) {
		if head.Values[name] != before.Values[name] {
			out = append(out, fmt.Sprintf("control %s = %v", name, head.Values[name]))
		}
	}
	for _, name := range slices.Sorted(maps.Keys(before.Values)) {
		if _, still := head.Values[name]; !still {
			out = append(out, "control "+name+" back to its default")
		}
	}
	for _, v := range since {
		if v.Note != "" {
			out = append(out, strings.TrimSpace("note: "+v.Note))
		}
	}
	return out, nil
}
