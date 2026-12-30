package handlers

import (
	"context"
	"testing"

	"github.com/NeoLabs-Systems/neoagent/internal/ai"
	"github.com/NeoLabs-Systems/neoagent/internal/ai/dyn"
	"github.com/NeoLabs-Systems/neoagent/internal/canvas"
)

// fakeCanvases keeps what the tools asked for.
type fakeCanvases struct {
	caller canvas.Caller
	read   canvas.ReadRequest
	change canvas.Change
	export canvas.ExportRequest
}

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
	return &canvas.Answer{Success: true}, nil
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
	call("canvas_export", dyn.Map{"id": "c", "format": "stl", "part": "lid"})
	if fake.export != (canvas.ExportRequest{Format: "stl", Part: "lid"}) {
		t.Errorf("export = %+v", fake.export)
	}
}
