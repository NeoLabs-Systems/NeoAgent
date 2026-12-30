// Package stripe reads customers, subscriptions and invoices of a Stripe account.
package stripe

import (
	"context"
	_ "embed"
	"errors"
	"net/url"

	"github.com/NeoLabs-Systems/neoagent/internal/integrations"
	"github.com/NeoLabs-Systems/neoagent/internal/integrations/tokenapp"
)

//go:embed provider.json
var spec []byte

func New(svc *integrations.Services) *tokenapp.Provider {
	return tokenapp.New(svc, spec, tokenapp.Adapter{
		BaseURL:  "https://api.stripe.com",
		Identify: identify,
		Execute:  execute,
	})
}

var statuses = map[string]bool{
	"active": true, "trialing": true, "past_due": true, "unpaid": true, "canceled": true,
	"incomplete": true, "incomplete_expired": true, "paused": true, "all": true,
}

func identify(ctx context.Context, get tokenapp.Get) (string, error) {
	var data struct {
		ID string `json:"id"`
	}
	if err := get(ctx, "/v1/account", nil, &data); err != nil {
		return "", err
	}
	if data.ID == "" {
		return "", errors.New("Stripe did not return an account ID.")
	}
	return data.ID, nil
}

func list(ctx context.Context, get tokenapp.Get, path string, query url.Values, dest any) (any, error) {
	var body struct {
		Data    []any `json:"data"`
		HasMore bool  `json:"has_more"`
	}
	if err := get(ctx, path, query, &body); err != nil {
		return nil, err
	}
	// Each record is re-encoded into the caller's slice type.
	return map[string]any{"items": body.Data, "has_more": body.HasMore}, nil
}

func execute(ctx context.Context, get tokenapp.Get, name string, args map[string]any) (any, error) {
	switch name {
	case "stripe_list_customers":
		return list(ctx, get, "/v1/customers", url.Values{"limit": []string{"20"}}, nil)
	case "stripe_list_subscriptions":
		query := url.Values{"limit": []string{"20"}, "status": []string{"all"}}
		if value, ok := args["status"]; ok {
			status, _ := value.(string)
			if !statuses[status] {
				return nil, errors.New("status must be one of the listed subscription statuses.")
			}
			query.Set("status", status)
		}
		return list(ctx, get, "/v1/subscriptions", query, nil)
	case "stripe_list_invoices":
		return list(ctx, get, "/v1/invoices", url.Values{"limit": []string{"20"}}, nil)
	default:
		return nil, errors.New("Unknown Stripe tool.")
	}
}
