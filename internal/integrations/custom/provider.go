package custom

import (
	"context"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"slices"
	"strings"

	"github.com/NeoLabs-Systems/neoagent/internal/integrations"
	"github.com/NeoLabs-Systems/neolabs-go/oauthclient"
)

// appID is the one app every custom integration has.
const appID = "api"

// maxTriggerItems bounds what one poll reads out of an answer.
const maxTriggerItems = 300

// Provider is an installed manifest as an integration.
type Provider struct {
	*integrations.AccountProvider
	svc *integrations.Services
	m   *Manifest
}

// newProvider builds the provider; decorate adds to the snapshot what depends
// on who asks.
func newProvider(svc *integrations.Services, m *Manifest, decorate func(*integrations.Snapshot, integrations.Scope)) (*Provider, error) {
	p := &Provider{svc: svc, m: m}
	multiple := true
	spec := integrations.Spec{
		Key: m.Key(), Label: m.Label, Description: m.Description, Icon: "custom",
		Apps:                     []integrations.App{{ID: appID, Label: m.Label, Description: m.Description}},
		SupportsMultipleAccounts: &multiple, ConnectionMethod: "user_config",
	}
	for _, t := range m.Tools {
		raw, err := json.Marshal(m.definition(t))
		if err != nil {
			return nil, err
		}
		spec.Tools = append(spec.Tools, raw)
	}
	hooks := integrations.AccountHooks{
		Env: func(integrations.Scope) integrations.Env {
			return integrations.Env{Configured: true, Missing: []string{}, SetupMode: "user"}
		},
		Execute:   p.execute,
		Summarize: p.summarize,
		Decorate: func(snap *integrations.Snapshot, scope integrations.Scope) {
			snap.Extra["custom"] = true
			snap.Extra["triggers"] = m.triggerViews()
			decorate(snap, scope)
		},
	}
	if m.Test != nil || m.Auth != nil && m.Auth.Login != nil {
		hooks.Test = func(ctx context.Context, tc *integrations.ToolContext) error {
			c := newClient(svc, m, tc.Credentials)
			err := c.check(ctx)
			if c.changed {
				tc.UpdateCredentials(c.credentials())
			}
			return err
		}
	}
	p.AccountProvider = integrations.NewAccountProvider(svc, spec, hooks)
	return p, nil
}

// Info serialises an account's calls, so two never renew its token at once.
func (p *Provider) Info() integrations.Info {
	info := p.AccountProvider.Info()
	info.Exclusive = true
	return info
}

// definition is a tool as the agent gets it.
func (m *Manifest) definition(t Tool) map[string]any {
	params := maps.Clone(t.Parameters)
	if params == nil {
		params = map[string]any{"type": "object"}
	}
	props, _ := params["properties"].(map[string]any)
	if props = maps.Clone(props); props == nil {
		props = map[string]any{}
	}
	props["connection_id"] = map[string]any{"type": "integer", "description": "Connected account to use when more than one is connected."}
	props["account_email"] = map[string]any{"type": "string", "description": "Name of the connected account to use instead of connection_id."}
	params["properties"] = props
	access := t.Access
	if !safeMethod(t.Request.Method) {
		// The author calls it reading, but nothing about the request shows it:
		// the agent asks before such a call like before any other write.
		access = "write"
	}
	return map[string]any{"name": m.ToolName(t.Name), "description": t.Description, "appId": appID, "access": access, "parameters": params}
}

// ---- tools and triggers ------------------------------------------------------

// pollTool reads a trigger's items. Tasks call it; the agent is not offered it.
// Tool names start with a letter, so the second underscore keeps it apart.
func (m *Manifest) pollTool() string { return PollTool(m.Key()) }

// PollTool is the tool that reads a custom integration's triggers. It takes
// {trigger, params} and answers {items: [{id, timestamp, data}], single}.
func PollTool(providerKey string) string { return providerKey + "__poll" }

func (p *Provider) SupportsTool(name string) bool {
	return strings.TrimSpace(name) == p.m.pollTool() || p.AccountProvider.SupportsTool(name)
}

