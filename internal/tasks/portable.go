package tasks

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"slices"

	"github.com/NeoLabs-Systems/neoagent/internal/tasks/jsv"
)

// A portable routine is a routine without what ties it to one account: its
// name, trigger and task settings, in the shape CreateTask takes. Plugins
// carry them, and exporting a setup writes them. The account a trigger needs
// is found again where the routine is installed, and every routine arrives
// switched off, for the person to look at before it runs.

// portableTaskKeys are the task settings a routine carries; the rest of a
// task config is where it reports or its loop state.
var portableTaskKeys = []string{"prompt", "model", "until", "checks", "allowMultipleMessages", "loopBudget"}

// accountKeys are the trigger settings that name one account.
var accountKeys = []string{"connectionId", "accountEmail"}

// maxPortableRoutines bounds the routines one package installs.
const maxPortableRoutines = 50

// Routine plan statuses.
const (
	PlanReady        = "ready"
	PlanNeedsAccount = "needs_account"
	PlanExists       = "exists"
	PlanInvalid      = "invalid"
	// After SyncRoutines: created now, or installed before and kept.
	PlanInstalled = "installed"
	PlanKept      = "kept"
)

// RoutinePlan is what installing one portable routine would do.
type RoutinePlan struct {
	Name        string `json:"name"`
	TriggerType string `json:"triggerType"`
	Summary     string `json:"summary,omitempty"`
	// Status is ready, needs_account (connect ProviderKey/AppKey first),
	// exists (a routine of this name is already there) or invalid.
	Status      string `json:"status"`
	Reason      string `json:"reason,omitempty"`
	ProviderKey string `json:"providerKey,omitempty"`
	AppKey      string `json:"appKey,omitempty"`
}

// ExportRoutines writes an agent's routines as portable routines. Private
// check-ins belong to one chat and stay behind.
func (r *Runtime) ExportRoutines(ctx context.Context, userID int64, agentID string) ([]json.RawMessage, error) {
	agentID, err := r.resolveAgent(ctx, userID, agentID)
	if err != nil {
		return nil, err
	}
	rows, err := r.repo.listForAgent(ctx, userID, agentID, r.isMain(ctx, userID, agentID))
	if err != nil {
		return nil, err
	}
	out := []json.RawMessage{}
	for _, row := range slices.Backward(rows) {
		taskConfig := asObject(row.TaskConfig)
		if taskConfig.Val("checkInHere") == true {
			continue
		}
		portable := jsv.NewObject()
		for _, k := range portableTaskKeys {
			if v, ok := taskConfig.Get(k); ok && v != nil {
				portable.Set(k, v)
			}
		}
		triggerConfig := asObject(row.TriggerConfig)
		for _, k := range accountKeys {
			triggerConfig.Delete(k)
		}
		out = append(out, json.RawMessage(jsv.Stringify(jsv.NewObject().Set("name", row.Name).
			Set("triggerType", orString(row.TriggerType.String, "schedule")).Set("triggerConfig", triggerConfig).
			Set("taskConfig", portable))))
	}
	return out, nil
}

// PlanRoutines tells what installing portable routines would do, without
// installing anything.
func (r *Runtime) PlanRoutines(ctx context.Context, userID int64, agentID string, routines []json.RawMessage) ([]RoutinePlan, error) {
	agentID, names, err := r.routineNames(ctx, userID, agentID, nil)
	if err != nil {
		return nil, err
	}
	plans := make([]RoutinePlan, len(routines))
	for i, raw := range routines {
		plans[i], _ = r.planRoutine(ctx, userID, agentID, raw, names)
	}
	return plans, nil
}

// SyncRoutines installs portable routines as a package's: owned are the ids
// of the routines it installed before. An owned routine still in the list (by
// name) is kept as the person left it, one that left the list is deleted, and
// a new one is created switched off when it is ready. It answers the ids the
// package owns now and what became of each routine.
func (r *Runtime) SyncRoutines(ctx context.Context, userID int64, agentID string, owned []int64, routines []json.RawMessage) ([]int64, []RoutinePlan, error) {
	if len(routines) > maxPortableRoutines {
		return nil, nil, fmt.Errorf("A package installs at most %d routines.", maxPortableRoutines)
	}
	agentID, names, err := r.routineNames(ctx, userID, agentID, owned)
	if err != nil {
		return nil, nil, err
	}
	ownedByName := map[string]int64{}
	for _, id := range owned {
		if row, err := r.repo.get(ctx, id, userID); err != nil {
			return nil, nil, err
		} else if row != nil {
			ownedByName[row.Name] = id
		}
	}
	kept := []int64{}
	plans := make([]RoutinePlan, len(routines))
	for i, raw := range routines {
		plan, input := r.planRoutine(ctx, userID, agentID, raw, names)
		if id, ok := ownedByName[plan.Name]; ok {
			kept = append(kept, id)
			delete(ownedByName, plan.Name)
			plan.Status, plan.Reason = PlanKept, ""
		} else if plan.Status == PlanReady {
			created, err := r.CreateTask(ctx, userID, agentID, input)
			if err != nil {
				return nil, nil, err
			}
			kept = append(kept, int64(jsv.Number(created.Val("id"))))
			names[plan.Name] = true
			plan.Status = PlanInstalled
		}
		plans[i] = plan
	}
	for _, id := range ownedByName {
		if err := r.DeleteTask(ctx, id, userID); err != nil && !errors.Is(err, errTaskNotFound) {
			return nil, nil, err
		}
	}
	return kept, plans, nil
}

