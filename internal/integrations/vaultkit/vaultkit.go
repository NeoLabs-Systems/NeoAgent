// Package vaultkit is the integration every password manager that connects
// with stored settings (an API token, a database file) shares: setup, the
// connection row, the snapshot, and the credential broker source. A password
// manager only supplies a Backend that signs in and reads items; vaultkit
// keeps its settings sealed on the connection and never shows a secret back.
package vaultkit

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/NeoLabs-Systems/neoagent/internal/credentials"
	"github.com/NeoLabs-Systems/neoagent/internal/integrations"
	"github.com/NeoLabs-Systems/neolabs-go/oauthclient"
)

const (
	appID       = "password_manager"
	noBindings  = "No credential bindings are configured."
	readTimeout = 90 * time.Second
)

// Field is one setup setting. Secret settings are kept but never sent back;
// the app only learns whether they are set.
type Field struct {
	Key string `json:"key"`
	// Label names the setting in English (errors, and apps without a
	// translation for the key).
	Label    string `json:"label"`
	Kind     string `json:"kind"` // text, url, secret or file
	Required bool   `json:"required"`
	Default  string `json:"default,omitempty"`
}

func (f Field) secret() bool { return f.Kind == "secret" || f.Kind == "file" }

// Config is the saved settings, by Field key.
type Config map[string]string

// Backend signs in to one password manager and reads its items.
type Backend interface {
	Fields() []Field
	// Check signs in with the settings and names the account it reached.
	Check(ctx context.Context, cfg Config) (account string, err error)
	// Items lists the vault; entries may be Partial.
	Items(ctx context.Context, cfg Config) ([]credentials.Item, error)
	// Item reads one entry with its values.
	Item(ctx context.Context, cfg Config, ref string) (credentials.Item, error)
}

// Bindings summarizes the source's credential bindings for the model.
type Bindings interface {
	SummarizeBindings(ctx context.Context, userID int64, agentID, sourceKey string) (string, error)
}

// Provider is a password manager integration and its broker source.
type Provider struct {
	svc     *integrations.Services
	spec    integrations.Spec
	backend Backend
	// Bindings is set once the broker exists (the broker needs the source
	// first); nil reports no bindings.
	Bindings Bindings
}

// New builds the integration from its provider.json and backend.
func New(svc *integrations.Services, specJSON []byte, backend Backend) *Provider {
	return &Provider{svc: svc, spec: integrations.LoadSpec(specJSON), backend: backend}
}

func (p *Provider) key() string   { return p.spec.Key }
func (p *Provider) label() string { return p.spec.Label }

// ---- connection and settings ---------------------------------------------------

func (p *Provider) connection(ctx context.Context, scope integrations.Scope) (*integrations.Connection, error) {
	rows, err := p.svc.ListConnections(ctx, scope.UserID, p.key(), scope.AgentID)
	if err != nil {
		return nil, err
	}
	return newest(rows), nil
}

func newest(rows []integrations.Connection) *integrations.Connection {
	var best *integrations.Connection
	for i := range rows {
		r := rows[i]
		if r.AppKey != appID {
			continue
		}
		if best == nil || r.UpdatedAt > best.UpdatedAt || (r.UpdatedAt == best.UpdatedAt && r.ID > best.ID) {
			best = &r
		}
	}
	return best
}

func (p *Provider) settings(conn *integrations.Connection) Config {
	cfg := Config{}
	if conn == nil {
		return cfg
	}
	for k, v := range p.svc.Credentials(*conn) {
		if s, ok := v.(string); ok {
			cfg[k] = s
		}
	}
	return cfg
}

// connected is the settings of the connected account, or an error that says
// to connect it.
func (p *Provider) connected(ctx context.Context, userID int64, agentID string) (Config, error) {
	conn, err := p.connection(ctx, integrations.Scope{UserID: userID, AgentID: agentID})
	if err != nil {
		return nil, err
	}
	if conn == nil || conn.Status != "connected" {
		return nil, p.coded("NOT_CONNECTED", fmt.Errorf("Connect %s under Tools › Logins first.", p.label()))
	}
	return p.settings(conn), nil
}

// merge applies what the app sent over the saved settings: a secret left
// empty keeps its saved value, a plain setting left empty takes its default.
func (p *Provider) merge(raw map[string]any, saved Config) (Config, error) {
	cfg := Config{}
	for _, f := range p.backend.Fields() {
		v, _ := raw[f.Key].(string)
		v = strings.TrimSpace(v)
		if f.Kind == "secret" || f.Kind == "file" {
			if v == "" {
				v = saved[f.Key]
			}
		} else if v == "" {
			v = f.Default
		}
		if v == "" && f.Required {
			return nil, fmt.Errorf("%s needs the %s.", p.label(), strings.ToLower(f.Label))
		}
		if v != "" {
			cfg[f.Key] = v
		}
	}
	return cfg, nil
}

