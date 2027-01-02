package security

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"log/slog"
	"strings"
	"sync"
	"time"

	"github.com/google/uuid"

	"github.com/NeoLabs-Systems/neoagent/internal/agent"
	"github.com/NeoLabs-Systems/neoagent/internal/ai"
	"github.com/NeoLabs-Systems/neoagent/internal/ai/tools"
	"github.com/NeoLabs-Systems/neolabs-go/dbx"
)

const (
	approvalTimeout     = 30 * time.Second
	chatApprovalTimeout = 5 * time.Minute
	sessionGrantTTL     = 12 * time.Hour
)

// Emitter pushes events to a user's clients.
type Emitter interface {
	EmitToUser(userID int64, event string, payload any)
}

// Peer is one connected client.
type Peer interface {
	Emit(event string, args ...any) error
}

// ChatPlace is a chat an approval is asked in.
type ChatPlace struct {
	Platform, ChatID string
	IsGroup          bool
	// Routine names the routine that asks, where its chat did not start the run.
	Routine string
}

// ChatOffer is an approval put up in a chat.
type ChatOffer struct {
	ApprovalID, AgentID, Category, ToolName string
	UserID                                  int64
	Place                                   ChatPlace
	Args                                    map[string]any
	ArgOrder                                []string
	Reason, ReasonKey                       string
	ReasonParams                            map[string]string
	Timeout                                 time.Duration
}

// ChatDelivery offers approvals in chats.
type ChatDelivery interface {
	// PlaceFor is the chat where someone who may decide reads the request, nil
	// when there is none.
	PlaceFor(userID int64, agentID string, trust *agent.Trust) *ChatPlace
	Offer(o ChatOffer)
	Withdraw(approvalID string, timedOut bool)
}

type pendingApproval struct {
	result    chan string
	timer     *time.Timer
	userID    int64
	runID     string
	agentID   string
	toolName  string
	args      map[string]any
	category  string
	escalated bool
	// protected calls touch a credential file; no rule may cover them.
	protected bool
	payload   map[string]any
}

// Gate is the approval gate: it asks the owner before a call runs and waits for
// the decision, which may come from the app or a chat.
type Gate struct {
	DB        *dbx.DB
	Emitter   Emitter
	Policies  *Policies
	Describer Describer
	Log       *slog.Logger

	mu        sync.Mutex
	pending   map[string]*pendingApproval
	grants    map[string]bool
	chat      ChatDelivery
	hasClient func(userID int64) bool
}

// SetHasClient installs a check for whether a user has any connected client
// capable of answering approval prompts.
func (g *Gate) SetHasClient(fn func(userID int64) bool) {
	g.mu.Lock()
	g.hasClient = fn
	g.mu.Unlock()
}

// NewGate creates the gate and loads the session grants still in force.
func NewGate(db *dbx.DB, emitter Emitter, policies *Policies, log *slog.Logger) *Gate {
	if log == nil {
		log = slog.Default()
	}
	g := &Gate{DB: db, Emitter: emitter, Policies: policies, Describer: Describer{DB: db}, Log: log, pending: map[string]*pendingApproval{}, grants: map[string]bool{}}
	ctx := context.Background()
	if _, err := db.W.ExecContext(ctx, `DELETE FROM approval_session_grants WHERE expires_at <= datetime('now')`); err != nil {
		log.Warn("Failed to load session grants", "error", err)
		return g
	}
	rows, err := db.R.QueryContext(ctx, `SELECT user_id, run_id, tool_name FROM approval_session_grants WHERE expires_at > datetime('now')`)
	if err != nil {
		return g
	}
	defer rows.Close()
	for rows.Next() {
		var userID int64
		var runID, tool string
		if rows.Scan(&userID, &runID, &tool) == nil {
			g.grants[grantKey(userID, runID, tool)] = true
		}
	}
	return g
}

