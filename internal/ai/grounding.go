package ai

import (
	"path/filepath"
	"regexp"
	"strings"
	"sync"

	"github.com/NeoLabs-Systems/neoagent/internal/ai/dyn"
)

// GroundingViolation records a draft claim about code, docs, or files that
// lacks a matching successful, non-empty read in the current turn.
type GroundingViolation struct {
	Claim      string
	MissingRef string
}

// GroundingTracker tracks verified, non-empty content reads during a run and
// gates final replies against ungrounded code/file verification claims.
type GroundingTracker struct {
	mu              sync.Mutex
	verifiedTargets map[string]bool
	hasAnyRead      bool
}

// NewGroundingTracker creates a fresh per-run grounding tracker.
func NewGroundingTracker() *GroundingTracker {
	return &GroundingTracker{verifiedTargets: map[string]bool{}}
}

// RecordContentRead records targets from a successful, non-empty content read.
// Failed or empty reads are intentionally ignored and cannot satisfy the gate.
func (g *GroundingTracker) RecordContentRead(toolName string, args dyn.Map, result any, success bool) {
	if !success || result == nil {
		return
	}
	m := dyn.Obj(result)
	if m != nil {
		if dyn.Truthy(m["error"]) || strings.EqualFold(dyn.Str(m["status"]), "empty_result") {
			return
		}
	}
	name := strings.ToLower(strings.TrimSpace(toolName))
	var targets []string

	switch {
	case name == "read_files":
		if m == nil {
			return
		}
		for _, item := range dyn.List(m["results"]) {
			im := dyn.Obj(item)
			if im == nil || dyn.Truthy(im["error"]) || strings.TrimSpace(dyn.Str(im["content"])) == "" {
				continue
			}
			if p := normalizeRef(dyn.Str(or(im["path"], im["requestedPath"]))); p != "" {
				targets = append(targets, p)
			}
		}
		if len(targets) == 0 {
			return
		}
	case name == "read_file" || name == "read_artifact" || isContentReturningTool(name):
		if isEmptyContentPayload(result) {
			return
		}
		if p := normalizeRef(dyn.Str(args["path"])); p != "" {
			targets = append(targets, p)
		}
		if m != nil {
			if p := normalizeRef(dyn.Str(m["path"])); p != "" {
				targets = append(targets, p)
			}
		}
		if owner, repo := strings.TrimSpace(dyn.Str(args["owner"])), strings.TrimSpace(dyn.Str(args["repo"])); owner != "" && repo != "" {
			targets = append(targets, strings.ToLower(owner+"/"+repo))
			if p := normalizeRef(dyn.Str(args["path"])); p != "" {
				targets = append(targets, strings.ToLower(owner+"/"+repo)+"/"+p)
			}
		}
		if id := strings.TrimSpace(dyn.Str(args["artifact_id"])); id != "" {
			targets = append(targets, strings.ToLower(id))
		}
	case name == "execute_command":
		if m == nil {
			return
		}
		code, ok := dyn.Float(m["exitCode"])
		if !ok || code != 0 || strings.TrimSpace(dyn.Str(m["stdout"])) == "" {
			return
		}
		cmd := dyn.Str(args["command"])
		targets = append(targets, extractFileRefs(cmd)...)
		// Any successful shell command with non-empty stdout counts as observed output.
		g.mu.Lock()
		g.hasAnyRead = true
		for _, t := range targets {
			g.addTargetLocked(t)
		}
		g.mu.Unlock()
		return
	default:
		return
	}

	g.mu.Lock()
	g.hasAnyRead = true
	for _, t := range targets {
		g.addTargetLocked(t)
	}
	g.mu.Unlock()
}

func (g *GroundingTracker) addTargetLocked(ref string) {
	if ref == "" {
		return
	}
	g.verifiedTargets[ref] = true
	if base := filepath.Base(ref); base != "" && base != "." && base != "/" {
		g.verifiedTargets[base] = true
	}
}

func (g *GroundingTracker) hasVerifiedRef(ref string) bool {
	norm := normalizeRef(ref)
	if norm == "" {
		return false
	}
	g.mu.Lock()
	defer g.mu.Unlock()
	if g.verifiedTargets[norm] {
		return true
	}
	for target := range g.verifiedTargets {
		if strings.HasSuffix(target, "/"+norm) || strings.HasSuffix(norm, "/"+target) {
			return true
		}
	}
	return false
}