func (p *Provider) ToolAppID(name string) string {
	if p.SupportsTool(name) {
		return appID
	}
	return ""
}

// IsWriteTool decides what a read-only connection allows, by the access the
// manifest declares.
func (p *Provider) IsWriteTool(name string, _ map[string]any) (write, ok bool) {
	if name = strings.TrimSpace(name); name == p.m.pollTool() {
		return false, true
	}
	if t := p.m.tool(strings.TrimPrefix(name, p.m.Key()+"_")); t != nil {
		return t.Access != "read", true
	}
	return true, false
}

func (p *Provider) execute(ctx context.Context, name string, args map[string]any, tc *integrations.ToolContext) (any, error) {
	c := newClient(p.svc, p.m, tc.Credentials)
	defer func() {
		if c.changed {
			tc.UpdateCredentials(c.credentials())
		}
	}()
	if name = strings.TrimSpace(name); name == p.m.pollTool() {
		id, _ := args["trigger"].(string)
		params, _ := args["params"].(map[string]any)
		return p.poll(ctx, c, id, params)
	}
	t := p.m.tool(strings.TrimPrefix(name, p.m.Key()+"_"))
	if t == nil {
		return nil, errors.New("execution_failed")
	}
	if err := checkRequired(t.Parameters, args); err != nil {
		return nil, err
	}
	answer, err := c.call(ctx, &t.Request, args)
	if err != nil {
		return nil, err
	}
	return p.pick(answer, t.Result)
}

// pick is the part of an answer the manifest asks for.
func (p *Provider) pick(answer any, path string) (any, error) {
	found, ok := find(answer, path)
	if !ok {
		return nil, fmt.Errorf("%s answered without %q, which the integration expects.", p.m.Label, path)
	}
	return found, nil
}

func checkRequired(schema, args map[string]any) error {
	required, _ := schema["required"].([]any)
	for _, item := range required {
		if name, _ := item.(string); args[name] == nil || args[name] == "" {
			return fmt.Errorf("%s is required.", name)
		}
	}
	return nil
}

type item struct {
	ID        string `json:"id"`
	Timestamp string `json:"timestamp,omitempty"`
	Data      any    `json:"data"`
}

type pollResult struct {
	Items []item `json:"items"`
	// Single says the trigger watches one value, not a list that grows.
	Single bool `json:"single"`
}

func (p *Provider) poll(ctx context.Context, c *client, id string, params map[string]any) (any, error) {
	t := p.m.trigger(id)
	if t == nil {
		return nil, p.unknownTrigger(id)
	}
	if err := checkRequired(t.Parameters, params); err != nil {
		return nil, err
	}
	answer, err := c.call(ctx, &t.Request, params)
	if err != nil {
		return nil, err
	}
	found, err := p.pick(answer, t.Items)
	if err != nil {
		return nil, err
	}
	list, isList := found.([]any)
	if !isList && found != nil {
		list = []any{found}
	}
	if len(list) > maxTriggerItems {
		list = list[:maxTriggerItems]
	}
	if t.Single && len(list) > 1 {
		list = list[:1]
	}
	out := pollResult{Items: []item{}, Single: !isList || t.Single}
	for _, data := range list {
		it := item{ID: scalar(at(data, t.ItemID)), Data: data}
		if t.ItemID == "" || it.ID == "" {
			// Without an id an item is its content: a change is news.
			raw, err := json.Marshal(data)
			if err != nil {
				return nil, err
			}
			sum := sha256.Sum256(raw)
			it.ID = base64.RawURLEncoding.EncodeToString(sum[:])
		}
		if t.Timestamp != "" {
			it.Timestamp = scalar(at(data, t.Timestamp))
		}
		out.Items = append(out.Items, it)
	}
	return out, nil
}

func (p *Provider) unknownTrigger(id string) error {
	var known []string
	for _, t := range p.m.Triggers {
		known = append(known, t.ID)
	}
	if len(known) == 0 {
		return fmt.Errorf("%s has no triggers.", p.m.Label)
	}
	return fmt.Errorf("%s has no trigger %q. Use one of: %s.", p.m.Label, id, strings.Join(known, ", "))
}

