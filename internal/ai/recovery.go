package ai

import (
	"fmt"
	"strings"
	"sync"

	"github.com/NeoLabs-Systems/neoagent/internal/ai/dyn"
	"github.com/NeoLabs-Systems/neoagent/internal/ai/textx"
)

// FailureClass categorizes a tool failure so the agent loop can pick a
// materially different recovery path instead of aborting early.
type FailureClass string

const (
	FailureEnvironment FailureClass = "environment"
	FailureNetwork     FailureClass = "network"
	FailurePermission  FailureClass = "permission"
	FailureRateLimit   FailureClass = "rate_limit"
	FailureEmptyResult FailureClass = "empty_result"
	FailureTimeout     FailureClass = "timeout"
	FailureUnknown     FailureClass = "unknown"
)

// DefaultFailureRetryBudget is the default number of alternative-path recovery
// retries allowed per run before reporting a blocker.
const DefaultFailureRetryBudget = 3

// FailureAttempt records one failed approach tried during a run.
type FailureAttempt struct {
	Tool        string
	Summary     string
	Fingerprint string
	Class       FailureClass
	Error       string
}

// ClassifyToolFailure maps a tool error/result to a FailureClass.
func ClassifyToolFailure(toolName, errorMessage string, result any) FailureClass {
	m := dyn.Obj(result)
	if m != nil {
		if dyn.Truthy(m["timedOut"]) {
			return FailureTimeout
		}
		if strings.EqualFold(dyn.Str(m["status"]), "empty_result") {
			return FailureEmptyResult
		}
		if code, ok := dyn.Float(m["exitCode"]); ok && code == 127 {
			return FailureEnvironment
		}
	}
	combined := strings.ToLower(errorMessage)
	if m != nil {
		if stderr := strings.ToLower(dyn.Str(m["stderr"])); stderr != "" {
			combined += " " + stderr
		}
	}
	switch {
	case containsAny(combined, "timed out", "timeout", "deadline exceeded", "context deadline"):
		return FailureTimeout
	case containsAny(combined, "rate limit", "rate-limit", "too many requests", "http 429", "status 429", "429 "):
		return FailureRateLimit
	case containsAny(combined, "permission denied", "eacces", "eperm", "unauthorized", "forbidden", "http 401", "http 403", "status 401", "status 403"):
		return FailurePermission
	case containsAny(combined, "command not found", "executable file not found", "not recognized as an internal", "no such interpreter", "exit 127", "status 127", "missing runtime"):
		return FailureEnvironment
	case containsAny(combined, "econnrefused", "econnreset", "enotfound", "eai_again", "connection refused", "connection reset", "no such host", "network is unreachable", "dial tcp", "tls handshake"):
		return FailureNetwork
	case containsAny(combined, "empty_result", "returned no content"):
		return FailureEmptyResult
	default:
		return FailureUnknown
	}
}

func containsAny(s string, needles ...string) bool {
	for _, n := range needles {
		if strings.Contains(s, n) {
			return true
		}
	}
	return false
}

// isRecoverable reports whether a failure class has a viable alternative path
// worth nudging the model to try before reporting a blocker.
func (c FailureClass) isRecoverable() bool {
	switch c {
	case FailureEnvironment, FailureNetwork, FailureRateLimit, FailureEmptyResult, FailureTimeout:
		return true
	default:
		return false
	}
}

// SuggestAlternativePath recommends a materially different approach based on
// the failing tool call and its failure class.
func SuggestAlternativePath(attempt FailureAttempt) string {
	lower := strings.ToLower(attempt.Summary + " " + attempt.Error)
	switch attempt.Class {
	case FailureEnvironment:
		switch {
		case strings.Contains(lower, "python") && !strings.Contains(lower, "python3"):
			return "The `python` interpreter was unavailable; try `python3` or `node` instead."
		case strings.Contains(lower, "python3"):
			return "`python3` was unavailable; try `node` or standard POSIX tools (`jq`, `awk`, `sed`) instead."
		case strings.Contains(lower, "pip") && !strings.Contains(lower, "pip3"):
			return "`pip` was unavailable; try `python3 -m pip` or `pip3` instead."
		default:
			return "A binary or runtime was missing; switch to an available alternative interpreter or tool instead of repeating the same command."
		}
	case FailureRateLimit:
		if strings.Contains(lower, "git clone") || strings.Contains(lower, "git ") {
			return "Git hit a rate limit; fall back to the HTTP/GitHub API or a targeted raw file fetch instead of cloning."
		}
		return "The endpoint is rate-limited; use a lighter or alternative API/source rather than repeating the same request."
	case FailureNetwork:
		return "The network call failed; try an alternative endpoint, cached/local source, or a different fetch method."
	case FailureEmptyResult:
		return "The tool returned an empty payload; try a different path, query, or inspection command instead of guessing."
	case FailureTimeout:
		return "The call timed out; narrow the scope, paginate/chunk the request, or increase the timeout on a materially narrower command."
	default:
		return "Try a materially different approach rather than repeating the failing call."
	}
}