// ---- setup ---------------------------------------------------------------------

type publicField struct {
	Field
	Value string `json:"value,omitempty"`
	Set   bool   `json:"set"`
}

func (p *Provider) public(conn *integrations.Connection) map[string]any {
	cfg := p.settings(conn)
	fields := []publicField{}
	for _, f := range p.backend.Fields() {
		pf := publicField{Field: f, Set: cfg[f.Key] != ""}
		if !f.secret() {
			pf.Value = cfg[f.Key]
		}
		fields = append(fields, pf)
	}
	out := map[string]any{"fields": fields, "configured": conn != nil, "hasConnectedAccount": false,
		"connectionId": nil, "account": "", "lastConnectedAt": nil}
	if conn != nil {
		out["hasConnectedAccount"] = conn.Status == "connected"
		out["connectionId"] = conn.ID
		out["account"] = conn.AccountEmail
		if conn.LastConnectedAt != "" {
			out["lastConnectedAt"] = conn.LastConnectedAt
		}
	}
	return out
}

// SetupConfig is what the setup dialog shows: the settings without secrets.
func (p *Provider) SetupConfig(ctx context.Context, scope integrations.Scope) (any, error) {
	conn, err := p.connection(ctx, scope)
	if err != nil {
		return nil, err
	}
	return p.public(conn), nil
}

// SaveSetup signs in with the settings and connects the vault; settings that
// do not sign in are not saved.
func (p *Provider) SaveSetup(ctx context.Context, scope integrations.Scope, raw map[string]any) (any, error) {
	if scope.UserID <= 0 {
		return nil, fmt.Errorf("A valid user is required to connect %s.", p.label())
	}
	current, err := p.connection(ctx, scope)
	if err != nil {
		return nil, err
	}
	cfg, err := p.merge(raw, p.settings(current))
	if err != nil {
		return nil, err
	}
	checkCtx, cancel := context.WithTimeout(ctx, readTimeout)
	defer cancel()
	account, err := p.backend.Check(checkCtx, cfg)
	if err != nil {
		return nil, err
	}
	if account = strings.TrimSpace(account); account == "" {
		account = p.label()
	}
	creds := map[string]any{}
	for k, v := range cfg {
		creds[k] = v
	}
	conn, err := p.svc.UpsertAccountApp(ctx, integrations.AccountApp{
		Scope: scope, ProviderKey: p.key(), AppKey: appID, AccountEmail: account,
		Scopes: []string{"vault:read_selected"}, Credentials: creds,
	})
	if err != nil {
		return nil, err
	}
	if current != nil && conn != nil && current.ID != conn.ID {
		// A different account replaces the old one and its bindings.
		if _, err := p.svc.DB.W.ExecContext(ctx, `DELETE FROM integration_connections WHERE id = ?`, current.ID); err != nil {
			return nil, err
		}
	}
	return p.public(conn), nil
}

// ClearSetup forgets the settings and the connection.
func (p *Provider) ClearSetup(ctx context.Context, scope integrations.Scope) error {
	return p.svc.DeleteProviderConnections(ctx, scope, p.key())
}

// ---- credentials.Source ------------------------------------------------------------

// Key is the integration's provider key.
func (p *Provider) Key() string { return p.key() }

// Items lists the connected vault.
func (p *Provider) Items(ctx context.Context, userID int64, agentID string) ([]credentials.Item, error) {
	cfg, err := p.connected(ctx, userID, agentID)
	if err != nil {
		return nil, err
	}
	ctx, cancel := context.WithTimeout(ctx, readTimeout)
	defer cancel()
	items, err := p.backend.Items(ctx, cfg)
	return items, p.coded("READ_FAILED", err)
}

// Item reads one entry of the connected vault.
func (p *Provider) Item(ctx context.Context, userID int64, agentID, ref string) (credentials.Item, error) {
	cfg, err := p.connected(ctx, userID, agentID)
	if err != nil {
		return credentials.Item{}, err
	}
	ctx, cancel := context.WithTimeout(ctx, readTimeout)
	defer cancel()
	item, err := p.backend.Item(ctx, cfg, ref)
	return item, p.coded("READ_FAILED", err)
}

// Error is a source error with the code the credential audit records
// (ONEPASSWORD_READ_FAILED, KEEPASS_NOT_CONNECTED, ...); its text is the
// backend's.
type Error struct {
	code string
	err  error
}

