package security

import (
	"context"
	"database/sql"
	"errors"
	"path"
	"regexp"
	"strings"

	"github.com/google/uuid"

	"github.com/NeoLabs-Systems/neolabs-go/dbx"
)

// Rule allows or denies the calls of one tool, for one agent or every agent.
// Pattern narrows it to a shell command ("git status *") or a file path
// ("src/*"); * matches anything, and an empty pattern matches every call.
type Rule struct {
	ID        string `json:"id"`
	AgentID   string `json:"agentId"`
	Effect    string `json:"effect"`
	Tool      string `json:"tool"`
	Pattern   string `json:"pattern"`
	CreatedAt string `json:"createdAt"`
}

// Rules stores the owner's allow and deny rules.
type Rules struct{ DB *dbx.DB }

// List is every rule of a user, newest first.
func (s *Rules) List(ctx context.Context, userID int64) ([]Rule, error) {
	rows, err := s.DB.R.QueryContext(ctx, `SELECT id, COALESCE(agent_id, ''), effect, tool_name, pattern, COALESCE(created_at, '')
		FROM approval_rules WHERE user_id = ? ORDER BY created_at DESC, id`, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []Rule{}
	for rows.Next() {
		var r Rule
		if err := rows.Scan(&r.ID, &r.AgentID, &r.Effect, &r.Tool, &r.Pattern, &r.CreatedAt); err != nil {
			return nil, err
		}
		out = append(out, r)
	}
	return out, rows.Err()
}

// Add stores a rule; adding one that exists returns the stored one.
func (s *Rules) Add(ctx context.Context, userID int64, r Rule) (Rule, error) {
	r.Tool, r.Pattern = strings.TrimSpace(r.Tool), normalizeCommand(r.Pattern)
	if r.Effect != "allow" && r.Effect != "deny" {
		return Rule{}, errors.New("effect must be allow or deny")
	}
	if r.Tool == "" {
		return Rule{}, errors.New("tool is required")
	}
	var agent any
	if r.AgentID != "" {
		agent = r.AgentID
	}
	err := s.DB.R.QueryRowContext(ctx, `SELECT id, COALESCE(created_at, '') FROM approval_rules
		WHERE user_id = ? AND agent_id IS ? AND effect = ? AND tool_name = ? AND pattern = ?`,
		userID, agent, r.Effect, r.Tool, r.Pattern).Scan(&r.ID, &r.CreatedAt)
	if err == nil {
		return r, nil
	}
	if !errors.Is(err, sql.ErrNoRows) {
		return Rule{}, err
	}
	r.ID = uuid.NewString()
	if _, err := s.DB.W.ExecContext(ctx, `INSERT INTO approval_rules (id, user_id, agent_id, effect, tool_name, pattern) VALUES (?, ?, ?, ?, ?, ?)`,
		r.ID, userID, agent, r.Effect, r.Tool, r.Pattern); err != nil {
		return Rule{}, err
	}
	_ = s.DB.R.QueryRowContext(ctx, `SELECT COALESCE(created_at, '') FROM approval_rules WHERE id = ?`, r.ID).Scan(&r.CreatedAt)
	return r, nil
}

// Delete removes a rule; false when the user has no such rule.
func (s *Rules) Delete(ctx context.Context, userID int64, id string) (bool, error) {
	res, err := s.DB.W.ExecContext(ctx, `DELETE FROM approval_rules WHERE id = ? AND user_id = ?`, id, userID)
	if err != nil {
		return false, err
	}
	n, _ := res.RowsAffected()
	return n > 0, nil
}

// Match is what the rules say about a call: "deny", "allow" or "" when none
// applies. A deny rule wins over any allow rule. A shell command is allowed
// only when every command it chains is, and never when it substitutes one.
func (s *Rules) Match(ctx context.Context, userID int64, agentID, tool string, args map[string]any) string {
	rows, err := s.DB.R.QueryContext(ctx, `SELECT effect, pattern FROM approval_rules
		WHERE user_id = ? AND tool_name = ? AND (agent_id IS NULL OR agent_id = ?)`, userID, tool, agentID)
	if err != nil {
		return ""
	}
	var allow, deny []string
	for rows.Next() {
		var effect, pattern string
		if rows.Scan(&effect, &pattern) != nil {
			continue
		}
		if effect == "deny" {
			deny = append(deny, pattern)
		} else {
			allow = append(allow, pattern)
		}
	}
	rows.Close()
	subject, shell := callSubject(args)
	parts := []string{subject}
	if shell {
		parts = append(shellSegments(subject), subject)
	}
	for _, p := range deny {
		for _, part := range parts {
			if globMatch(p, part) {
				return "deny"
			}
		}
	}
	for _, p := range allow {
		if p == "" {
			return "allow"
		}
	}
	if subject == "" || (shell && substitutes(subject)) {
		return ""
	}
	if !shell {
		for _, p := range allow {
			if globMatch(p, subject) {
				return "allow"
			}
		}
		return ""
	}
	for _, segment := range shellSegments(subject) {
		covered := false
		for _, p := range allow {
			if globMatch(p, segment) {
				covered = true
				break
			}
		}
		if !covered {
			return ""
		}
	}
	return "allow"
}

// SuggestPattern is the pattern an "always allow" of this call saves: the
// command and its subcommand, or the folder of the file.
func SuggestPattern(args map[string]any) string {
	subject, shell := callSubject(args)
	if subject == "" {
		return ""
	}
	if !shell {
		dir := path.Dir(subject)
		if dir == "." || dir == "/" {
			return subject
		}
		return dir + "/*"
	}
	segments := shellSegments(subject)
	if len(segments) != 1 || substitutes(subject) {
		return subject
	}
	words := strings.Fields(segments[0])
	keep := words[:1]
	if len(words) > 1 && subcommand.MatchString(words[1]) {
		keep = words[:2]
	}
	if len(keep) == len(words) {
		return strings.Join(keep, " ")
	}
	return strings.Join(keep, " ") + " *"
}

var subcommand = regexp.MustCompile(`^[a-z][a-z0-9-]*$`)

// callSubject is what a rule pattern is matched against: a shell command or
// a file path; "" for a call that has neither.
func callSubject(args map[string]any) (subject string, shell bool) {
	if c, ok := args["command"].(string); ok && strings.TrimSpace(c) != "" {
		return normalizeCommand(c), true
	}
	if p, ok := args["path"].(string); ok && strings.TrimSpace(p) != "" {
		return strings.TrimSpace(p), false
	}
	return "", false
}

func normalizeCommand(s string) string { return strings.Join(strings.Fields(s), " ") }

var chain = regexp.MustCompile(`\|\||&&|[;|&\n]`)

func shellSegments(command string) []string {
	var out []string
	for _, part := range chain.Split(command, -1) {
		if part = normalizeCommand(part); part != "" {
			out = append(out, part)
		}
	}
	return out
}

func substitutes(command string) bool {
	return strings.Contains(command, "$(") || strings.Contains(command, "`") || strings.Contains(command, "<(") || strings.Contains(command, ">(")
}

// globMatch matches s against a pattern where * is any text; "cmd *" also
// matches "cmd" alone.
func globMatch(pattern, s string) bool {
	if pattern == "" {
		return true
	}
	if strings.HasSuffix(pattern, " *") && s == strings.TrimSuffix(pattern, " *") {
		return true
	}
	parts := strings.Split(pattern, "*")
	if len(parts) == 1 {
		return pattern == s
	}
	if !strings.HasPrefix(s, parts[0]) {
		return false
	}
	s = s[len(parts[0]):]
	last := parts[len(parts)-1]
	for _, part := range parts[1 : len(parts)-1] {
		i := strings.Index(s, part)
		if i < 0 {
			return false
		}
		s = s[i+len(part):]
	}
	return strings.HasSuffix(s, last)
}
