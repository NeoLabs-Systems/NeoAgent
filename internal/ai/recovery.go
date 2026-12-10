package ai

import (
	"sync"

	"github.com/NeoLabs-Systems/neoagent/internal/ai/dyn"
)

// FailedCalls remembers the calls that failed in the current tool turn, so a
// turn that asks for the very same failing call twice runs it once. What to do
// about a failure is the model's call: it reads the error in the tool result.
type FailedCalls struct {
	mu     sync.Mutex
	failed map[string]bool
}

// CallKey identifies a tool call by name and canonical arguments.
func CallKey(toolName string, args dyn.Map) string {
	return StableHash(dyn.Map{"tool": toolName, "args": canonicalToolArgs(toolName, args)})
}

// Reset starts a new tool turn.
func (f *FailedCalls) Reset() {
	f.mu.Lock()
	defer f.mu.Unlock()
	clear(f.failed)
}

// Seen reports whether this exact call already failed in this turn.
func (f *FailedCalls) Seen(toolName string, args dyn.Map) bool {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.failed[CallKey(toolName, args)]
}

// Record notes a call that failed in this turn.
func (f *FailedCalls) Record(toolName string, args dyn.Map) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.failed == nil {
		f.failed = map[string]bool{}
	}
	f.failed[CallKey(toolName, args)] = true
}
