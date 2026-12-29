package tasks

import (
	"context"
	"embed"
	"encoding/json"
	"fmt"
	"maps"
	"net/http"
	"strings"
	"sync"

	"github.com/NeoLabs-Systems/neoagent/internal/tasks/jsv"
	"github.com/NeoLabs-Systems/neolabs-go/httpx"
	"github.com/NeoLabs-Systems/neolabs-go/publicerr"
)

// The blocks are what a routine is put together from: the triggers with their
// settings, and the kinds of conditions. Editors and agents read them here
// instead of knowing any trigger themselves, so a new trigger is one adapter,
// one entry in blocks/blocks.json and its texts in blocks/texts. The triggers
// of custom integrations join by themselves.

//go:embed blocks
var blockFiles embed.FS

// BlockChoice is one value to pick from.
type BlockChoice struct {
	Value string `json:"value"`
	Label string `json:"label"`
	// TriggerOnly choices make no sense in a condition on the present state.
	TriggerOnly bool `json:"triggerOnly,omitempty"`
}

// BlockField is one setting of a block.
type BlockField struct {
	// Key is where the setting goes; "params.x" is x in the params object.
	Key   string `json:"key"`
	Label string `json:"label"`
	// Kind is text (when empty), number, toggle, list, choice, task or value:
	// the path of a value in what the trigger finds.
	Kind        string        `json:"kind,omitempty"`
	Helper      string        `json:"helper,omitempty"`
	Required    bool          `json:"required,omitempty"`
	Default     any           `json:"default,omitempty"`
	Choices     []BlockChoice `json:"choices,omitempty"`
	TriggerOnly bool          `json:"triggerOnly,omitempty"`
}

// BlockEventValue is a value of a trigger's event that a condition can test.
type BlockEventValue struct {
	Path  string `json:"path"`
	Label string `json:"label"`
	Kind  string `json:"kind,omitempty"`
}

// BlockState names a trigger where it serves as a condition.
type BlockState struct {
	Label       string `json:"label"`
	Description string `json:"description"`
}

// BlockAccount is a connected account a trigger can use.
type BlockAccount struct {
	ID    int64  `json:"id"`
	Label string `json:"label"`
}

// TriggerBlock is one trigger on offer.
type TriggerBlock struct {
	// Key tells blocks of the same type apart.
	Key         string `json:"key"`
	Type        string `json:"type"`
	Section     string `json:"section"`
	Label       string `json:"label"`
	Description string `json:"description"`
	Icon        string `json:"icon"`
	ProviderKey string `json:"providerKey,omitempty"`
	AppKey      string `json:"appKey,omitempty"`
	// Accounts are the accounts to choose from when it needs one.
	Accounts []BlockAccount `json:"accounts,omitempty"`
	// Available: nothing has to be connected first.
	Available bool `json:"available"`
	// ByAgent triggers are set up by the agent, not in the editor.
	ByAgent bool `json:"byAgent,omitempty"`
	// Fixed settings belong to the block and are stored as they are.
	Fixed  map[string]any    `json:"fixed,omitempty"`
	Fields []BlockField      `json:"fields,omitempty"`
	Event  []BlockEventValue `json:"event,omitempty"`
	State  *BlockState       `json:"state,omitempty"`
	// ConfigHint is for the agent, which writes the settings itself.
	ConfigHint string `json:"-"`
}

// ConditionBlock is one kind of condition on offer.
type ConditionBlock struct {
	Kind        string `json:"kind"`
	Label       string `json:"label"`
	Description string `json:"description"`
	Icon        string `json:"icon"`
}

// Blocks is everything a routine can be put together from.
type Blocks struct {
	Triggers   []TriggerBlock   `json:"triggers"`
	Conditions []ConditionBlock `json:"conditions"`
}

// CustomTrigger is a trigger an integration somebody added brings.
type CustomTrigger struct {
	ProviderKey, Integration string
	ID, Label, Description   string
	IntervalMinutes          int
	Parameters               []CustomParameter
}

// CustomParameter is a setting of a custom trigger; Type is its JSON schema type.
type CustomParameter struct {
	ID, Label, Type, Description string
	Required                     bool
	Choices                      []string
}