// SetChatDelivery installs the chat approvals.
func (g *Gate) SetChatDelivery(c ChatDelivery) {
	g.mu.Lock()
	g.chat = c
	g.mu.Unlock()
}

func grantKey(userID int64, runID, tool string) string {
	return fmt.Sprintf("%d:%s:%s", userID, runID, tool)
}

func (g *Gate) emit(userID int64, event string, payload any) {
	if g.Emitter != nil {
		g.Emitter.EmitToUser(userID, event, payload)
	}
}

// IsPending says whether an approval still waits.
func (g *Gate) IsPending(id string) bool {
	g.mu.Lock()
	defer g.mu.Unlock()
	_, ok := g.pending[id]
	return ok
}

// HasSessionGrant says whether the owner allowed a tool for the rest of a run.
func (g *Gate) HasSessionGrant(userID int64, runID, tool string) bool {
	g.mu.Lock()
	defer g.mu.Unlock()
	return g.grants[grantKey(userID, runID, tool)]
}

func (g *Gate) setStatus(id, status, scope string) {
	var scopeValue any
	if scope != "" {
		scopeValue = scope
	}
	_, _ = g.DB.W.Exec(`UPDATE pending_approvals SET status = ?, scope = COALESCE(?, scope),
		decided_at = CASE WHEN ? = 'pending' THEN decided_at ELSE COALESCE(decided_at, datetime('now')) END, updated_at = datetime('now') WHERE id = ?`,
		status, scopeValue, status, id)
}

// logDecision records an answer; by is "owner" or "smart" (the fast model).
func (g *Gate) logDecision(userID int64, runID, tool string, args map[string]any, decision, scope, by string) {
	encoded, _ := json.Marshal(args)
	if _, err := g.DB.W.Exec(`INSERT INTO tool_approval_log (id, user_id, run_id, tool_name, tool_args_json, decision, scope, decided_by) VALUES (?, ?, ?, ?, ?, ?, ?, ?)`,
		uuid.NewString(), userID, runID, tool, string(encoded), decision, scope, by); err != nil {
		g.Log.Warn("Failed to log approval decision", "error", err)
	}
}

// ApprovalRequest is a call that needs the owner.
type ApprovalRequest struct {
	UserID            int64
	RunID, AgentID    string
	TriggerSource     string
	ToolName          string
	Args              map[string]any
	ArgOrder          []string
	Reason, ReasonKey string
	ReasonParams      map[string]string
	Trust             *agent.Trust
	// Protected says the call touches a credential file.
	Protected bool
	// SmartReviewed says the agent's fast model looked at the call first and
	// was not sure enough to allow it.
	SmartReviewed bool
}

