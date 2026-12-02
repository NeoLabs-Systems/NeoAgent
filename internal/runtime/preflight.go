package runtime

import (
	"context"
	"fmt"
	"strconv"
	"strings"
)

// RuntimeSpec describes a default runtime binary guaranteed inside the guest
// environment and the flag used to verify it executes cleanly.
type RuntimeSpec struct {
	Name      string
	CheckArgs []string
}

// DefaultGuestRuntimes is the single source of truth for runtimes guaranteed
// in provisioned guest VMs and containers.
var DefaultGuestRuntimes = []RuntimeSpec{
	{Name: "python3", CheckArgs: []string{"-V"}},
	{Name: "python", CheckArgs: []string{"-V"}},
	{Name: "pip", CheckArgs: []string{"-V"}},
	{Name: "node", CheckArgs: []string{"-v"}},
	{Name: "git", CheckArgs: []string{"--version"}},
	{Name: "curl", CheckArgs: []string{"--version"}},
	{Name: "jq", CheckArgs: []string{"--version"}},
}

// RuntimeFailure records one runtime that failed startup preflight.
type RuntimeFailure struct {
	Name     string
	ExitCode int
}

// RuntimePreflightCommand builds a single POSIX shell command that checks every
// runtime in specs and prints "MISSING:<name>:<exitCode>" for each failure.
func RuntimePreflightCommand(specs []RuntimeSpec) string {
	var b strings.Builder
	b.WriteString("fail=0\n")
	for _, spec := range specs {
		cmd := spec.Name
		if len(spec.CheckArgs) > 0 {
			cmd += " " + strings.Join(spec.CheckArgs, " ")
		}
		fmt.Fprintf(&b, "%s >/dev/null 2>&1; rc=$?; if [ \"$rc\" -ne 0 ]; then printf 'MISSING:%s:%%s\\n' \"$rc\"; fail=1; fi\n", cmd, spec.Name)
	}
	b.WriteString("exit $fail")
	return b.String()
}

// ParseRuntimePreflight parses stdout from RuntimePreflightCommand into failed
// runtime records.
func ParseRuntimePreflight(stdout string) []RuntimeFailure {
	var failures []RuntimeFailure
	for _, line := range strings.Split(stdout, "\n") {
		line = strings.TrimSpace(line)
		if !strings.HasPrefix(line, "MISSING:") {
			continue
		}
		parts := strings.SplitN(strings.TrimPrefix(line, "MISSING:"), ":", 2)
		if len(parts) != 2 || parts[0] == "" {
			continue
		}
		code, err := strconv.Atoi(strings.TrimSpace(parts[1]))
		if err != nil {
			code = 1
		}
		failures = append(failures, RuntimeFailure{Name: parts[0], ExitCode: code})
	}
	return failures
}

// RunRuntimePreflight executes the runtime check via execFn and returns a
// CodedError naming every missing runtime and its exit code.
func RunRuntimePreflight(ctx context.Context, specs []RuntimeSpec, execFn func(context.Context, string) (stdout, stderr string, exitCode int, err error)) error {
	if len(specs) == 0 {
		return nil
	}
	stdout, stderr, exitCode, err := execFn(ctx, RuntimePreflightCommand(specs))
	if err != nil {
		return &CodedError{
			Message: fmt.Sprintf("Default runtime preflight could not run: %v", err),
			Code:    "RUNTIME_PREFLIGHT_FAILED",
			Status:  503,
		}
	}
	failures := ParseRuntimePreflight(stdout)
	if len(failures) == 0 && exitCode == 0 {
		return nil
	}
	if len(failures) > 0 {
		parts := make([]string, len(failures))
		for i, f := range failures {
			parts[i] = fmt.Sprintf("%s (exit %d)", f.Name, f.ExitCode)
		}
		return &CodedError{
			Message: "Missing or unusable default guest runtimes: " + strings.Join(parts, ", "),
			Code:    "RUNTIME_PREFLIGHT_FAILED",
			Status:  503,
		}
	}
	detail := strings.TrimSpace(stderr)
	if detail == "" {
		detail = fmt.Sprintf("exit %d", exitCode)
	}
	return &CodedError{
		Message: "Default runtime preflight failed: " + detail,
		Code:    "RUNTIME_PREFLIGHT_FAILED",
		Status:  503,
	}
}
