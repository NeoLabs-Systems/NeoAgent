package ai

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/NeoLabs-Systems/neoagent/internal/ai/dyn"
)

func decodeCompact(t *testing.T, raw string) map[string]any {
	t.Helper()
	var m map[string]any
	if err := json.Unmarshal([]byte(raw), &m); err != nil {
		t.Fatalf("unmarshal %q: %v", raw, err)
	}
	return m
}

func TestCommandNonZeroExitWithNoOutputNeverMapsToSuccess(t *testing.T) {
	shaper := testShaper(t)
	for _, code := range []any{float64(1), int(2)} {
		raw := shaper.CompactToolResult("execute_command", dyn.Map{"command": "false"}, dyn.Map{
			"exitCode": code,
			"stdout":   "",
			"stderr":   "",
		}, ResultOptions{})
		m := decodeCompact(t, raw)
		if m["status"] != "error" {
			t.Fatalf("exitCode=%v: got status=%v, want error (%s)", code, m["status"], raw)
		}
		if m["exitCode"] == nil || m["stdoutBytes"] != float64(0) || m["stderrBytes"] != float64(0) {
			t.Fatalf("expected exitCode and zero byte counters in %s", raw)
		}
		if msg := shaper.inferToolFailureMessage("execute_command", dyn.Map{"exitCode": code}); msg == "" {
			t.Fatalf("exitCode=%v: inferToolFailureMessage returned empty", code)
		}
	}
}

func TestCommandMissingExitCodeNeverMapsToSuccess(t *testing.T) {
	shaper := testShaper(t)
	raw := shaper.CompactToolResult("execute_command", dyn.Map{"command": "mystery"}, dyn.Map{}, ResultOptions{})
	m := decodeCompact(t, raw)
	if m["status"] != "error" {
		t.Fatalf("missing exitCode: got status=%v, want error (%s)", m["status"], raw)
	}
	if msg := shaper.inferToolFailureMessage("execute_command", dyn.Map{}); msg == "" {
		t.Fatal("missing exitCode: expected inferToolFailureMessage to report failure")
	}
}

func TestCommandZeroExitWithNoOutputIsExplicitlyMarked(t *testing.T) {
	shaper := testShaper(t)
	raw := shaper.CompactToolResult("execute_command", dyn.Map{"command": "true"}, dyn.Map{
		"exitCode": float64(0),
		"stdout":   "",
		"stderr":   "",
	}, ResultOptions{})
	m := decodeCompact(t, raw)
	if m["status"] != "ok" {
		t.Fatalf("got status=%v, want ok (%s)", m["status"], raw)
	}
	if m["exitCode"] != float64(0) || m["stdoutBytes"] != float64(0) || m["stderrBytes"] != float64(0) {
		t.Fatalf("expected explicit exitCode=0 and byte counters=0 in %s", raw)
	}
	note, _ := m["note"].(string)
	if !strings.Contains(note, "no output") {
		t.Fatalf("expected explicit no-output note, got %q", note)
	}
}

func TestCommandFailureIncludesStderrAndExitCode(t *testing.T) {
	shaper := testShaper(t)
	raw := shaper.CompactToolResult("execute_command", dyn.Map{"command": "python3 missing.py"}, dyn.Map{
		"exitCode": float64(2),
		"stdout":   "",
		"stderr":   "can't open file 'missing.py'",
	}, ResultOptions{})
	m := decodeCompact(t, raw)
	if m["status"] != "error" || m["exitCode"] != float64(2) {
		t.Fatalf("unexpected envelope: %s", raw)
	}
	if !strings.Contains(dyn.Str(m["stderr"]), "missing.py") {
		t.Fatalf("expected stderr in model-visible envelope: %s", raw)
	}
}

func TestContentToolsEmitEmptyResultOnEmptyPayload(t *testing.T) {
	shaper := testShaper(t)
	cases := []struct {
		tool   string
		args   dyn.Map
		result any
	}{
		{"read_file", dyn.Map{"path": "empty.go"}, dyn.Map{"content": ""}},
		{"read_artifact", dyn.Map{"artifact_id": "a1"}, dyn.Map{"artifactId": "a1", "content": "   "}},
		{"github_get_content", dyn.Map{"owner": "o", "repo": "r", "path": "README.md"}, dyn.Map{"content": ""}},
		{"github_get_content", dyn.Map{"owner": "o", "repo": "r", "path": "README.md"}, dyn.Map{}},
	}
	for _, tc := range cases {
		raw := shaper.CompactToolResult(tc.tool, tc.args, tc.result, ResultOptions{})
		m := decodeCompact(t, raw)
		if m["status"] != "empty_result" {
			t.Fatalf("%s: got status=%v, want empty_result (%s)", tc.tool, m["status"], raw)
		}
		if !strings.Contains(dyn.Str(m["note"]), "empty_result") {
			t.Fatalf("%s: expected warning note, got %s", tc.tool, raw)
		}
	}
}
