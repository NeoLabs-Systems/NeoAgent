package wiring

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"os"
	"slices"
	"strings"

	"github.com/NeoLabs-Systems/neoagent/internal/agent"
	"github.com/NeoLabs-Systems/neoagent/internal/agentimport"
	"github.com/NeoLabs-Systems/neoagent/internal/agentscope"
	aimodels "github.com/NeoLabs-Systems/neoagent/internal/ai/models"
	"github.com/NeoLabs-Systems/neoagent/internal/chats"
	"github.com/NeoLabs-Systems/neoagent/internal/runtime"
)

// HeadlessRequest is one `neoagent exec` run.
type HeadlessRequest struct {
	Instruction string
	// Model is "provider/model" or "provider::model"; Provider, when set,
	// names the provider and Model is then the provider's own id (OpenRouter
	// ids contain slashes themselves).
	Model, Provider string
	AgentSlug       string
	// WorkspaceRoot is the directory the run works in.
	WorkspaceRoot string
	// Log receives progress notes for the operator (stderr).
	Log func(string)
}

// RunHeadless runs one task through the same engine entry point as the app,
// without the HTTP layer. There is deliberately no way to choose an account:
// the CLI authenticates nobody, so it only runs on an install with exactly
// one. With an isolated computer runtime the guest has no view of the host,
// so the workspace is copied in before and back after the run.
func (a *App) RunHeadless(ctx context.Context, req HeadlessRequest) (agent.Result, error) {
	logf := req.Log
	if logf == nil {
		logf = func(string) {}
	}
	userID, agentID, err := a.headlessAgent(ctx, req.AgentSlug)
	if err != nil {
		return agent.Result{}, err
	}
	selection, err := selectionFor(req.Provider, req.Model)
	if err != nil {
		return agent.Result{}, err
	}
	if selection != "" {
		if err := a.assertModelAvailable(ctx, userID, agentID, selection); err != nil {
			return agent.Result{}, err
		}
	}
	if a.engine == nil {
		return agent.Result{}, errEngineNotReady
	}
	chat, err := a.chats.Create(ctx, userID, agentID, "")
	if err != nil {
		return agent.Result{}, err
	}
	// The app shows the run in a chat of its own, named after the instruction.
	if err := a.chats.AddUserMessage(ctx, chats.Entry{UserID: userID, AgentID: agentID, ChatID: chat.ID, Content: req.Instruction, Metadata: map[string]any{"platform": "cli"}}); err != nil {
		return agent.Result{}, err
	}
	restore, err := a.lendHeadlessWorkspace(ctx, userID, req.WorkspaceRoot, logf)
	if err != nil {
		return agent.Result{}, err
	}
	// Partial output is what a grader needs most, so it comes back even when
	// the run fails.
	defer restore()
	result, err := a.engine.Run(ctx, userID, req.Instruction, agent.Options{
		AgentID: agentID, ConversationID: chat.ID, DeviceTarget: "cloud", WorkspaceRoot: req.WorkspaceRoot,
		TriggerType: "user", TriggerSource: "cli", Model: selection,
	})
	if err == nil {
		err = storeWebReply(a.chats, userID, agentID, chat.ID, result.RunID, result.Content, result.Status, result.TotalTokens, nil)
	}
	return result, err
}

// headlessAgent is the account and agent a CLI run acts as: the install's
// only account, and the agent named by slug or else its default one.
func (a *App) headlessAgent(ctx context.Context, slug string) (userID int64, agentID string, err error) {
	if userID, err = singleUser(ctx, a); err != nil {
		return 0, "", err
	}
	resolver := agentscope.Resolver{DB: a.db}
	if agentID, err = resolver.Resolve(ctx, userID, ""); err != nil {
		return 0, "", err
	}
	if slug = strings.TrimSpace(slug); slug != "" {
		err = a.db.R.QueryRowContext(ctx, `SELECT id FROM agents WHERE user_id = ? AND slug = ?`, userID, slug).Scan(&agentID)
		if errors.Is(err, sql.ErrNoRows) {
			return 0, "", fmt.Errorf("No such agent: %s", slug)
		}
	}
	return userID, agentID, err
}

// lendHeadlessWorkspace copies root into an isolated computer for a run and
// returns the copy back; on the host the run works in root itself.
func (a *App) lendHeadlessWorkspace(ctx context.Context, userID int64, root string, logf func(string)) (restore func(), err error) {
	if runtime.ParseTerminalEnv(os.Getenv("TERMINAL_ENV")) == runtime.TerminalHost {
		return func() {}, nil
	}
	return a.lendWorkspace(ctx, userID, root, logf)
}

func singleUser(ctx context.Context, a *App) (int64, error) {
	rows, err := a.db.R.QueryContext(ctx, `SELECT id FROM users ORDER BY id LIMIT 2`)
	if err != nil {
		return 0, err
	}
	defer rows.Close()
	var ids []int64
	for rows.Next() {
		var id int64
		if err := rows.Scan(&id); err != nil {
			return 0, err
		}
		ids = append(ids, id)
	}
	switch len(ids) {
	case 0:
		return 0, errors.New(`No account exists yet. Run "neoagent setup" first.`)
	case 1:
		return ids[0], rows.Err()
	}
	return 0, errors.New(`This install has more than one account, so the command line cannot tell which one to act as. Use the web or API interfaces, which authenticate.`)
}

// selectionFor turns --provider/--model into a selection id.
func selectionFor(provider, model string) (string, error) {
	provider, model = strings.TrimSpace(provider), strings.TrimSpace(model)
	switch {
	case provider != "" && model == "":
		return "", errors.New("--provider requires --model (a provider alone does not select a model).")
	case provider != "":
		return aimodels.CreateSelectionID(provider, model), nil
	case model == "" || strings.Contains(model, aimodels.SelectionSeparator):
		return model, nil
	}
	if i := strings.Index(model, "/"); i > 0 {
		return aimodels.CreateSelectionID(model[:i], model[i+1:]), nil
	}
	return model, nil
}

// assertModelAvailable fails for a model the account cannot reach: routing
// would quietly fall back to another one, and a caller that named a model
// wants that model.
func (a *App) assertModelAvailable(ctx context.Context, userID int64, agentID, selection string) error {
	models, _, err := a.models.Catalog(ctx, userID, agentID, true)
	if err != nil {
		return err
	}
	var ids []string
	for _, m := range models {
		id := m.ID
		if !strings.Contains(id, aimodels.SelectionSeparator) && m.Provider != "" && id != "" {
			id = aimodels.CreateSelectionID(m.Provider, id)
		}
		if id != "" {
			ids = append(ids, id)
		}
	}
	if slices.Contains(ids, selection) {
		return nil
	}
	shown := strings.Join(ids[:min(10, len(ids))], ", ")
	if shown == "" {
		shown = "none"
	}
	return fmt.Errorf("Model %s is not available to this account. Available: %s", selection, shown)
}

// Importer is the OpenClaw/Hermes import, reading the installations s finds.
func (a *App) Importer(s agentimport.Scanner) *agentimport.API { return a.importer.WithScanner(s) }