// RemoveRoutines deletes routines a package installed; one the person already
// deleted is no error.
func (r *Runtime) RemoveRoutines(ctx context.Context, userID int64, ids []int64) error {
	for _, id := range ids {
		if err := r.DeleteTask(ctx, id, userID); err != nil && !errors.Is(err, errTaskNotFound) {
			return err
		}
	}
	return nil
}

// ExistingRoutines are the ids that still name one of the person's routines.
func (r *Runtime) ExistingRoutines(ctx context.Context, userID int64, ids []int64) ([]int64, error) {
	out := []int64{}
	for _, id := range ids {
		row, err := r.repo.get(ctx, id, userID)
		if err != nil {
			return nil, err
		}
		if row != nil {
			out = append(out, id)
		}
	}
	return out, nil
}

// routineNames resolves the agent and the names of its routines, leaving out
// those of the given ids.
func (r *Runtime) routineNames(ctx context.Context, userID int64, agentID string, except []int64) (string, map[string]bool, error) {
	agentID, err := r.resolveAgent(ctx, userID, agentID)
	if err != nil {
		return "", nil, err
	}
	rows, err := r.repo.listForAgent(ctx, userID, agentID, r.isMain(ctx, userID, agentID))
	if err != nil {
		return "", nil, err
	}
	names := map[string]bool{}
	for _, row := range rows {
		if !slices.Contains(except, row.ID) {
			names[row.Name] = true
		}
	}
	return agentID, names, nil
}

// planRoutine checks one portable routine as CreateTask would, after finding
// the account its trigger needs; input is what creating it takes.
func (r *Runtime) planRoutine(ctx context.Context, userID int64, agentID string, raw json.RawMessage, names map[string]bool) (RoutinePlan, *jsv.Object) {
	decoded, err := jsv.Decode(raw)
	routine, ok := decoded.(*jsv.Object)
	if err != nil || !ok {
		return RoutinePlan{Status: PlanInvalid, Reason: "Not a routine object."}, nil
	}
	plan := RoutinePlan{Name: jsv.Trim(jsv.Text(routine.Val("name"))), TriggerType: jsv.Trim(jsv.Text(routine.Val("triggerType")))}
	triggerConfig := asObject(routine.Val("triggerConfig"))
	for _, k := range accountKeys {
		triggerConfig.Delete(k)
	}
	input := jsv.NewObject().Set("name", plan.Name).Set("triggerType", plan.TriggerType).
		Set("triggerConfig", triggerConfig).Set("taskConfig", portableConfig(routine.Val("taskConfig"))).Set("enabled", false)

	if a := r.adapter(plan.TriggerType); a != nil && a.ProviderKey+a.ProviderPrefix != "" {
		plan.ProviderKey, plan.AppKey = a.ProviderKey, a.AppKey
		if a.ProviderPrefix != "" {
			plan.ProviderKey = jsv.Trim(jsv.Text(triggerConfig.Val("provider")))
		}
		id, err := r.connectionFor(ctx, userID, agentID, plan.ProviderKey, plan.AppKey)
		if err != nil {
			plan.Status, plan.Reason = PlanInvalid, err.Error()
			return plan, nil
		}
		if id == 0 {
			plan.Status = PlanNeedsAccount
			return plan, nil
		}
		triggerConfig.Set("connectionId", float64(id))
	}
	normalized, err := r.normalizeTaskInput(ctx, userID, input, agentID, nil)
	if err != nil {
		plan.Status, plan.Reason = PlanInvalid, err.Error()
		return plan, nil
	}
	plan.Summary = r.summarizeTrigger(normalized.TriggerType, normalized.TriggerConfig)
	if names[plan.Name] {
		plan.Status = PlanExists
		return plan, nil
	}
	plan.Status = PlanReady
	return plan, input
}

// portableConfig keeps the task settings a routine may carry.
func portableConfig(v any) *jsv.Object {
	in, out := asObject(v), jsv.NewObject()
	for _, k := range portableTaskKeys {
		if val, ok := in.Get(k); ok {
			out.Set(k, val)
		}
	}
	return out
}

// connectionFor is the agent's first connected account of a provider's app, 0
// when there is none.
func (r *Runtime) connectionFor(ctx context.Context, userID int64, agentID, providerKey, appKey string) (int64, error) {
	var id int64
	err := r.cfg.DB.W.QueryRowContext(ctx, `SELECT id FROM integration_connections
		WHERE user_id = ? AND agent_id = ? AND provider_key = ? AND app_key = ? AND status = 'connected' ORDER BY id LIMIT 1`,
		userID, agentID, providerKey, appKey).Scan(&id)
	if errors.Is(err, sql.ErrNoRows) {
		return 0, nil
	}
	return id, err
}
