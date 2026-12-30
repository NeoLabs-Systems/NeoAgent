package handlers

import (
	"context"
	"encoding/json"

	"github.com/NeoLabs-Systems/neoagent/internal/ai/dyn"
	"github.com/NeoLabs-Systems/neoagent/internal/canvas"
	"github.com/NeoLabs-Systems/neoagent/internal/workspace"
)

var canvasHandlers = map[string]handler{
	"canvas_open": onCanvas(func(ctx context.Context, c *call, by canvas.Caller) (*canvas.Answer, error) {
		return c.b.d.Canvases.Open(ctx, by, canvas.OpenRequest{ID: dyn.Str(c.args["id"]), Kind: dyn.Str(c.args["kind"]), Title: dyn.Str(c.args["title"])})
	}),
	"canvas_read": onCanvas(func(ctx context.Context, c *call, by canvas.Caller) (*canvas.Answer, error) {
		req := canvas.ReadRequest{ID: dyn.Str(c.args["id"]), Version: jsInt(c.args["version"], 0)}
		for _, name := range dyn.List(c.args["files"]) {
			req.Files = append(req.Files, dyn.Str(name))
		}
		if view := dyn.Obj(c.args["view"]); len(view) > 0 {
			req.View, _ = json.Marshal(view) // it came from JSON
		}
		return c.b.d.Canvases.Read(ctx, by, req)
	}),
	"canvas_edit": onCanvas(func(ctx context.Context, c *call, by canvas.Caller) (*canvas.Answer, error) {
		change, err := canvasChange(c.args)
		if err != nil {
			return nil, err
		}
		return c.b.d.Canvases.Edit(ctx, by, dyn.Str(c.args["id"]), change)
	}),
	"canvas_export": onCanvas(func(ctx context.Context, c *call, by canvas.Caller) (*canvas.Answer, error) {
		return c.b.d.Canvases.Export(ctx, by, dyn.Str(c.args["id"]), canvas.ExportRequest{Format: dyn.Str(c.args["format"]), Part: dyn.Str(c.args["part"])})
	}),
}

func onCanvas(do func(ctx context.Context, c *call, by canvas.Caller) (*canvas.Answer, error)) handler {
	return func(ctx context.Context, c *call) (any, error) {
		if c.b.d.Canvases == nil {
			return errResult("Canvases are unavailable."), nil
		}
		answer, err := do(ctx, c, canvas.Caller{
			Owner: canvas.Owner{UserID: c.run.UserID, AgentID: c.run.AgentID, ConversationID: c.run.ConversationID},
			RunID: c.run.answered(),
			Chat:  c.run.TriggerSource == "messaging",
		})
		if err != nil {
			return failure(ctx, err)
		}
		return answer, nil
	}
}

// canvasChange reads the arguments of canvas_edit.
func canvasChange(args dyn.Map) (canvas.Change, error) {
	change := canvas.Change{
		Title: dyn.Str(args["title"]), Note: dyn.Str(args["note"]), Restore: jsInt(args["restore"], 0),
		Values: canvas.Values(dyn.Obj(args["values"])), Files: map[string]*string{}, Edits: map[string][]workspace.Edit{},
	}
	files := dyn.Obj(args["files"])
	for name, content := range files {
		if content == nil {
			change.Files[name] = nil
			continue
		}
		text := workspace.CoerceText(content)
		change.Files[name] = &text
	}
	for _, edit := range dyn.List(args["edits"]) {
		e := dyn.Obj(edit)
		change.Edits[dyn.Str(e["file"])] = append(change.Edits[dyn.Str(e["file"])],
			workspace.Edit{OldText: e["oldText"], NewText: e["newText"], ReplaceAll: e["replace_all"] == true})
	}
	if len(files) == 0 && len(change.Edits) == 0 && len(change.Values) == 0 && change.Restore == 0 && change.Title == "" {
		return change, errorf("canvas_edit needs something to change: files, edits, values, restore or title.")
	}
	return change, nil
}