// Request emits tool:approval_required and waits for a decision: "approved",
// "denied", "timeout", "expired" or "no_approver".
func (g *Gate) Request(ctx context.Context, req ApprovalRequest) string {
	id := uuid.NewString()
	g.mu.Lock()
	chat := g.chat
	hasClient := g.hasClient
	g.mu.Unlock()
	var place *ChatPlace
	if chat != nil {
		place = chat.PlaceFor(req.UserID, req.AgentID, req.Trust)
	}
	if place == nil && req.TriggerSource != "acp" && hasClient != nil && !hasClient(req.UserID) {
		args := req.Args
		if args == nil {
			args = map[string]any{}
		}
		g.logDecision(req.UserID, req.RunID, req.ToolName, args, "denied", "once", "no_approver")
		return "no_approver"
	}
	timeout := approvalTimeout
	if place != nil {
		timeout = chatApprovalTimeout
	}
	expires := time.Now().Add(timeout).UTC().Format("2006-01-02T15:04:05.000Z")
	category := g.Policies.Catalog.CategoryFor(req.ToolName, req.Args)
	if category == "" {
		category = "unknown"
	}
	args := req.Args
	if args == nil {
		args = map[string]any{}
	}
	encoded, _ := json.Marshal(args)
	var runID any
	if req.RunID != "" {
		runID = req.RunID
	}
	copy := g.Describer.Describe(ctx, req.UserID, req.AgentID, req.ToolName, args, req.ArgOrder, category, req.Reason, req.ReasonKey, req.ReasonParams)
	reason := any(nil)
	if copy.Reason != "" {
		reason = copy.Reason
	} else if req.Reason != "" {
		reason = req.Reason
	}
	nullable := func(s string) any {
		if s == "" {
			return nil
		}
		return s
	}
	payload := map[string]any{"approvalId": id, "runId": runID, "conversationId": nullable(g.conversationOf(req.RunID)), "agentId": nullable(req.AgentID), "toolName": req.ToolName, "toolArgs": args, "category": category,
		"expiresAt": expires, "reason": reason, "title": nullable(copy.Title), "action": nullable(copy.Action), "detail": nullable(copy.Detail),
		"protected": req.Protected, "smartReviewed": req.SmartReviewed, "suggestedPattern": SuggestPattern(args)}
	entry := &pendingApproval{result: make(chan string, 1), userID: req.UserID, runID: req.RunID, agentID: req.AgentID, toolName: req.ToolName, args: args,
		category: category, escalated: req.Reason != "", protected: req.Protected, payload: payload}
	entry.timer = time.AfterFunc(timeout, func() {
		g.mu.Lock()
		_, still := g.pending[id]
		delete(g.pending, id)
		g.mu.Unlock()
		if !still {
			return
		}
		g.setStatus(id, "timeout", "once")
		if chat != nil {
			chat.Withdraw(id, true)
		}
		g.emit(req.UserID, "tool:approval_resolved", map[string]any{"approvalId": id, "decision": "timeout"})
		g.logDecision(req.UserID, req.RunID, req.ToolName, args, "timeout", "once", "owner")
		entry.result <- "timeout"
	})
	// The waiter exists before the row and the event do, so a decision that
	// arrives at once is never lost.
	g.mu.Lock()
	g.pending[id] = entry
	g.mu.Unlock()
	_, _ = g.DB.W.Exec(`INSERT INTO pending_approvals (id, user_id, run_id, tool_name, tool_args_json, category, status, expires_at, updated_at)
		VALUES (?, ?, ?, ?, ?, ?, 'pending', ?, datetime('now'))`, id, req.UserID, runID, req.ToolName, string(encoded), category, expires)
	g.emit(req.UserID, "tool:approval_required", payload)
	if place != nil {
		go chat.Offer(ChatOffer{ApprovalID: id, UserID: req.UserID, AgentID: req.AgentID, Place: *place, Category: category, ToolName: req.ToolName,
			Args: args, ArgOrder: req.ArgOrder, Reason: req.Reason, ReasonKey: req.ReasonKey, ReasonParams: req.ReasonParams, Timeout: timeout})
	}
	select {
	case decision := <-entry.result:
		return decision
	case <-ctx.Done():
		// The run was paused or stopped while it waited; the approval expires.
		g.expire(id, "Approval expired because the run was interrupted.")
		return "expired"
	}
}

func (g *Gate) expire(id, reason string) {
	g.mu.Lock()
	entry, ok := g.pending[id]
	delete(g.pending, id)
	chat := g.chat
	g.mu.Unlock()
	if !ok {
		return
	}
	entry.timer.Stop()
	g.setStatus(id, "expired", "once")
	if chat != nil {
		chat.Withdraw(id, false)
	}
	g.emit(entry.userID, "tool:approval_resolved", map[string]any{"approvalId": id, "decision": "expired", "reason": reason})
	g.logDecision(entry.userID, entry.runID, entry.toolName, entry.args, "timeout", "once", "owner")
	entry.result <- "expired"
}

// Shutdown expires every waiting approval.
func (g *Gate) Shutdown() {
	g.mu.Lock()
	ids := make([]string, 0, len(g.pending))
	for id := range g.pending {
		ids = append(ids, id)
	}
	g.mu.Unlock()
	for _, id := range ids {
		g.expire(id, "Approval expired because the server restarted.")
	}
}

