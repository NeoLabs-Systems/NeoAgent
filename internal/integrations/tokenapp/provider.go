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

type Adapter struct {
	BaseURL  string
	Identify func(context.Context, Get) (string, error)
	Execute  func(context.Context, Get, string, map[string]any) (any, error)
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
			_, err := adapter.Identify(ctx, p.get(tc.Credentials.String("token")))
			return err
		},
		Execute: func(ctx context.Context, name string, args map[string]any, tc *integrations.ToolContext) (any, error) {
			return adapter.Execute(ctx, p.get(tc.Credentials.String("token")), name, args)
		},
	})
	return p
}

func (p *Provider) get(token string) Get {
	return func(ctx context.Context, path string, query url.Values, dest any) error {
		if token == "" {
			return errors.New("No token is connected. Reconnect this integration.")
		}
		target, err := oauthclient.PinnedURL(p.adapter.BaseURL, path, query)
		if err != nil {
			return errors.New("Invalid integration route.")
		}
		client := p.svc.Client(p.spec.Label)
		// Tokens must never travel to a redirect destination, including subdomains.
		h := *client.HTTP
		h.CheckRedirect = func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }
		client.HTTP = &h
		resp, err := client.Do(ctx, oauthclient.Request{URL: target, Header: map[string]string{"Authorization": "Bearer " + token}, MaxBytes: 1 << 20, Timeout: 15 * time.Second})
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

func (p *Provider) SaveSetup(ctx context.Context, s integrations.Scope, c map[string]any) (any, error) {
	token, _ := c["token"].(string)
	token = strings.TrimSpace(token)
	if s.UserID <= 0 || s.AgentID == "" {
		return nil, errors.New("An agent is required.")
	}
	if token == "" || len(token) > 4096 || strings.ContainsAny(token, "\r\n\t ") {
		return nil, errors.New("Enter a valid personal access token.")
	}
	account, err := p.adapter.Identify(ctx, p.get(token))
	if err != nil {
		return nil, err
	}
	if account == "" {
		return nil, fmt.Errorf("%s did not return an account identifier.", p.spec.Label)
	}
	raw, err := json.Marshal(map[string]string{"token": token})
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
