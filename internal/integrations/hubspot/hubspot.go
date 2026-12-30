// Package hubspot reads contacts, companies and deals of a private app token.
package hubspot

import (
	"context"
	_ "embed"
	"errors"
	"net/url"
	"regexp"
	"strconv"

	"github.com/NeoLabs-Systems/neoagent/internal/integrations"
	"github.com/NeoLabs-Systems/neoagent/internal/integrations/tokenapp"
)

//go:embed provider.json
var spec []byte

func New(svc *integrations.Services) *tokenapp.Provider {
	return tokenapp.New(svc, spec, tokenapp.Adapter{
		BaseURL:  "https://api.hubapi.com",
		Identify: identify,
		Execute:  execute,
	})
}

var cursor = regexp.MustCompile(`^[A-Za-z0-9=_.-]{1,200}$`)

func identify(ctx context.Context, get tokenapp.Get) (string, error) {
	var data struct {
		PortalID int64 `json:"portalId"`
	}
	if err := get(ctx, "/account-info/v3/details", nil, &data); err != nil {
		return "", err
	}
	if data.PortalID <= 0 {
		return "", errors.New("HubSpot did not return a portal ID.")
	}
	return "portal-" + strconv.FormatInt(data.PortalID, 10), nil
}

func execute(ctx context.Context, get tokenapp.Get, name string, args map[string]any) (any, error) {
	object, properties := "", ""
	switch name {
	case "hubspot_list_contacts":
		object, properties = "contacts", "email,firstname,lastname,company,lifecyclestage"
	case "hubspot_list_companies":
		object, properties = "companies", "name,domain,industry"
	case "hubspot_list_deals":
		object, properties = "deals", "dealname,dealstage,amount,closedate"
	default:
		return nil, errors.New("Unknown HubSpot tool.")
	}
	query := url.Values{"limit": []string{"20"}, "properties": []string{properties}}
	if value, ok := args["after"]; ok {
		after, _ := value.(string)
		if !cursor.MatchString(after) {
			return nil, errors.New("after must be a paging cursor from the previous page.")
		}
		query.Set("after", after)
	}
	var body struct {
		Results []struct {
			ID         string            `json:"id"`
			Properties map[string]string `json:"properties"`
			CreatedAt  string            `json:"createdAt"`
			UpdatedAt  string            `json:"updatedAt"`
		} `json:"results"`
		Paging *struct {
			Next struct {
				After string `json:"after"`
			} `json:"next"`
		} `json:"paging"`
	}
	if err := get(ctx, "/crm/v3/objects/"+object, query, &body); err != nil {
		return nil, err
	}
	out := map[string]any{"results": body.Results}
	if body.Paging != nil && body.Paging.Next.After != "" {
		out["after"] = body.Paging.Next.After
	}
	return out, nil
}
