// Package tokenapp connects a curated, read-only API using one sealed personal
// token per account. The provider owns its routes, arguments and identity check.
package tokenapp

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/NeoLabs-Systems/neoagent/internal/integrations"
	"github.com/NeoLabs-Systems/neolabs-go/oauthclient"
)

type Get func(ctx context.Context, path string, query url.Values, dest any) error

// Request is the call an adapter uses when GET is not enough, such as Linear's
// GraphQL endpoint. Payload, when not nil, is sent as the JSON request body.
type Request func(ctx context.Context, method, path string, query url.Values, payload any, dest any) error

type Adapter struct {
	BaseURL string
	// BaseURLFor derives the API base from the stored setup fields (a site or
	// subdomain); it replaces BaseURL when set.
	BaseURLFor func(creds map[string]string) (string, error)
	// Headers returns the authentication headers for the stored setup fields.
	// Without it the token is sent as "Authorization: Bearer <token>".
	Headers func(creds map[string]string) map[string]string
	// Fields are the further required setup fields kept beside the token.
	Fields []string
	// Identify returns the account identifier of the stored token, and refuses
	// a token that cannot read what the tools need.
	Identify func(context.Context, Get) (string, error)
	Execute  func(context.Context, Get, string, map[string]any) (any, error)
	// IdentifyRequest and ExecuteRequest replace Identify and Execute for
	// adapters that need Request.
	IdentifyRequest func(context.Context, Request) (string, error)
	ExecuteRequest  func(context.Context, Request, string, map[string]any) (any, error)
}

type Provider struct {
	*integrations.AccountProvider
	svc     *integrations.Services
	spec    integrations.Spec
	adapter Adapter
}

func New(svc *integrations.Services, spec []byte, adapter Adapter) *Provider {
	p := &Provider{svc: svc, spec: integrations.LoadSpec(spec), adapter: adapter}
	p.AccountProvider = integrations.NewAccountProvider(svc, p.spec, integrations.AccountHooks{
		Env: func(integrations.Scope) integrations.Env {
			return integrations.Env{Configured: true, Missing: []string{}, SetupMode: "user"}
		},
		Test: func(ctx context.Context, tc *integrations.ToolContext) error {
			_, err := p.identify(ctx, p.creds(tc.Credentials))
			return err
		},
		Execute: func(ctx context.Context, name string, args map[string]any, tc *integrations.ToolContext) (any, error) {
			return p.execute(ctx, p.creds(tc.Credentials), name, args)
		},
	})
	return p
}

// creds reads the setup fields kept with the connection.
func (p *Provider) creds(c oauthclient.Credentials) map[string]string {
	creds := map[string]string{"token": c.String("token")}
	for _, name := range p.adapter.Fields {
		creds[name] = c.String(name)
	}
	return creds
}

func (p *Provider) identify(ctx context.Context, creds map[string]string) (string, error) {
	if p.adapter.IdentifyRequest != nil {
		return p.adapter.IdentifyRequest(ctx, p.request(creds))
	}
	return p.adapter.Identify(ctx, p.get(creds))
}

func (p *Provider) execute(ctx context.Context, creds map[string]string, name string, args map[string]any) (any, error) {
	if p.adapter.ExecuteRequest != nil {
		return p.adapter.ExecuteRequest(ctx, p.request(creds), name, args)
	}
	return p.adapter.Execute(ctx, p.get(creds), name, args)
}

func (p *Provider) get(creds map[string]string) Get {
	request := p.request(creds)
	return func(ctx context.Context, path string, query url.Values, dest any) error {
		return request(ctx, http.MethodGet, path, query, nil, dest)
	}
}

