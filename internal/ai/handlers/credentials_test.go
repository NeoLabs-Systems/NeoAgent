package handlers

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"testing"

	"github.com/NeoLabs-Systems/neoagent/internal/ai/dyn"
)

// echoRuntime prints the command's environment back, as a careless command
// would.
type echoRuntime struct {
	Runtime
	env map[string]string
}

func (r *echoRuntime) GuestHostAddress(int64, string) string { return "" }
func (r *echoRuntime) ExecuteCommand(_ context.Context, _ int64, command string, o CommandOptions) (dyn.Map, error) {
	r.env = o.Env
	if command == "fail" {
		return nil, errors.New("exit 1: token " + o.Env["TOKEN"])
	}
	return dyn.Map{"stdout": "TOKEN=" + o.Env["TOKEN"], "exitCode": 0}, nil
}

type envCredentials struct {
	Credentials
	runs map[string]string
}

func (c *envCredentials) CommandEnv(_ context.Context, run *Run, ids []string) (map[string]string, error) {
	if len(ids) != 1 || ids[0] != "b1" {
		return nil, errors.New("Environment credential binding " + strings.Join(ids, ",") + " not found.")
	}
	c.runs[run.RunID] = "s3cret-value"
	return map[string]string{"TOKEN": "s3cret-value"}, nil
}
func (c *envCredentials) Redact(runID string, v any) any {
	m, ok := v.(map[string]any)
	if !ok || c.runs[runID] == "" {
		return v
	}
	out := map[string]any{}
	for k, e := range m {
		if s, ok := e.(string); ok {
			e = strings.ReplaceAll(s, c.runs[runID], "[redacted]")
		}
		out[k] = e
	}
	return out
}
func (c *envCredentials) RedactText(runID, text string) string {
	if c.runs[runID] == "" {
		return text
	}
	return strings.ReplaceAll(text, c.runs[runID], "[redacted]")
}

func TestCommandsGetCredentialEnvAndRedactedResults(t *testing.T) {
	rt := &echoRuntime{}
	creds := &envCredentials{runs: map[string]string{}}
	b := New(Deps{Runtime: rt, Credentials: creds})
	run := &Run{UserID: 1, RunID: "r1"}
	ctx := context.Background()

	out, err := b.ExecuteFor(ctx, run, "execute_command", dyn.Map{"command": "env", "credentials": []any{"b1"}}, "s1")
	if err != nil {
		t.Fatal(err)
	}
	if rt.env["TOKEN"] != "s3cret-value" {
		t.Fatalf("env = %v", rt.env)
	}
	if got := out.(map[string]any)["stdout"]; got != "TOKEN=[redacted]" {
		t.Fatalf("stdout = %v", got)
	}
	// One ID as a string works too, and errors are scrubbed as well.
	failed, err := b.ExecuteFor(ctx, run, "execute_command", dyn.Map{"command": "fail", "credentials": "b1"}, "s2")
	if text := fmt.Sprint(failed) + " " + errString(err); !strings.Contains(text, "[redacted]") || strings.Contains(text, "s3cret") {
		t.Fatalf("failed command = %v, %v", failed, err)
	}
	out, _ = b.ExecuteFor(ctx, run, "execute_command", dyn.Map{"command": "env", "credentials": []any{"nope"}}, "s3")
	if msg, _ := out.(map[string]any)["error"].(string); !strings.Contains(msg, "not found") {
		t.Fatalf("unknown binding = %v", out)
	}
	rt.env = nil
	if _, err := b.ExecuteFor(ctx, &Run{UserID: 1, RunID: "r2"}, "execute_command", dyn.Map{"command": "env"}, "s4"); err != nil || rt.env["TOKEN"] != "" {
		t.Fatalf("a command without credentials got %v (%v)", rt.env, err)
	}
}

func errString(err error) string {
	if err == nil {
		return ""
	}
	return err.Error()
}