// conversationOf is the conversation a run works in; a sub-agent works in the
// one of the run that started it.
func (g *Gate) conversationOf(runID string) string {
	var id sql.NullString
	_ = g.DB.R.QueryRow(`SELECT COALESCE(r.conversation_id, parent.conversation_id) FROM agent_runs r
		LEFT JOIN agent_runs parent ON parent.id = r.parent_run_id WHERE r.id = ?`, runID).Scan(&id)
	return id.String
}

// OfferPending re-sends the approvals still waiting on a user to a client that
// just connected.
func (g *Gate) OfferPending(peer Peer, userID int64) {
	now := time.Now()
	g.mu.Lock()
	var payloads []map[string]any
	for _, entry := range g.pending {
		if entry.userID != userID {
			continue
		}
		if t, err := time.Parse("2006-01-02T15:04:05.000Z", entry.payload["expiresAt"].(string)); err == nil && !t.After(now) {
			continue
		}
		payloads = append(payloads, entry.payload)
	}
	g.mu.Unlock()
	for _, p := range payloads {
		_ = peer.Emit("tool:approval_required", p)
	}
}

// Decided is the call a decision answered.
type Decided struct {
	RunID, ToolName string
	Args            map[string]any
}

func (g *Gate) settle(id string, entry *pendingApproval, decision, scope string) {
	entry.timer.Stop()
	g.setStatus(id, decision, scope)
	g.mu.Lock()
	chat := g.chat
	g.mu.Unlock()
	if chat != nil {
		chat.Withdraw(id, false)
	}
	g.logDecision(entry.userID, entry.runID, entry.toolName, entry.args, decision, scope, "owner")
	g.emit(entry.userID, "tool:approval_resolved", map[string]any{"approvalId": id, "decision": decision})
	entry.result <- decision
}

// Decision is the owner's answer to an approval, from the app, a chat or ACP.
type Decision struct {
	ID       string
	UserID   int64
	Decision string
	// Scope is once, session (the rest of the run) or always (a saved rule).
	Scope string
	// Pattern narrows the rule "always" saves; nil saves SuggestPattern.
	Pattern *string
	// AllAgents saves the rule for every agent instead of the run's agent.
	AllAgents bool
}

// Decide applies the owner's decision; nil when nothing was pending. "always"
// saves an allow rule, which also answers the waiting calls it covers. A call
// that touches a protected file is never covered by a rule, so "always" on it
// only lasts the run.
func (g *Gate) Decide(ctx context.Context, d Decision) *Decided {
	g.mu.Lock()
	entry, ok := g.pending[d.ID]
	if !ok || entry.userID != d.UserID {
		g.mu.Unlock()
		return nil
	}
	delete(g.pending, d.ID)
	g.mu.Unlock()
	decision, scope := d.Decision, d.Scope
	if decision != "approved" {
		decision = "denied"
	}
	if scope != "session" && scope != "always" {
		scope = "once"
	}
	if scope == "always" && entry.protected {
		scope = "session"
	}
	var rule *Rule
	if decision == "approved" && scope == "always" {
		draft := Rule{Effect: "allow", Tool: entry.toolName, Pattern: SuggestPattern(entry.args)}
		if d.Pattern != nil {
			draft.Pattern = *d.Pattern
		}
		if !d.AllAgents {
			draft.AgentID = entry.agentID
		}
		saved, err := g.Policies.Rules().Add(ctx, d.UserID, draft)
		if err != nil {
			g.Log.Warn("Failed to save always-allow rule", "error", err)
			scope = "session"
		} else {
			rule = &saved
		}
	}
	wide := decision == "approved" && scope != "once"
	if wide {
		g.grant(d.UserID, entry.runID, entry.toolName)
	}
	g.settle(d.ID, entry, decision, scope)
	// A wider answer also settles the parallel calls still waiting that it covers.
	if wide {
		g.mu.Lock()
		covered := map[string]*pendingApproval{}
		for otherID, other := range g.pending {
			if other.userID != d.UserID {
				continue
			}
			sameTool := other.runID == entry.runID && other.toolName == entry.toolName
			byRule := rule != nil && !other.escalated && !other.protected && other.toolName == rule.Tool &&
				(rule.AgentID == "" || rule.AgentID == other.agentID) && rulePatternCovers(rule.Pattern, other.args)
			if sameTool || byRule {
				covered[otherID] = other
				delete(g.pending, otherID)
			}
		}
		g.mu.Unlock()
		for otherID, other := range covered {
			g.settle(otherID, other, "approved", scope)
		}
	}
	return &Decided{RunID: entry.runID, ToolName: entry.toolName, Args: entry.args}
}