func (g *GroundingTracker) hasRead() bool {
	g.mu.Lock()
	defer g.mu.Unlock()
	return g.hasAnyRead
}

var (
	verificationClaimRe = regexp.MustCompile(`(?i)\b(?:i\s+(?:checked|inspected|read|reviewed|looked\s+at|verified)|the\s+(?:code|implementation|file|source|repo|repository)\s+(?:does|uses|contains|has|implements|defines|lives\s+in)|(?:plugin|handler|module|function|class|config)\s+lives\s+in|documented\s+as|the\s+docs?\s+(?:say|state|show|describe))\b`)
	codeFileContextRe   = regexp.MustCompile(`(?i)\b(?:code|codebase|file|files|repo|repository|source|implementation|plugin|handler|module|function|class|config|docs?|documentation)\b`)
	limitationRe        = regexp.MustCompile(`(?i)\b(?:could\s+not\s+(?:read|check|inspect|verify|open|access)|couldn't\s+(?:read|check|inspect|verify|open|access)|unable\s+to\s+(?:read|check|inspect|verify|open|access)|did\s+not\s+(?:read|check|inspect)|didn't\s+(?:read|check|inspect)|not\s+verified|unverified|failed\s+to\s+read|cannot\s+verify|can't\s+verify|no\s+content\s+(?:was\s+)?returned)\b`)
	fileRefRe           = regexp.MustCompile("`?((?:[A-Za-z0-9_.-]+/)+[A-Za-z0-9_.-]+(?:\\.[A-Za-z0-9]{1,8})?|[A-Za-z0-9_.-]+\\.(?:go|js|ts|tsx|jsx|py|rb|rs|java|kt|c|cc|cpp|h|hpp|md|json|yaml|yml|toml|sh|sql|html|css|txt|xml|proto|dart))`?")
)

func normalizeRef(raw string) string {
	s := strings.TrimSpace(strings.Trim(raw, "`'\"()[]{},;:."))
	s = strings.TrimPrefix(s, "./")
	s = strings.TrimPrefix(s, "/")
	return strings.ToLower(s)
}

func extractFileRefs(text string) []string {
	matches := fileRefRe.FindAllStringSubmatch(text, -1)
	seen := map[string]bool{}
	var out []string
	for _, m := range matches {
		if len(m) < 2 {
			continue
		}
		ref := normalizeRef(m[1])
		if ref == "" || strings.HasPrefix(ref, "http://") || strings.HasPrefix(ref, "https://") || seen[ref] {
			continue
		}
		seen[ref] = true
		out = append(out, ref)
	}
	return out
}

// Apply scans draft for ungrounded verification claims, invokes warn for each
// violation, and downgrades unverified claims to explicit limitations.
func (g *GroundingTracker) Apply(draft string, warn func(GroundingViolation)) (string, []GroundingViolation) {
	if strings.TrimSpace(draft) == "" {
		return draft, nil
	}
	lines := strings.Split(draft, "\n")
	var violations []GroundingViolation
	changed := false

	for i, line := range lines {
		trimmed := strings.TrimSpace(line)
		if trimmed == "" || limitationRe.MatchString(trimmed) || !verificationClaimRe.MatchString(trimmed) {
			continue
		}
		refs := extractFileRefs(trimmed)
		var missing []string
		for _, ref := range refs {
			if !g.hasVerifiedRef(ref) {
				missing = append(missing, ref)
			}
		}
		if len(refs) > 0 && len(missing) == 0 {
			continue
		}
		if len(refs) == 0 && (g.hasRead() || !codeFileContextRe.MatchString(trimmed)) {
			continue
		}
		missingRef := "unverified_content_read"
		if len(missing) > 0 {
			missingRef = strings.Join(missing, ", ")
		}
		v := GroundingViolation{Claim: trimmed, MissingRef: missingRef}
		violations = append(violations, v)
		if warn != nil {
			warn(v)
		}
		if len(missing) > 0 {
			lines[i] = "Could not read or verify " + missingRef + " in this turn (unverified)."
		} else {
			lines[i] = "Could not verify that code or file claim because no content was successfully read in this turn."
		}
		changed = true
	}
	if !changed {
		return draft, nil
	}
	return strings.Join(lines, "\n"), violations
}
