package handlers

import (
	"context"
	"testing"

	"github.com/NeoLabs-Systems/neoagent/internal/ai"
	"github.com/NeoLabs-Systems/neoagent/internal/ai/dyn"
	"github.com/NeoLabs-Systems/neoagent/internal/canvas"
	"github.com/NeoLabs-Systems/neolabs-go/llm"
)

// fakeCanvases keeps what the tools asked for.
type fakeCanvases struct {
	caller canvas.Caller
	read   canvas.ReadRequest
	change canvas.Change
	export canvas.ExportRequest
	draft  canvas.Change
	drafts int
	ended  string
}

func (f *fakeCanvases) Draft(_ context.Context, by canvas.Caller, id string, change canvas.Change) {
	f.caller, f.draft = by, change
	f.drafts++
}

func (f *fakeCanvases) RunEnded(runID string) { f.ended = runID }

func (f *fakeCanvases) Open(_ context.Context, by canvas.Caller, req canvas.OpenRequest) (*canvas.Answer, error) {
	f.caller = by
	return &canvas.Answer{Success: true, Kind: req.Kind, Title: req.Title}, nil
}

func (f *fakeCanvases) Read(_ context.Context, _ canvas.Caller, req canvas.ReadRequest) (*canvas.Answer, error) {
	f.read = req
	return &canvas.Answer{Success: true, Picture: "/p.png"}, nil
}

func (f *fakeCanvases) Edit(_ context.Context, _ canvas.Caller, _ string, change canvas.Change) (*canvas.Answer, error) {
	f.change = change
	return &canvas.Answer{Success: true}, nil
}

func (f *fakeCanvases) Export(_ context.Context, _ canvas.Caller, _ string, req canvas.ExportRequest) (*canvas.Answer, error) {
	f.export = req
	return &canvas.Answer{Success: true, Picture: "/moments.png"}, nil
}

func TestCanvasToolsPassOnWhatTheAgentAsked(t *testing.T) {
	fake := &fakeCanvases{}
	b := New(Deps{Canvases: fake})
	call := func(name string, args dyn.Map) dyn.Map {
		t.Helper()
		out, err := b.Execute(t.Context(), &ai.Session{RunID: "r", UserID: 7, AgentID: "ada", TriggerSource: "messaging"}, ai.Call{Name: name, Arguments: args}, "")
		if err != nil {
			t.Fatal(err)
		}
		return dyn.Obj(out)
	}

	if out := call("canvas_open", dyn.Map{"kind": "cad", "title": "Box"}); out["kind"] != "cad" || out["title"] != "Box" {
		t.Errorf("open answers %v", out)
	}
	if got := (&Run{RunID: "helper", ParentRun: "first"}).answered(); got != "first" {
		t.Errorf("a sub-agent's work belongs to %q", got)
	}
	if fake.caller.UserID != 7 || fake.caller.RunID != "r" || fake.caller.AgentID != "ada" || !fake.caller.Chat {
		t.Errorf("caller = %+v", fake.caller)
	}
	if out := call("canvas_read", dyn.Map{"id": "c", "files": []any{"a.js"}, "view": dyn.Map{"from": "top"}, "version": 3.0}); out["picture"] != "/p.png" {
		t.Errorf("read answers %v", out)
	}
	if string(fake.read.View) != `{"from":"top"}` || fake.read.Version != 3 || len(fake.read.Files) != 1 {
		t.Errorf("read = %+v", fake.read)
	}

	call("canvas_edit", dyn.Map{"id": "c", "files": dyn.Map{"a.js": "1", "old.js": nil}, "values": dyn.Map{"w": nil},
		"edits": []any{dyn.Map{"oldText": "x", "newText": "y"}, dyn.Map{"file": "b.js", "oldText": "x", "newText": "", "replace_all": true}}})
	c := fake.change
	if *c.Files["a.js"] != "1" || c.Files["old.js"] != nil || len(c.Files) != 2 || len(c.Edits[""]) != 1 || !c.Edits["b.js"][0].ReplaceAll {
		t.Errorf("change = %+v", c)
	}
	if v, given := c.Values["w"]; v != nil || !given {
		t.Errorf("a control set back to its default arrives as %v, %v", v, given)
	}
	if out := call("canvas_edit", dyn.Map{"id": "c", "note": "nothing"}); out["error"] == nil {
		t.Errorf("an edit without a change answers %v", out)
	}
	if out := call("canvas_export", dyn.Map{"id": "c", "format": "mp4", "part": "lid", "render": dyn.Map{"seconds": 4.0}}); out["picture"] != "/moments.png" {
		t.Errorf("export answers %v", out)
	}
	if got := fake.export; got.Format != "mp4" || got.Part != "lid" || string(got.Render) != `{"seconds":4}` {
		t.Errorf("export = %+v", got)
	}
	call("canvas_export", dyn.Map{"id": "c", "format": "stl"})
	if fake.export.Render != nil {
		t.Errorf("nothing was said about a render, but %s", fake.export.Render)
	}
}

func TestCanvasEditsAreShownWhileTheyAreWritten(t *testing.T) {
	fake := &fakeCanvases{}
	b := New(Deps{Canvases: fake})
	write := func(tool, args string) {
		b.Writing(t.Context(), &ai.Session{RunID: "r", UserID: 7}, llm.ToolCall{Function: llm.FunctionCall{Name: tool, Arguments: args}})
	}
	write("canvas_edit", `{"id":"c"`)
	write("canvas_read", `{"id":"c","files":["a.js"]}`)
	if fake.drafts != 0 {
		t.Fatalf("there is nothing to show yet, but %+v", fake.draft)
	}
	write("canvas_edit", `{"id":"c","files":{"a.js":"box(1`)
	if fake.drafts != 1 || *fake.draft.Files["a.js"] != "box(1" || fake.caller.RunID != "r" || fake.caller.HelperID != "" {
		t.Errorf("draft %+v for %+v", fake.draft, fake.caller)
	}
	if by := canvasCaller(&Run{RunID: "helper", ParentRun: "first"}); by.RunID != "first" || by.HelperID != "helper" {
		t.Errorf("a helper calls as %+v", by)
	}
	b.ForgetRun("r")
	if fake.ended != "r" {
		t.Error("the canvases do not hear that the run ended")
	}
}