func (g *Gate) grant(userID int64, runID, tool string) {
	g.mu.Lock()
	g.grants[grantKey(userID, runID, tool)] = true
	g.mu.Unlock()
	_, _ = g.DB.W.Exec(`INSERT INTO approval_session_grants (user_id, run_id, tool_name, expires_at, updated_at) VALUES (?, ?, ?, ?, datetime('now'))
		ON CONFLICT(user_id, run_id, tool_name) DO UPDATE SET expires_at = excluded.expires_at, updated_at = excluded.updated_at`,
		userID, runID, tool, time.Now().Add(sessionGrantTTL).UTC().Format("2006-01-02T15:04:05.000Z"))
}

// rulePatternCovers says whether one allow pattern alone allows a call.
func rulePatternCovers(pattern string, args map[string]any) bool {
	if pattern == "" {
		return true
	}
	subject, shell := callSubject(args)
	if subject == "" || (shell && substitutes(subject)) {
		return false
	}
	if !shell {
		return globMatch(pattern, subject)
	}
	for _, segment := range shellSegments(subject) {
		if !globMatch(pattern, segment) {
			return false
		}
	}
	return true
}

// StoredStatus is the stored status of an approval ("" when none).
func (g *Gate) StoredStatus(ctx context.Context, id string, userID int64) string {
	var status string
	_ = g.DB.R.QueryRowContext(ctx, `SELECT status FROM pending_approvals WHERE id = ? AND user_id = ?`, id, userID).Scan(&status)
	return status
}

// ── The policy gate of one run ──────────────────────────────────────────────

// Reviewer is the agent's fast model, which settles approval prompts in
// smart mode.
type Reviewer interface {
	// Approves says the call is clearly safe to run without asking the owner;
	// false when the model is unsure, off or unavailable.
	Approves(ctx context.Context, r *agent.Run, tool, category string, args map[string]any) bool
}

// maxConsecutiveDenials is how many gated calls in a row may be refused
// before the run stops asking and has to talk to the owner instead.
const maxConsecutiveDenials = 3

// Guard builds the run gates: delegation, agent restriction, deny rules,
// category policy, trust review, protected files, allow rules and approval,
// in that order. A check that cannot decide blocks.
type Guard struct {
	DB        *dbx.DB
	Policies  *Policies
	Approvals *Gate
	Registry  *tools.Registry
	// Reviewer answers in smart mode; nil leaves every prompt to the owner.
	Reviewer Reviewer
	// HostTerminal reports that commands run on the server itself, where nothing
	// else stands between content a run read and the machine.
	HostTerminal func() bool
	// WorkspaceBusy says a sub-agent of the run is changing the workspace.
	WorkspaceBusy func(runID string) bool
	Log           *slog.Logger
}

// Gate is the ai.Gate of a run.
func (g *Guard) Gate(r *agent.Run) ai.Gate {
	if g.Log == nil {
		g.Log = slog.Default()
	}
	return &runGate{g: g, r: r}
}

type runGate struct {
	g *Guard
	r *agent.Run

	mu sync.Mutex
	// denials counts the gated calls refused in a row.
	denials int
}