func (p *Provider) request(creds map[string]string) Request {
	return func(ctx context.Context, method, path string, query url.Values, payload any, dest any) error {
		token := creds["token"]
		if token == "" {
			return errors.New("No token is kept. Reconnect this integration.")
		}
		base := p.adapter.BaseURL
		if p.adapter.BaseURLFor != nil {
			var err error
			if base, err = p.adapter.BaseURLFor(creds); err != nil {
				return err
			}
		}
		target, err := oauthclient.PinnedURL(base, path, query)
		if err != nil {
			return errors.New("Invalid integration route.")
		}
		header := map[string]string{"Authorization": "Bearer " + token}
		if p.adapter.Headers != nil {
			header = p.adapter.Headers(creds)
		}
		client := p.svc.Client(p.spec.Label)
		// Tokens must never travel to a redirect destination, including subdomains.
		h := *client.HTTP
		h.CheckRedirect = func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }
		client.HTTP = &h
		req := oauthclient.Request{Method: method, URL: target, Header: header, MaxBytes: 1 << 20, Timeout: 15 * time.Second}
		if payload != nil {
			req.JSON = payload
		}
		resp, err := client.Do(ctx, req)
		if err != nil {
			if ctx.Err() != nil {
				return ctx.Err()
			}
			var coded interface{ Code() string }
			if errors.As(err, &coded) {
				switch coded.Code() {
				case client.TooLargeCode:
					return fmt.Errorf("%s returned more than 1 MiB. Request less data at once.", p.spec.Label)
				case client.TimeoutCode:
					return fmt.Errorf("%s did not respond in time. Try again later.", p.spec.Label)
				}
			}
			return fmt.Errorf("Could not reach %s. Try again later.", p.spec.Label)
		}
		if resp.Status < 200 || resp.Status >= 300 {
			// Upstream text may echo credentials or record contents. Never relay it.
			message := fmt.Sprintf("%s returned HTTP %d.", p.spec.Label, resp.Status)
			switch resp.Status {
			case http.StatusUnauthorized:
				message = fmt.Sprintf("%s account is no longer authorized. Reconnect with a valid token.", p.spec.Label)
			case http.StatusForbidden:
				message = fmt.Sprintf("%s refused access. Check read permissions and selected resources.", p.spec.Label)
			case http.StatusTooManyRequests:
				message = fmt.Sprintf("%s rate limit reached. Try again later.", p.spec.Label)
			}
			// Only the retry hint is needed by the integration manager.
			headers := http.Header{}
			if retryAfter := resp.Header.Get("Retry-After"); retryAfter != "" {
				headers.Set("Retry-After", retryAfter)
			}
			return &oauthclient.Error{Status: resp.Status, Message: message, Header: headers}
		}
		if err := json.Unmarshal(resp.Body, dest); err != nil {
			return fmt.Errorf("%s returned an unexpected response.", p.spec.Label)
		}
		return nil
	}
}

func (p *Provider) SetupConfig(ctx context.Context, s integrations.Scope) (any, error) {
	rows, err := p.svc.ListConnections(ctx, s.UserID, p.spec.Key, s.AgentID)
	if err != nil {
		return nil, err
	}
	return map[string]any{"accountCount": len(rows)}, nil
}

// fieldName is how a setup field is called in an error message.
func fieldName(name string) string {
	if name == "token" {
		return "personal access token"
	}
	return strings.ReplaceAll(name, "_", " ")
}

func (p *Provider) SaveSetup(ctx context.Context, s integrations.Scope, c map[string]any) (any, error) {
	if s.UserID <= 0 || s.AgentID == "" {
		return nil, errors.New("An agent is required.")
	}
	creds := map[string]string{}
	for _, name := range append([]string{"token"}, p.adapter.Fields...) {
		value, _ := c[name].(string)
		value = strings.TrimSpace(value)
		if value == "" || len(value) > 4096 || strings.ContainsAny(value, "\r\n\t ") {
			return nil, fmt.Errorf("Enter a valid %s.", fieldName(name))
		}
		creds[name] = value
	}
	account, err := p.identify(ctx, creds)
	if err != nil {
		return nil, err
	}
	if account == "" {
		return nil, fmt.Errorf("%s did not return an account identifier.", p.spec.Label)
	}
	raw, err := json.Marshal(creds)
	if err != nil {
		return nil, err
	}
	sealed, err := p.svc.Seal(string(raw))
	if err != nil {
		return nil, err
	}
	err = p.svc.UpsertConnection(ctx, integrations.ConnectedAccount{UserID: s.UserID, AgentID: s.AgentID, ProviderKey: p.spec.Key, AppKey: p.spec.Apps[0].ID, AccountEmail: account, CredentialsJSON: sealed, Metadata: map[string]any{"access_mode": integrations.AccessReadOnly}})
	if err != nil {
		return nil, err
	}
	return map[string]string{"account": account}, nil
}

// Disconnecting one account uses the manager's standard connection row delete.
func (p *Provider) ClearSetup(ctx context.Context, s integrations.Scope) error {
	return p.svc.DeleteProviderConnections(ctx, s, p.spec.Key)
}
