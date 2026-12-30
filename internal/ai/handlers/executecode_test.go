package handlers

import (
	"context"
	"strings"
	"testing"
	"time"

	"github.com/NeoLabs-Systems/neoagent/internal/ai"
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

func eachCall(answer func(ai.NestedCall) ai.NestedResult) callTools {
	return func(_ context.Context, calls []ai.NestedCall) ([]ai.NestedResult, error) {
		results := make([]ai.NestedResult, len(calls))
		for i, call := range calls {
			results[i] = answer(call)
		}
		return results, nil
	}
}

func TestExecuteCodeCallsToolsAndKeepsWhatItPrints(t *testing.T) {
	var asked []string
	run := eachCall(func(call ai.NestedCall) ai.NestedResult {
		asked = append(asked, call.Name+":"+dyn.Str(call.Args["query"]))
		switch call.Name {
		case "broken":
			return ai.NestedResult{Result: dyn.Map{"error": "it broke"}, Failed: true}
		case "refused":
			return ai.NestedResult{Refused: "not allowed"}
		}
		return ai.NestedResult{Result: dyn.Map{"results": []any{dyn.Map{"title": "about " + dyn.Str(call.Args["query"])}}}}
	})
	code := `
found = [tools.web_search(query=q)["results"][0]["title"] for q in ["cats", "dogs"]]
print("titles:", ", ".join(found))
print("broken:", call_tool("broken")["error"])
try:
    tools.refused()
except ToolError as e:
    print("refused:", e)
`
	got, err := runCode(context.Background(), codeCall(t), code, time.Minute, run)
	if err != nil {
		t.Fatal(err)
	}
	out := got.(dyn.Map)
	if out["exitCode"] != 0.0 || out["toolCalls"] != 4.0 {
		t.Fatalf("%v", out)
	}
	want := "titles: about cats, about dogs\nbroken: it broke\nrefused: not allowed\n"
	if out["stdout"] != want || strings.Join(asked, " ") != "web_search:cats web_search:dogs broken: refused:" {
		t.Fatalf("%q %v", out["stdout"], asked)
	}
}

func TestExecuteCodeReportsFailuresAndStopsAtTheTimeout(t *testing.T) {
	none := eachCall(func(ai.NestedCall) ai.NestedResult { return ai.NestedResult{} })
	got, _ := runCode(context.Background(), codeCall(t), "print('before')\nmissing", time.Minute, none)
	if out := dyn.Str(got.(dyn.Map)["stdout"]); !strings.Contains(out, "NameError") || strings.Contains(out, "b64decode") {
		t.Fatalf("the traceback should name the error without the encoded script: %s", out)
	}
	got, _ = runCode(context.Background(), codeCall(t), "print('before')\nraise SystemExit(4)", time.Minute, none)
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

func TestExecuteCodeAnswersEveryThreadItsOwnCall(t *testing.T) {
	largest := 0
	run := func(_ context.Context, calls []ai.NestedCall) ([]ai.NestedResult, error) {
		largest = max(largest, len(calls))
		results := make([]ai.NestedResult, len(calls))
		for i, call := range calls {
			results[i].Result = call.Args["query"]
		}
		return results, nil
	}
	code := `
from concurrent.futures import ThreadPoolExecutor
asked = [str(i) * 5000 for i in range(40)]
with ThreadPoolExecutor(8) as pool:
    got = list(pool.map(lambda q: tools.web_search(query=q), asked))
print(got == asked)
`
	got, err := runCode(context.Background(), codeCall(t), code, 30*time.Second, run)
	if err != nil {
		t.Fatal(err)
	}
	if out := got.(dyn.Map); out["stdout"] != "True\n" || out["toolCalls"] != 40.0 {
		t.Fatalf("%v", out)
	}
	if largest < 2 {
		t.Error("calls that are open together should reach the run together")
	}
}

func TestExecuteCodeDoesNotCountTheWaitForItsTools(t *testing.T) {
	slow := eachCall(func(ai.NestedCall) ai.NestedResult {
		time.Sleep(4 * time.Second)
		return ai.NestedResult{Result: "approved", Acted: true}
	})
	got, _ := runCode(context.Background(), codeCall(t), "print(tools.create_task(name='a'))", 3*time.Second, slow)
	if out := got.(dyn.Map); out["stdout"] != "approved\n" || out["error"] != nil || out["alreadyDone"] != nil {
		t.Fatalf("%v", out)
	}
}

func TestAScriptThatBreaksOffSaysWhatItAlreadyDid(t *testing.T) {
	run := eachCall(func(call ai.NestedCall) ai.NestedResult {
		return ai.NestedResult{Result: dyn.Map{"ok": true}, Acted: call.Name != "read_file", Failed: call.Args["name"] == "b"}
	})
	code := "tools.read_file(path='list')\nfor name in 'ab':\n    tools.create_task(name=name)\nraise SystemExit(1)"
	got, _ := runCode(context.Background(), codeCall(t), code, time.Minute, run)
	if out := got.(dyn.Map); out["alreadyDone"] != `create_task {"name":"a"}`+"\n"+`create_task {"name":"b"} (failed)` {
		t.Fatalf("%v", out)
	}
}