func (e *Error) Error() string     { return e.err.Error() }
func (e *Error) Unwrap() error     { return e.err }
func (e *Error) Code() string      { return e.code }
func (e *Error) ErrorCode() string { return e.code }

func (p *Provider) coded(code string, err error) error {
	if err == nil {
		return nil
	}
	return &Error{code: strings.ToUpper(p.key()) + "_" + code, err: err}
}

// ---- integrations.Provider -----------------------------------------------------------

func (p *Provider) Info() integrations.Info { return p.spec.Info() }

func (p *Provider) App(id string) (integrations.App, bool) {
	if strings.TrimSpace(id) == appID && len(p.spec.Apps) > 0 {
		return p.spec.Apps[0], true
	}
	return integrations.App{}, false
}

func (p *Provider) EnvStatus(integrations.Scope) integrations.Env {
	return integrations.Env{Configured: true, Missing: []string{}, SetupMode: "user",
		Summary: p.label() + " is ready to connect from Tools › Logins."}
}

func (p *Provider) Tools([]string, []integrations.Connection) []integrations.Tool { return nil }
func (p *Provider) ToolAppID(string) string                                       { return "" }
func (p *Provider) SupportsTool(string) bool                                      { return false }

func (p *Provider) ExecuteTool(context.Context, string, map[string]any, integrations.Connection) (*integrations.Execution, error) {
	return nil, errors.New(p.label() + " has no tools.")
}

// HasTest: the check signs in again.
func (p *Provider) HasTest() bool { return true }

// TestConnection signs in with the saved settings.
func (p *Provider) TestConnection(ctx context.Context, conn integrations.Connection) (oauthclient.Credentials, error) {
	ctx, cancel := context.WithTimeout(ctx, readTimeout)
	defer cancel()
	_, err := p.backend.Check(ctx, p.settings(&conn))
	return nil, err
}

func (p *Provider) bindingSummary(ctx context.Context, scope integrations.Scope) string {
	if p.Bindings == nil || scope.UserID <= 0 {
		return noBindings
	}
	s, err := p.Bindings.SummarizeBindings(ctx, scope.UserID, scope.AgentID, p.key())
	if err != nil || s == "" {
		return noBindings
	}
	return s
}

func nonEmpty(s string) *string {
	if s == "" {
		return nil
	}
	return &s
}

// Snapshot shows the one vault connection.
func (p *Provider) Snapshot(rows []integrations.Connection, scope integrations.Scope) integrations.Snapshot {
	env := p.EnvStatus(scope)
	row := newest(rows)
	accounts := []integrations.AccountSnapshot{}
	conn := integrations.AppConnection{Status: "not_connected"}
	if row != nil {
		id := row.ID
		acc := integrations.AccountSnapshot{ID: &id, Status: row.Status, Connected: row.Status == "connected",
			AccountEmail: nonEmpty(row.AccountEmail), LastConnectedAt: nonEmpty(row.LastConnectedAt), AccessMode: integrations.AccessMode(row)}
		accounts = append(accounts, acc)
		conn = integrations.AppConnection{Status: row.Status, Connected: acc.Connected, AccountEmail: acc.AccountEmail, LastConnectedAt: acc.LastConnectedAt}
		if acc.Connected {
			conn.AccountCount = 1
		}
	}
	appCount := conn.AccountCount
	conn.AppCount = &appCount
	var apps []integrations.AppSnapshot
	if len(p.spec.Apps) > 0 {
		app := p.spec.Apps[0]
		apps = []integrations.AppSnapshot{{ID: app.ID, Label: app.Label, Description: app.Description, Accounts: accounts, Connection: conn}}
	}
	return integrations.Snapshot{
		ID: p.spec.Key, Label: p.spec.Label, Description: p.spec.Description, Icon: p.spec.Icon,
		Apps: apps, Env: env,
		Connection: integrations.ProviderConnection{Status: conn.Status, Connected: conn.Connected, AccountEmail: conn.AccountEmail,
			AccountCount: conn.AccountCount, AppCount: appCount, LastConnectedAt: conn.LastConnectedAt},
		Extra: map[string]any{"credentialBindingsSummary": p.bindingSummary(context.Background(), scope),
			"connectPrompt": p.spec.ConnectPrompt, "supportsMultipleAccounts": false, "connectionMethod": "user_config",
			"passwordManager": true},
	}
}

func (p *Provider) SummarizeForModel(s integrations.Snapshot) string {
	if !s.Connection.Connected {
		return p.label() + ": not connected. The user can connect it under Tools › Logins."
	}
	bindings, _ := s.Extra["credentialBindingsSummary"].(string)
	if bindings == "" {
		bindings = noBindings
	}
	return p.label() + " credential broker: " + bindings + " Secret values are never available to the model."
}
