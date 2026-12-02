package runtime

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestGuestImageShipsDefaultRuntimes(t *testing.T) {
	df := GuestImageDockerfile("debian:trixie-slim", "cli")
	for _, want := range []string{"python3", "python3-pip", "python-is-python3", "nodejs", "git", "jq", "curl", "/usr/local/bin/python", "/usr/local/bin/pip"} {
		if !strings.Contains(df, want) {
			t.Fatalf("GuestImageDockerfile missing %q:\n%s", want, df)
		}
	}
	for _, want := range []string{"python-is-python3", "python3 -V", "python -V", "pip -V"} {
		if !strings.Contains(bootstrapTemplate, want) {
			t.Fatalf("bootstrapTemplate missing %q", want)
		}
	}
}

func TestRunRuntimePreflightReportsMissingBinaryAndExitCode(t *testing.T) {
	specs := []RuntimeSpec{
		{Name: "python3", CheckArgs: []string{"-V"}},
		{Name: "python", CheckArgs: []string{"-V"}},
		{Name: "pip", CheckArgs: []string{"-V"}},
	}
	err := RunRuntimePreflight(context.Background(), specs, func(_ context.Context, cmd string) (string, string, int, error) {
		if !strings.Contains(cmd, "python -V") || !strings.Contains(cmd, "pip -V") {
			t.Fatalf("unexpected preflight command: %s", cmd)
		}
		return "MISSING:python:127\nMISSING:pip:127\n", "", 1, nil
	})
	if err == nil {
		t.Fatal("expected preflight error")
	}
	var coded *CodedError
	if !errors.As(err, &coded) || coded.Code != "RUNTIME_PREFLIGHT_FAILED" {
		t.Fatalf("expected RUNTIME_PREFLIGHT_FAILED, got %v", err)
	}
	for _, want := range []string{"python (exit 127)", "pip (exit 127)"} {
		if !strings.Contains(err.Error(), want) {
			t.Fatalf("error %q missing %q", err.Error(), want)
		}
	}
}

func TestRunRuntimePreflightSucceedsWhenAllPresent(t *testing.T) {
	err := RunRuntimePreflight(context.Background(), DefaultGuestRuntimes, func(_ context.Context, _ string) (string, string, int, error) {
		return "", "", 0, nil
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestVMBackendFailsLoudlyOnMissingRuntime(t *testing.T) {
	vm := newFakeVM(t)
	defer vm.Shutdown()
	b := NewVMBackend(BackendOptions{Manager: vm, IdleTimeout: -1})
	b.PreflightRuntimes = []RuntimeSpec{
		{Name: "neoagent_definitely_missing_runtime_xyz", CheckArgs: []string{"-V"}},
	}
	_, err := b.Client(context.Background(), "u1")
	if err == nil {
		t.Fatal("expected Client to fail preflight")
	}
	var coded *CodedError
	if !errors.As(err, &coded) || coded.Code != "RUNTIME_PREFLIGHT_FAILED" {
		t.Fatalf("expected RUNTIME_PREFLIGHT_FAILED, got %v", err)
	}
	if !strings.Contains(err.Error(), "neoagent_definitely_missing_runtime_xyz") || !strings.Contains(err.Error(), "exit 127") {
		t.Fatalf("expected binary name and exit code in error, got %q", err.Error())
	}
}

func TestDocumentedRuntimesMatchDefaultGuestRuntimes(t *testing.T) {
	raw, err := os.ReadFile(filepath.Join("..", "..", "docs", "runtime-and-tools.md"))
	if err != nil {
		t.Fatalf("read docs: %v", err)
	}
	doc := string(raw)
	for _, spec := range DefaultGuestRuntimes {
		needle := "`" + spec.Name + "`"
		if !strings.Contains(doc, needle) {
			t.Fatalf("docs/runtime-and-tools.md missing documented runtime %s", needle)
		}
	}
}