func (rg *runGate) tripped() bool {
	rg.mu.Lock()
	defer rg.mu.Unlock()
	return rg.denials >= maxConsecutiveDenials
}

func (rg *runGate) count(refused bool) {
	rg.mu.Lock()
	defer rg.mu.Unlock()
	if refused {
		rg.denials++
	} else {
		rg.denials = 0
	}
}

func (rg *runGate) WorkspaceBusy(s *ai.Session) bool {
	return rg.g.WorkspaceBusy != nil && rg.g.WorkspaceBusy(rg.r.ID)
}

func argOrder(call ai.Call) []string {
	raw := call.Raw.Function.Arguments
	dec := json.NewDecoder(strings.NewReader(raw))
	var out []string
	if t, err := dec.Token(); err != nil || t != json.Delim('{') {
		return nil
	}
	depth := 0
	expectKey := true
	for dec.More() || depth > 0 {
		t, err := dec.Token()
		if err != nil {
			break
		}
		switch v := t.(type) {
		case json.Delim:
			if v == '{' || v == '[' {
				depth++
			} else {
				depth--
			}
			if depth == 0 {
				expectKey = true
			}
		case string:
			if depth == 0 && expectKey {
				out = append(out, v)
				expectKey = false
				continue
			}
			if depth == 0 {
				expectKey = true
			}
		default:
			if depth == 0 {
				expectKey = true
			}
		}
	}
	return out
}

func (rg *runGate) publish(s *ai.Session, payload map[string]any) {
	if s != nil && s.Env.Journal != nil {
		s.Env.Journal.Publish("permission_decision", payload)
	}
}

// readsOwnAccount: a tool an integration declares as reading (one people add
// themselves can only declare a GET request that way). It changes nothing and the owner connected the account to have it read, so it
// asks only when the owner chose to be asked, or once the run read something
// from outside those accounts, which could be what wants to see them. Raw API
// requests are not covered (some services take writes over GET), nor are MCP
// servers, whose declarations are their own.
func readsOwnAccount(meta tools.Meta, trust *agent.Trust) bool {
	return !meta.Known && meta.Group == "integration" && meta.Access == "read" && !trust.ReadOutside()
}