var blockTexts = sync.OnceValue(func() map[string]map[string]string {
	out := map[string]map[string]string{}
	files, _ := blockFiles.ReadDir("blocks/texts")
	for _, f := range files {
		raw, _ := blockFiles.ReadFile("blocks/texts/" + f.Name())
		texts := map[string]string{}
		if err := json.Unmarshal(raw, &texts); err != nil {
			panic(fmt.Sprintf("tasks: %s: %v", f.Name(), err)) // embedded, so a test sees it
		}
		out[strings.TrimSuffix(f.Name(), ".json")] = texts
	}
	return out
})

// blockCatalog is the embedded catalog with its texts in lang. Names that need
// no translation stand in the catalog themselves.
func blockCatalog(lang string) (Blocks, error) {
	var out Blocks
	raw, err := blockFiles.ReadFile("blocks/blocks.json")
	if err != nil {
		return out, err
	}
	if err := json.Unmarshal(raw, &out); err != nil {
		return out, err
	}
	base, _, _ := strings.Cut(strings.ToLower(strings.ReplaceAll(lang, "_", "-")), "-")
	texts := maps.Clone(blockTexts()["en"])
	maps.Copy(texts, blockTexts()[base])
	say := func(keys ...*string) {
		for _, key := range keys {
			if text, ok := texts[*key]; ok {
				*key = text
			}
		}
	}
	for i := range out.Triggers {
		t := &out.Triggers[i]
		t.Key = t.Type
		say(&t.Section, &t.Label, &t.Description)
		for j := range t.Fields {
			say(&t.Fields[j].Label, &t.Fields[j].Helper)
			for k := range t.Fields[j].Choices {
				say(&t.Fields[j].Choices[k].Label)
			}
		}
		for j := range t.Event {
			say(&t.Event[j].Label)
		}
		if t.State != nil {
			say(&t.State.Label, &t.State.Description)
		}
	}
	for i := range out.Conditions {
		say(&out.Conditions[i].Label, &out.Conditions[i].Description)
	}
	return out, nil
}

// Blocks lists what the agent's routines can be put together from, in lang.
func (r *Runtime) Blocks(ctx context.Context, userID int64, agentID, lang string) (Blocks, error) {
	catalog, err := blockCatalog(lang)
	if err != nil {
		return catalog, err
	}
	if agentID, err = r.resolveAgent(ctx, userID, agentID); err != nil {
		return catalog, err
	}
	accounts, err := r.connectedAccounts(ctx, userID, agentID)
	if err != nil {
		return catalog, err
	}
	out := Blocks{Triggers: []TriggerBlock{}, Conditions: catalog.Conditions}
	for _, t := range catalog.Triggers {
		a := r.adapter(t.Type)
		if a == nil {
			continue
		}
		t.ProviderKey, t.AppKey, t.ConfigHint = a.ProviderKey, a.AppKey, a.ConfigHint
		if a.ProviderPrefix != "" {
			custom, err := r.customBlocks(ctx, userID, t)
			if err != nil {
				r.log.Warn("custom triggers cannot be listed", "error", err)
			}
			out.Triggers = append(out.Triggers, custom...)
			continue
		}
		out.Triggers = append(out.Triggers, t)
	}
	for i := range out.Triggers {
		t := &out.Triggers[i]
		if t.ProviderKey != "" {
			t.Accounts = accounts[t.ProviderKey+"/"+t.AppKey]
		}
		t.Available = t.ProviderKey == "" || len(t.Accounts) > 0
	}
	return out, nil
}

// customBlocks turns the triggers of custom integrations into blocks after
// the pattern of the catalog's entry for them.
func (r *Runtime) customBlocks(ctx context.Context, userID int64, pattern TriggerBlock) ([]TriggerBlock, error) {
	if r.cfg.Integrations == nil {
		return nil, nil
	}
	triggers, err := r.cfg.Integrations.CustomTriggers(ctx, userID)
	var out []TriggerBlock
	for _, c := range triggers {
		t := pattern
		t.Key = strings.Join([]string{t.Type, c.ProviderKey, c.ID}, ":")
		t.Label, t.Description, t.ProviderKey = c.Integration+": "+c.Label, c.Description, c.ProviderKey
		t.State = &BlockState{Label: t.Label, Description: t.Description}
		t.Fixed = map[string]any{"provider": c.ProviderKey, "trigger": c.ID}
		t.Fields = nil
		for _, p := range c.Parameters {
			t.Fields = append(t.Fields, customField(p))
		}
		for _, f := range pattern.Fields {
			if f.Key == "checkIntervalMinutes" && c.IntervalMinutes > 0 {
				f.Default = c.IntervalMinutes
			}
			t.Fields = append(t.Fields, f)
		}
		out = append(out, t)
	}
	return out, err
}