// CheckTrigger says what is wrong with a task's choice of trigger.
func (p *Provider) CheckTrigger(id string, params map[string]any) error {
	t := p.m.trigger(id)
	if t == nil {
		return p.unknownTrigger(id)
	}
	return checkRequired(t.Parameters, params)
}

func (p *Provider) summarize(s integrations.Snapshot) string {
	if !s.Connection.Connected {
		return p.m.Label + ": installed, but no account is connected yet. If the user wants to use it, tell them to connect one in Integrations first."
	}
	lines := []string{
		p.m.Label + ": an integration the user added themselves, connected in this run.",
		"Connected accounts: " + integrations.ConnectedAppSummary(s.Apps),
	}
	for _, t := range p.m.Triggers {
		line := fmt.Sprintf(`- Task trigger "custom_integration" with trigger %q: %s`, t.ID, t.Label)
		if names := parameterNames(t.Parameters); len(names) > 0 {
			line += " (params: " + strings.Join(names, ", ") + ")"
		}
		lines = append(lines, line)
	}
	return strings.Join(lines, "\n")
}

func parameterNames(schema map[string]any) []string {
	props, _ := schema["properties"].(map[string]any)
	return slices.Sorted(maps.Keys(props))
}

// ---- connecting --------------------------------------------------------------

// check proves the account works: it signs in anew, then makes the test
// request.
func (c *client) check(ctx context.Context) error {
	if c.signsIn() {
		if err := c.signIn(ctx); err != nil {
			return err
		}
	}
	if c.m.Test != nil {
		_, err := c.call(ctx, c.m.Test, nil)
		return err
	}
	return nil
}

// SetupConfig describes the connect form.
func (p *Provider) SetupConfig(ctx context.Context, s integrations.Scope) (any, error) {
	rows, err := p.svc.ListConnections(ctx, s.UserID, p.m.Key(), s.AgentID)
	if err != nil {
		return nil, err
	}
	fields := p.m.Fields
	if fields == nil {
		fields = []Field{}
	}
	return map[string]any{"fields": fields, "accountCount": len(rows)}, nil
}

// SaveSetup connects an account with the values of the connect form, once
// they proved to work.
func (p *Provider) SaveSetup(ctx context.Context, s integrations.Scope, config map[string]any) (any, error) {
	if s.UserID <= 0 || s.AgentID == "" {
		return nil, errors.New("An agent is required.")
	}
	fields := map[string]any{}
	for _, f := range p.m.Fields {
		value, _ := config[f.ID].(string)
		if f.Type != "secret" {
			value = strings.TrimSpace(value)
		}
		switch {
		case value == "" && !f.Optional:
			return nil, fmt.Errorf("%s is required.", f.Label)
		case len(value) > 4096:
			return nil, fmt.Errorf("%s is too long.", f.Label)
		case value != "":
			fields[f.ID] = value
		}
	}
	c := newClient(p.svc, p.m, oauthclient.Credentials{credFields: fields})
	if err := c.check(ctx); err != nil {
		if errors.Is(err, errSignInRefused) {
			return nil, fmt.Errorf("%s did not accept these sign-in details.", p.m.Label)
		}
		return nil, err
	}
	account, _ := c.values(nil).text(p.m.Account)
	if account = strings.TrimSpace(account); account == "" {
		account = p.m.Label
	}
	if _, err := p.svc.UpsertAccountApp(ctx, integrations.AccountApp{
		Scope: s, ProviderKey: p.m.Key(), AppKey: appID, AccountEmail: account, Credentials: c.credentials(),
	}); err != nil {
		return nil, err
	}
	return map[string]string{"account": account}, nil
}

// ClearSetup disconnects the agent's accounts.
func (p *Provider) ClearSetup(ctx context.Context, s integrations.Scope) error {
	return p.svc.DeleteProviderConnections(ctx, s, p.m.Key())
}