// BeforeToolCall runs the security checks of a call.
func (rg *runGate) BeforeToolCall(ctx context.Context, s *ai.Session, call ai.Call, meta tools.Meta) (block bool, reason string) {
	g, r := rg.g, rg.r
	name, args := call.Name, call.Arguments
	if args == nil {
		args = map[string]any{}
	}
	trust := r.Trust()
	category := g.Policies.Catalog.CategoryFor(name, args)
	decision, by, approved := "allow", "", false
	gated := false
	defer func() {
		if gated {
			rg.count(block)
		}
		if category != "" || block || by != "" {
			if block {
				decision = "deny"
			}
			who := by
			if who == "" {
				if approved {
					who = "owner_approval"
				} else {
					who = "policy"
				}
			}
			var cat any
			if category != "" {
				cat = category
			}
			rg.publish(s, map[string]any{"tool": name, "category": cat, "decision": decision, "by": who, "tainted": trust.Tainted()})
		}
	}()
	// A safe tool has no policy to pass, but who steers the run and what it has
	// read still decide whether the call needs the owner.
	review := ReviewCall(g.Registry, name, args, category, trust)
	if review == nil && g.Policies.Catalog.Safe(name) {
		return false, ""
	}
	userID := r.UserID
	// Delegation: categories a manager took away; the user's own mode cannot lift it.
	if category != "" && !Permitted(ctx, g.DB, userID, category) {
		by = "delegation"
		g.Log.Info("Blocked tool by delegation", "tool", name, "user", userID, "category", category)
		return true, fmt.Sprintf(`The tool "%s" is turned off for this account by the person who manages it. The user cannot change this in their own settings; only their manager can.`, name)
	}
	restriction := agent.RestrictionForRun(ctx, g.DB, userID, r.AgentID, r.ID, category)
	if restriction == "deny" {
		by = "agent_restriction"
		return true, fmt.Sprintf(`This agent may not use "%s". The user set that in the agent's settings, so do not try to get around it; say what you would have done instead.`, name)
	}
	rule := g.Policies.Rules().Match(ctx, userID, r.AgentID, name, args)
	if rule == "deny" {
		by, gated = "rule", true
		return true, fmt.Sprintf(`The user has a rule that denies this "%s" call. Do not try to get around it; say what you would have done instead.`, name)
	}
	mode := g.Policies.Mode(ctx, userID, r.AgentID)
	policy := "allow"
	if category != "" {
		policy = g.Policies.Policy(ctx, userID, name, args)
		if policy == "require_approval" && readsOwnAccount(meta, trust) {
			if chosen, err := g.Policies.chosenPolicy(ctx, userID, category); err == nil && chosen == "" {
				policy = "allow"
			}
		}
	}
	if policy == "deny" && mode != ModeOff && rule != "allow" {
		by, gated = "policy", true
		return true, fmt.Sprintf(`The tool "%s" is disabled by your security policy. To use it, go to Settings → Permissions and set the category to "Allow" or "Ask me".`, name)
	}
	noBoundary := g.HostTerminal != nil && g.HostTerminal()
	var escalation *Review
	if review != nil && (review.Kind == "audience" || mode != ModeOff || noBoundary) {
		escalation = review
	}
	protected := touchesProtected(category, args)
	agentAsks := restriction == "require_approval"
	if escalation == nil && !agentAsks && !protected {
		if mode == ModeOff || rule == "allow" || policy != "require_approval" {
			return false, ""
		}
	}
	if g.Approvals.HasSessionGrant(userID, r.ID, name) {
		return false, ""
	}
	gated = true
	if rg.tripped() {
		by = "denial_limit"
		return true, fmt.Sprintf(`The last %d calls that needed the user's approval were refused, so "%s" was not asked for. Stop using tools that need approval and ask the user how they want to proceed.`, maxConsecutiveDenials, name)
	}
	smart := mode == ModeSmart && escalation == nil && !agentAsks && !protected && g.Reviewer != nil
	if smart && g.Reviewer.Approves(ctx, r, name, category, args) {
		by = "smart_review"
		g.Approvals.logDecision(userID, r.ID, name, args, "approved", "once", "smart")
		return false, ""
	}
	req := ApprovalRequest{UserID: userID, RunID: r.ID, AgentID: r.AgentID, TriggerSource: r.TriggerSource, ToolName: name, Args: args, ArgOrder: argOrder(call), Trust: trust,
		Protected: protected, SmartReviewed: smart}
	if escalation != nil {
		req.Reason, req.ReasonKey, req.ReasonParams = escalation.Reason, escalation.ReasonKey, escalation.ReasonParams
	}
	g.Log.Info("Requesting approval", "tool", name, "run", r.ID)
	switch result := g.Approvals.Request(ctx, req); result {
	case "approved":
		approved = true
		return false, ""
	case "no_approver":
		by = "no_approver"
		return true, fmt.Sprintf(`"%s" requires the user's approval, but no client or chat is connected to answer approval prompts right now. Do not try other tools that require approval; report what you could not run and why.`, name)
	case "expired":
		by, gated = "approval_expired", false
		return true, fmt.Sprintf(`Approval for "%s" expired because the server restarted or the run was interrupted. Do not retry unless the user explicitly asks you to try again.`, name)
	case "timeout":
		by = "approval_timeout"
		return true, fmt.Sprintf(`Approval for "%s" timed out — the user did not respond in time. Do not retry unless the user explicitly asks you to try again.`, name)
	default:
		by = "user_denied"
		return true, fmt.Sprintf(`The user denied the use of "%s". Do not retry this tool call in this run.`, name)
	}
}
