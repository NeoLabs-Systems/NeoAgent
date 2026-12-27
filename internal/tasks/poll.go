package tasks

import (
	"context"
	"slices"
	"time"

	"github.com/NeoLabs-Systems/neoagent/internal/tasks/jsv"
)

const pollTickSlack = 5 * time.Second

func (r *Runtime) polledTriggerTypes() []string {
	var types []string
	for _, a := range r.adapterList {
		if a.Poll != nil && r.canPoll(a.Poll) {
			types = append(types, a.Type)
		}
	}
	return types
}

func (r *Runtime) pollInterval(p *Poll, config *jsv.Object) time.Duration {
	var mins float64
	if p.IntervalMinutes != nil {
		mins = p.IntervalMinutes(config)
	}
	if mins <= 0 {
		mins = 1
	}
	return time.Duration(mins * float64(time.Minute))
}

func (r *Runtime) claimPoll(key triggerKey, p *Poll, config *jsv.Object, now time.Time) bool {
	interval := r.pollInterval(p, config)
	r.mu.Lock()
	defer r.mu.Unlock()
	if last, ok := r.polledAt[key]; ok && now.Sub(last) < interval-pollTickSlack {
		return false
	}
	r.polledAt[key] = now
	return true
}

// canPoll reports whether the runtime has what the poll reads: the account
// tools or the web.
func (r *Runtime) canPoll(p *Poll) bool {
	if p.FetchWeb != nil {
		return r.cfg.Web != nil
	}
	return r.cfg.Integrations != nil
}

// FetchTriggerRows runs a polled adapter's fetch for the given task config.
func (r *Runtime) FetchTriggerRows(ctx context.Context, userID int64, agentID, triggerType string, config *jsv.Object, checkpoint string, now time.Time) ([]Row, error) {
	a := r.adapter(triggerType)
	if a == nil || a.Poll == nil || !r.canPoll(a.Poll) {
		return nil, nil
	}
	if a.Poll.FetchWeb != nil {
		return a.Poll.FetchWeb(ctx, r.cfg.Web, config, checkpoint, now)
	}
	return a.Poll.FetchRows(r.accountTools(ctx, userID, agentID, config), config, checkpoint, now)
}

// accountTools runs integration tools with the account a trigger's settings name.
func (r *Runtime) accountTools(ctx context.Context, userID int64, agentID string, config *jsv.Object) ToolFunc {
	scopedAgent, err := r.resolveAgent(ctx, userID, agentID)
	if err != nil {
		scopedAgent = agentID
	}
	connID := config.Val("connectionId")
	accountEmail := config.Val("accountEmail")
	return func(name string, args *jsv.Object) (any, error) {
		merged := jsv.NewObject()
		if connID != nil && connID != "" {
			merged.Set("connection_id", connID)
		}
		if jsv.Truthy(accountEmail) {
			merged.Set("account_email", accountEmail)
		}
		if args != nil {
			for _, k := range args.Keys() {
				merged.Set(k, args.Val(k))
			}
		}
		return r.cfg.Integrations.ExecuteTool(ctx, userID, scopedAgent, name, merged)
	}
}

func (r *Runtime) pendingRows(ctx context.Context, t triggerRow, p *Poll, rows []Row, now time.Time) []Row {
	checkpoint := t.Fingerprint
	mark := func(fp string) {
		if err := r.repo.markTriggered(ctx, t.ID, fp); err != nil {
			r.log.Error("mark trigger checkpoint failed", "task", t.TaskID, "trigger", t.ID, "error", err)
		}
	}

	if p.Cursor == "ordered" {
		if checkpoint != "" {
			var out []Row
			for _, row := range rows {
				if row.Fingerprint > checkpoint {
					out = append(out, row)
				}
			}
			return out
		}
		if p.Baseline == "now" {
			start := jsv.ISO(now)
			mark(start)
			var out []Row
			for _, row := range rows {
				if row.Fingerprint > start {
					out = append(out, row)
				}
			}
			return out
		}
		if len(rows) > 0 {
			mark(rows[len(rows)-1].Fingerprint)
		} else {
			mark("0")
		}
		return nil
	}

	if len(rows) == 0 {
		return nil
	}
	if checkpoint == "" {
		mark(rows[len(rows)-1].Fingerprint)
		return nil
	}
	idx := slices.IndexFunc(rows, func(row Row) bool { return row.Fingerprint == checkpoint })
	if idx >= 0 {
		return rows[idx+1:]
	}
	return rows[len(rows)-1:]
}

func (r *Runtime) pollTrigger(ctx context.Context, f firing, now time.Time) {
	task, t := f.task, f.trigger
	a := r.adapter(t.Type)
	if a == nil || a.Poll == nil {
		return
	}
	config := t.config()
	if !r.claimPoll(triggerKey{task.ID, t.ID}, a.Poll, config, now) {
		return
	}
	rows, err := r.FetchTriggerRows(ctx, task.UserID, task.AgentID.String, t.Type, config, t.Fingerprint, now)
	if err != nil {
		r.log.Error("trigger poll failed", "task", task.ID, "triggerType", t.Type, "error", err)
		return
	}
	for _, row := range r.pendingRows(ctx, t, a.Poll, rows, now) {
		if ctx.Err() != nil || r.isStopping() {
			break
		}
		if row.Silent {
			_ = r.repo.markTriggered(ctx, t.ID, row.Fingerprint)
			continue
		}
		res, err := r.fireTaskFromTrigger(ctx, t, task.UserID, Payload{
			Fingerprint: row.Fingerprint,
			Timestamp:   row.Timestamp,
			Context:     r.enriched(ctx, task.UserID, task.AgentID.String, a.Poll, config, row),
		})
		if err != nil {
			break
		}
		skipped, errText, _ := resultFields(res)
		if errText != "" {
			break
		}
		if skipped && !consumed(res) {
			if o, ok := res.(*jsv.Object); ok && o.Val("reason") != "duplicate_trigger" {
				break
			}
		}
	}
}

// enriched is what a row tells the run, with what the list it came from left out.
func (r *Runtime) enriched(ctx context.Context, userID int64, agentID string, p *Poll, config *jsv.Object, row Row) *jsv.Object {
	if p.Enrich == nil || row.Context == nil {
		return row.Context
	}
	more, err := p.Enrich(r.accountTools(ctx, userID, agentID, config), row.Context)
	if err != nil {
		r.log.Warn("trigger event could not be read in full", "error", err)
		return row.Context
	}
	return more
}

func (r *Runtime) pollTriggers(ctx context.Context) error {
	triggers, err := r.repo.listByTriggerTypes(ctx, r.polledTriggerTypes())
	if err != nil {
		return err
	}
	now := r.now()
	for _, f := range triggers {
		if ctx.Err() != nil || r.isStopping() {
			break
		}
		r.pollTrigger(ctx, f, now)
	}
	return nil
}
