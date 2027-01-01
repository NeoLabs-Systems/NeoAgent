package handlers

import (
	"context"
	"encoding/json"

	"github.com/NeoLabs-Systems/neoagent/internal/ai"
	"github.com/NeoLabs-Systems/neoagent/internal/ai/dyn"
	"github.com/NeoLabs-Systems/neoagent/internal/canvas"
	"github.com/NeoLabs-Systems/neoagent/internal/workspace"
	"github.com/NeoLabs-Systems/neolabs-go/llm"
)

var canvasHandlers = map[string]handler{
	"canvas_open": onCanvas(func(ctx context.Context, c *call, by canvas.Caller) (*canvas.Answer, error) {
		return c.b.d.Canvases.Open(ctx, by, canvas.OpenRequest{ID: dyn.Str(c.args["id"]), Kind: dyn.Str(c.args["kind"]), Title: dyn.Str(c.args["title"])})
	}),
	"canvas_read": onCanvas(func(ctx context.Context, c *call, by canvas.Caller) (*canvas.Answer, error) {
		req := canvas.ReadRequest{ID: dyn.Str(c.args["id"]), Version: jsInt(c.args["version"], 0), View: canvasWords(c.args["view"])}
		for _, name := range dyn.List(c.args["files"]) {
			req.Files = append(req.Files, dyn.Str(name))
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
		req := canvas.ExportRequest{Format: dyn.Str(c.args["format"]), Part: dyn.Str(c.args["part"]), Render: canvasWords(c.args["render"])}
		return c.b.d.Canvases.Export(ctx, by, dyn.Str(c.args["id"]), req)
	}),
}

// canvasWords passes on what the guide of a canvas explains, and only its kind understands.
func canvasWords(arg any) json.RawMessage {
	words := dyn.Obj(arg)
	if len(words) == 0 {
		return nil
	}
	raw, _ := json.Marshal(words) // it came from JSON
	return raw
}

func onCanvas(do func(ctx context.Context, c *call, by canvas.Caller) (*canvas.Answer, error)) handler {
	return func(ctx context.Context, c *call) (any, error) {
		if c.b.d.Canvases == nil {
			return errResult("Canvases are unavailable."), nil
		}
		answer, err := do(ctx, c, canvasCaller(c.run))
		if err != nil {
			return failure(ctx, err)
		}
		return answer, nil
	}
}

func canvasCaller(run *Run) canvas.Caller {
	caller := canvas.Caller{
		Owner: canvas.Owner{UserID: run.UserID, AgentID: run.AgentID, ConversationID: run.ConversationID},
		RunID: run.answered(),
		Chat:  run.TriggerSource == "messaging",
	}
	if caller.RunID != run.RunID {
		caller.HelperID = run.RunID
	}
	return caller
}

// Writing shows the edit of a canvas while the model writes it (ai.CallWatcher).
func (b *Backend) Writing(ctx context.Context, s *ai.Session, call llm.ToolCall) {
	if call.Function.Name != "canvas_edit" || b.d.Canvases == nil {
		return
	}
	args, _ := dyn.Partial(call.Function.Arguments)
	if change, err := canvasChange(args); err == nil {
		b.d.Canvases.Draft(ctx, canvasCaller(b.runFor(s)), dyn.Str(args["id"]), change)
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
