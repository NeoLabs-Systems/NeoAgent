// Package cloudflare reads zones, DNS records and Workers scripts of a scoped token.
package cloudflare

import (
	"context"
	_ "embed"
	"encoding/json"
	"errors"
	"net/url"
	"regexp"

	"github.com/NeoLabs-Systems/neoagent/internal/integrations"
	"github.com/NeoLabs-Systems/neoagent/internal/integrations/tokenapp"
)

//go:embed provider.json
var spec []byte

func New(svc *integrations.Services) *tokenapp.Provider {
	return tokenapp.New(svc, spec, tokenapp.Adapter{
		BaseURL:  "https://api.cloudflare.com",
		Identify: identify,
		Execute:  execute,
	})
}

var cloudflareID = regexp.MustCompile(`^[a-f0-9]{32}$`)

type envelope struct {
	Success bool `json:"success"`
	Errors  []struct {
		Message string `json:"message"`
	} `json:"errors"`
	Result     json.RawMessage `json:"result"`
	ResultInfo *struct {
		Page       int `json:"page"`
		PerPage    int `json:"per_page"`
		TotalCount int `json:"total_count"`
	} `json:"result_info"`
}

// call unwraps Cloudflare's {success, errors, result} envelope.
func call(ctx context.Context, get tokenapp.Get, path string, query url.Values) (json.RawMessage, *struct {
	Page       int `json:"page"`
	PerPage    int `json:"per_page"`
	TotalCount int `json:"total_count"`
}, error) {
	var body envelope
	if err := get(ctx, path, query, &body); err != nil {
		return nil, nil, err
	}
	if !body.Success {
		message := "Cloudflare rejected the request."
		if len(body.Errors) > 0 && body.Errors[0].Message != "" {
			message = "Cloudflare rejected the request: " + body.Errors[0].Message
		}
		return nil, nil, errors.New(message)
	}
	return body.Result, body.ResultInfo, nil
}

func identify(ctx context.Context, get tokenapp.Get) (string, error) {
	raw, _, err := call(ctx, get, "/client/v4/user", nil)
	if err != nil {
		return "", err
	}
	var user struct {
		ID    string `json:"id"`
		Email string `json:"email"`
	}
	if err := json.Unmarshal(raw, &user); err != nil {
		return "", errors.New("Cloudflare returned an unexpected response.")
	}
	if user.Email != "" {
		return user.Email, nil
	}
	if user.ID == "" {
		return "", errors.New("Cloudflare did not return a user.")
	}
	return user.ID, nil
}

func page(info *struct {
	Page       int `json:"page"`
	PerPage    int `json:"per_page"`
	TotalCount int `json:"total_count"`
}) map[string]any {
	result := map[string]any{}
	if info != nil {
		result["page"] = info.Page
		result["per_page"] = info.PerPage
		result["total_count"] = info.TotalCount
	}
	return result
}

func execute(ctx context.Context, get tokenapp.Get, name string, args map[string]any) (any, error) {
	switch name {
	case "cloudflare_list_accounts":
		raw, info, err := call(ctx, get, "/client/v4/accounts", url.Values{"per_page": []string{"20"}})
		if err != nil {
			return nil, err
		}
		var items []map[string]any
		if err := json.Unmarshal(raw, &items); err != nil {
			return nil, errors.New("Cloudflare returned an unexpected response.")
		}
		out := page(info)
		out["accounts"] = items
		return out, nil
	case "cloudflare_list_zones":
		raw, info, err := call(ctx, get, "/client/v4/zones", url.Values{"per_page": []string{"20"}})
		if err != nil {
			return nil, err
		}
		var items []struct {
			ID     string `json:"id"`
			Name   string `json:"name"`
			Status string `json:"status"`
			Plan   struct {
				Name string `json:"name"`
			} `json:"plan"`
		}
		if err := json.Unmarshal(raw, &items); err != nil {
			return nil, errors.New("Cloudflare returned an unexpected response.")
		}
		out := page(info)
		out["zones"] = items
		return out, nil
	case "cloudflare_list_dns_records":
		zone, _ := args["zone_id"].(string)
		if !cloudflareID.MatchString(zone) {
			return nil, errors.New("zone_id must be a zone ID from cloudflare_list_zones.")
		}
		raw, info, err := call(ctx, get, "/client/v4/zones/"+zone+"/dns_records", url.Values{"per_page": []string{"20"}})
		if err != nil {
			return nil, err
		}
		var items []struct {
			ID      string `json:"id"`
			Type    string `json:"type"`
			Name    string `json:"name"`
			Content string `json:"content"`
			TTL     int    `json:"ttl"`
			Proxied bool   `json:"proxied"`
		}
		if err := json.Unmarshal(raw, &items); err != nil {
			return nil, errors.New("Cloudflare returned an unexpected response.")
		}
		out := page(info)
		out["records"] = items
		return out, nil
	case "cloudflare_list_workers":
		account, _ := args["account_id"].(string)
		if !cloudflareID.MatchString(account) {
			return nil, errors.New("account_id must be an account ID from cloudflare_list_accounts.")
		}
		raw, _, err := call(ctx, get, "/client/v4/accounts/"+account+"/workers/scripts", nil)
		if err != nil {
			return nil, err
		}
		var items []struct {
			ID         string `json:"id"`
			CreatedOn  string `json:"created_on"`
			ModifiedOn string `json:"modified_on"`
		}
		if err := json.Unmarshal(raw, &items); err != nil {
			return nil, errors.New("Cloudflare returned an unexpected response.")
		}
		return items, nil
	default:
		return nil, errors.New("Unknown Cloudflare tool.")
	}
}
