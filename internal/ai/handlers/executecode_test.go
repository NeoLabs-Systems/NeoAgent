package handlers

import (
	"context"
	"strings"
	"testing"
	"time"

	"github.com/NeoLabs-Systems/neoagent/internal/ai/dyn"
	"github.com/NeoLabs-Systems/neoagent/internal/runtime/cli"
)

// processRuntime runs background processes on this machine, in dir.
type processRuntime struct {
	Runtime
	procs *cli.Processes
	dir   string
}

func (r processRuntime) Process(ctx context.Context, _ int64, _ string, req map[string]any) (dyn.Map, error) {
	if req["action"] == "start" {
		req["cwd"] = r.dir
	}
	out, err := r.procs.Handle(ctx, req)
	if err != nil {
		return dyn.Map{"error": err.Error()}, nil
	}
	return out, nil
}

func codeCall(t *testing.T) *call {
	t.Helper()
	exec, err := cli.NewExecutor()
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { exec.KillAll("test over") })
	b := New(Deps{Runtime: processRuntime{procs: cli.NewProcesses(exec), dir: t.TempDir()}})
	return &call{b: b, run: &Run{UserID: 1}, name: "execute_code"}
}

func TestExecuteCodeCallsToolsAndKeepsWhatItPrints(t *testing.T) {
	var asked []string
	callTool := func(_ context.Context, name string, args dyn.Map) any {
		asked = append(asked, name+":"+dyn.Str(args["query"]))
		if name == "broken" {
			return dyn.Map{"error": "no such tool"}
		}
		return dyn.Map{"results": []any{dyn.Map{"title": "about " + dyn.Str(args["query"])}}}
	}
	code := `
found = [tools.web_search(query=q)["results"][0]["title"] for q in ["cats", "dogs"]]
print("titles:", ", ".join(found))
print("broken:", call_tool("broken")["error"])
`
	got, err := runCode(context.Background(), codeCall(t), code, time.Minute, callTool)
	if err != nil {
		t.Fatal(err)
	}
	out := got.(dyn.Map)
	if out["exitCode"] != 0.0 || out["toolCalls"] != 3.0 {
		t.Fatalf("%v", out)
	}
	want := "titles: about cats, about dogs\nbroken: no such tool\n"
	if out["stdout"] != want || strings.Join(asked, " ") != "web_search:cats web_search:dogs broken:" {
		t.Fatalf("%q %v", out["stdout"], asked)
	}
}

func TestExecuteCodeReportsFailuresAndStopsAtTheTimeout(t *testing.T) {
	none := func(context.Context, string, dyn.Map) any { return nil }
	got, _ := runCode(context.Background(), codeCall(t), "print('before')\nraise SystemExit(4)", time.Minute, none)
	if out := got.(dyn.Map); out["exitCode"] != 4.0 || out["stdout"] != "before\n" {
		t.Fatalf("%v", out)
	}
	begun := time.Now()
	got, _ = runCode(context.Background(), codeCall(t), "import time\nprint('waiting')\ntime.sleep(60)", 2*time.Second, none)
	out := got.(dyn.Map)
	if !strings.Contains(dyn.Str(out["error"]), "did not finish") || out["stdout"] != "waiting\n" || time.Since(begun) > 15*time.Second {
		t.Fatalf("%v after %v", out, time.Since(begun))
	}
}