// FailureRecovery tracks failed approaches, enforces the per-run retry budget,
// prevents repeating an identical failing call within the same turn, and
// formats blocker summaries listing every attempted path.
type FailureRecovery struct {
	mu          sync.Mutex
	budget      int
	retriesUsed int
	pending     *FailureAttempt
	attempts    []FailureAttempt
	turnFailed  map[string]bool
}

// NewFailureRecovery creates a tracker with the given retry budget.
// A negative budget defaults to DefaultFailureRetryBudget; 0 disables retries.
func NewFailureRecovery(budget int) *FailureRecovery {
	if budget < 0 {
		budget = DefaultFailureRetryBudget
	}
	return &FailureRecovery{
		budget:     budget,
		turnFailed: map[string]bool{},
	}
}

// CallKey identifies a tool call by name and canonical arguments.
func CallKey(toolName string, args dyn.Map) string {
	return StableHash(dyn.Map{"tool": toolName, "args": canonicalToolArgs(toolName, args)})
}

// ResetTurn clears same-turn duplicate failure tracking at the start of a tool turn.
func (r *FailureRecovery) ResetTurn() {
	r.mu.Lock()
	defer r.mu.Unlock()
	clear(r.turnFailed)
}

// SawFailedInTurn reports whether an identical call already failed during the current tool turn.
func (r *FailureRecovery) SawFailedInTurn(toolName string, args dyn.Map) bool {
	r.mu.Lock()
	defer r.mu.Unlock()
	return r.turnFailed[CallKey(toolName, args)]
}

// RecordFailure classifies and records a failed tool call.
func (r *FailureRecovery) RecordFailure(toolName string, args dyn.Map, fingerprint, errorMessage string, result any) FailureAttempt {
	class := ClassifyToolFailure(toolName, errorMessage, result)
	summary := summarizeAttempt(toolName, args)
	attempt := FailureAttempt{
		Tool:        toolName,
		Summary:     summary,
		Fingerprint: fingerprint,
		Class:       class,
		Error:       textx.Head(textx.Collapse(errorMessage), 160),
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	r.turnFailed[CallKey(toolName, args)] = true
	r.attempts = append(r.attempts, attempt)
	if class.isRecoverable() {
		a := attempt
		r.pending = &a
	}
	return attempt
}

// NoteSuccess clears any pending unrecovered failure once a tool succeeds.
// If mutating is true, same-turn failure memory is also cleared since state changed.
func (r *FailureRecovery) NoteSuccess(mutating bool) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.pending = nil
	if mutating {
		clear(r.turnFailed)
	}
}

// ConsumeRecoveryPrompt checks if a recoverable failure still has retry budget.
// If so, it spends one retry and returns a system prompt guiding the model to
// try a materially different path.
func (r *FailureRecovery) ConsumeRecoveryPrompt() (string, bool) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.pending == nil || r.retriesUsed >= r.budget {
		return "", false
	}
	r.retriesUsed++
	pending := *r.pending
	r.pending = nil
	remaining := r.budget - r.retriesUsed
	var b strings.Builder
	fmt.Fprintf(&b, "A tool call failed (%s: %s). Do not abort yet — take a materially different path (retry %d of %d, %d remaining).\n",
		pending.Class, pending.Error, r.retriesUsed, r.budget, remaining)
	fmt.Fprintf(&b, "Suggested alternative: %s\n", SuggestAlternativePath(pending))
	b.WriteString("Do not repeat an identical failing call. Already tried:\n")
	for _, a := range r.attempts {
		fmt.Fprintf(&b, "- %s (%s) [%s]: %s\n", a.Tool, a.Summary, a.Class, a.Error)
	}
	return strings.TrimSpace(b.String()), true
}

// Attempts returns a copy of all failed attempts recorded so far.
func (r *FailureRecovery) Attempts() []FailureAttempt {
	r.mu.Lock()
	defer r.mu.Unlock()
	out := make([]FailureAttempt, len(r.attempts))
	copy(out, r.attempts)
	return out
}

// RetriesUsed returns how many alternative-path retries have been consumed.
func (r *FailureRecovery) RetriesUsed() int {
	r.mu.Lock()
	defer r.mu.Unlock()
	return r.retriesUsed
}

// Exhausted reports whether the retry budget has been spent while a failure remains unresolved.
func (r *FailureRecovery) Exhausted() bool {
	r.mu.Lock()
	defer r.mu.Unlock()
	return r.pending != nil && r.retriesUsed >= r.budget
}

// FormatBlockerSummary renders the attempted paths for blocker / wrap-up messages.
func (r *FailureRecovery) FormatBlockerSummary() string {
	attempts := r.Attempts()
	if len(attempts) == 0 {
		return ""
	}
	var b strings.Builder
	b.WriteString("Attempted paths:\n")
	for _, a := range attempts {
		fmt.Fprintf(&b, "- %s (%s) [%s]: %s\n", a.Tool, a.Summary, a.Class, a.Error)
	}
	return strings.TrimSpace(b.String())
}

func summarizeAttempt(toolName string, args dyn.Map) string {
	for _, key := range []string{"command", "path", "url", "repo", "query"} {
		if v := strings.TrimSpace(dyn.Str(args[key])); v != "" {
			return textx.Head(textx.Collapse(v), 80)
		}
	}
	return toolName
}