func customField(p CustomParameter) BlockField {
	f := BlockField{Key: "params." + p.ID, Label: p.Label, Helper: p.Description, Required: p.Required}
	switch {
	case p.Type == "number" || p.Type == "integer":
		f.Kind = "number"
	case p.Type == "boolean":
		f.Kind = "toggle"
	case p.Type == "array":
		f.Kind = "list"
	case len(p.Choices) > 0:
		f.Kind = "choice"
		if !p.Required {
			f.Choices = append(f.Choices, BlockChoice{Label: "—"})
		}
		for _, c := range p.Choices {
			f.Choices = append(f.Choices, BlockChoice{Value: c, Label: c})
		}
	}
	return f
}

// connectedAccounts are the agent's connected accounts by "provider/app".
func (r *Runtime) connectedAccounts(ctx context.Context, userID int64, agentID string) (map[string][]BlockAccount, error) {
	rows, err := r.cfg.DB.W.QueryContext(ctx, `SELECT id, provider_key, app_key, COALESCE(account_email, '') FROM integration_connections
		WHERE user_id = ? AND agent_id = ? AND status = 'connected' ORDER BY id`, userID, agentID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := map[string][]BlockAccount{}
	for rows.Next() {
		var account BlockAccount
		var provider, app string
		if err := rows.Scan(&account.ID, &provider, &app, &account.Label); err != nil {
			return nil, err
		}
		out[provider+"/"+app] = append(out[provider+"/"+app], account)
	}
	return out, rows.Err()
}

// BlocksForAgent lists the blocks as the model reads them: how each is
// written, which accounts it can use, and the chats that can get the results.
// query narrows the triggers and the chats.
func (r *Runtime) BlocksForAgent(ctx context.Context, userID int64, agentID, query string) (*jsv.Object, error) {
	blocks, err := r.Blocks(ctx, userID, agentID, "en")
	if err != nil {
		return nil, err
	}
	query = strings.ToLower(strings.TrimSpace(query))
	triggers, unavailable := []any{}, []any{}
	for _, t := range blocks.Triggers {
		if query != "" && !strings.Contains(strings.ToLower(t.Key+" "+t.Section+" "+t.Label+" "+t.Description), query) {
			continue
		}
		if !t.Available {
			unavailable = append(unavailable, t.Type)
			continue
		}
		o := jsv.NewObject().Set("type", t.Type).Set("label", t.Label).Set("description", t.Description).Set("config", t.ConfigHint)
		if len(t.Fixed) > 0 {
			o.Set("trigger", t.Fixed["trigger"])
			params := jsv.NewObject()
			for _, f := range t.Fields {
				if name, ok := strings.CutPrefix(f.Key, "params."); ok {
					params.Set(name, strings.TrimSpace(f.Label+" "+f.Helper+when(f.Required, " (required)")))
				}
			}
			o.Set("params", params)
		}
		if len(t.Accounts) > 0 {
			accounts := []any{}
			for _, a := range t.Accounts {
				accounts = append(accounts, jsv.NewObject().Set("connectionId", float64(a.ID)).Set("account", orNil(a.Label)))
			}
			o.Set("accounts", accounts)
		}
		if len(t.Event) > 0 {
			paths := []any{}
			for _, v := range t.Event {
				paths = append(paths, v.Path)
			}
			o.Set("eventValues", paths)
		}
		triggers = append(triggers, o)
	}
	conditions := []any{}
	for _, k := range conditionKinds {
		conditions = append(conditions, k.ConfigHint)
	}
	out := jsv.NewObject().Set("triggers", triggers).Set("needAccountFirst", unavailable).Set("conditions", conditions).
		Set("conditionGroups", `{ match: "all"|"any", items: [conditions or groups] }; any condition takes not: true`)
	r.addDestinations(ctx, out, userID, agentID, query)
	return out, nil
}

func (r *Runtime) handleBlocks(w http.ResponseWriter, req *http.Request, userID int64) {
	blocks, err := r.Blocks(req.Context(), userID, r.agentFromRequest(req, userID), req.URL.Query().Get("lang"))
	if err != nil {
		httpx.WriteJSON(w, http.StatusInternalServerError, map[string]any{"error": "Internal server error"})
		return
	}
	httpx.WriteJSON(w, http.StatusOK, blocks)
}

// ---- trying a routine out ---------------------------------------------------

const maxPreviewEvent = 2000

// PreviewTask checks a routine without storing or running it: when it would
// run next and how its conditions stand now. taskID names a stored routine
// that input changes, 0 a new one. With events it also looks up what the
// polled triggers find at the moment and tests the conditions against it.
func (r *Runtime) PreviewTask(ctx context.Context, taskID, userID int64, agentID string, input *jsv.Object, events bool) (*jsv.Object, error) {
	var existing *taskRow
	if taskID != 0 {
		row, err := r.repo.get(ctx, taskID, userID)
		if err != nil {
			return nil, err
		}
		if row == nil {
			return nil, errTaskNotFound
		}
		existing, agentID = row, row.AgentID.String
	}
	agentID, err := r.resolveAgent(ctx, userID, agentID)
	if err != nil {
		return nil, err
	}
	triggers, err := r.normalizeTriggers(ctx, userID, agentID, input, existing)
	if err != nil {
		return nil, err
	}
	conditions, err := r.requestedConditions(ctx, userID, agentID, input, existing)
	if err != nil {
		return nil, err
	}

	check := &conditionCheck{r: r, userID: userID, agentID: agentID, trigger: scheduleType, now: r.now(), preview: true}
	draft := taskRow{UserID: userID}
	listed := []any{}
	for _, t := range triggers {
		row := triggerRow{Type: t.Type, Config: jsv.Stringify(t.Config)}
		draft.Triggers = append(draft.Triggers, row)
		o := jsv.NewObject().Set("type", t.Type).Set("summary", r.summarizeTrigger(t.Type, t.Config))
		if t.Type == scheduleType {
			o.Set("nextRun", isoOrNil(r.nextOf(ctx, userID, row)))
		} else if events {
			r.previewEvent(ctx, check, o, t)
		}
		listed = append(listed, o)
	}
	out := jsv.NewObject().Set("summary", r.describe(normalizedTask{Triggers: triggers, Conditions: conditions})).
		Set("triggers", listed).Set("nextRun", isoOrNil(r.nextOccurrence(ctx, &draft)))
	if conditions != nil {
		out.Set("conditionsNow", check.holds(ctx, conditions, "")).Set("conditions", check.report())
	}
	return out, nil
}

// previewEvent adds the newest thing a polled trigger finds now.
func (r *Runtime) previewEvent(ctx context.Context, check *conditionCheck, out *jsv.Object, t normalizedTrigger) {
	a := r.adapter(t.Type)
	if a.Poll == nil || !r.canPoll(a.Poll) {
		return
	}
	rows, err := r.FetchTriggerRows(ctx, check.userID, check.agentID, t.Type, t.Config, "", r.now())
	if err != nil {
		out.Set("error", publicerr.Sanitize(err.Error(), "", ""))
		return
	}
	for i := len(rows) - 1; i >= 0; i-- {
		if rows[i].Context == nil {
			continue
		}
		event := eventData(r.enriched(ctx, check.userID, check.agentID, a.Poll, t.Config, rows[i]))
		out.Set("latestEvent", jsv.Slice(jsv.Stringify(event), maxPreviewEvent))
		if check.event == nil {
			check.trigger, check.event = t.Type, event
		}
		return
	}
	out.Set("latestEvent", nil)
}

func (r *Runtime) handlePreview(w http.ResponseWriter, req *http.Request, userID int64) {
	body, err := decodeTaskObject(req)
	if err != nil {
		httpx.WriteJSON(w, http.StatusBadRequest, map[string]any{"error": "Invalid JSON body"})
		return
	}
	id := jsv.Number(body.Val("taskId"))
	if !jsv.IsInteger(id) || id < 0 {
		id = 0
	}
	preview, err := r.PreviewTask(req.Context(), int64(id), userID, r.agentFromRequestOrBody(req, userID, body), body, false)
	if err != nil {
		httpx.WriteJSON(w, http.StatusBadRequest, map[string]any{"error": publicerr.Sanitize(err.Error(), "", "")})
		return
	}
	httpx.WriteJSON(w, http.StatusOK, preview)
}
