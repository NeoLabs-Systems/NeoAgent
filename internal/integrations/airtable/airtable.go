// Package airtable browses the bases, tables and records granted to a user's token.
package airtable

import (
	"context"
	_ "embed"
	"encoding/json"
	"errors"
	"github.com/NeoLabs-Systems/neoagent/internal/integrations"
	"github.com/NeoLabs-Systems/neoagent/internal/integrations/tokenapp"
	"net/url"
	"regexp"
	"slices"
)

//go:embed provider.json
var spec []byte

func New(svc *integrations.Services) *tokenapp.Provider {
	return tokenapp.New(svc, spec, tokenapp.Adapter{BaseURL: "https://api.airtable.com", Identify: identify, Execute: execute})
}

var userID = regexp.MustCompile(`^usr[[:alnum:]]{1,40}$`)
var baseID = regexp.MustCompile(`^app[[:alnum:]]{1,40}$`)
var tableID = regexp.MustCompile(`^tbl[[:alnum:]]{1,40}$`)

func identify(ctx context.Context, get tokenapp.Get) (string, error) {
	var me struct {
		ID     string
		Scopes []string
	}
	if err := get(ctx, "/v0/meta/whoami", nil, &me); err != nil {
		return "", err
	}
	if !userID.MatchString(me.ID) {
		return "", errors.New("Airtable did not return a user ID.")
	}
	if me.Scopes != nil && (!slices.Contains(me.Scopes, "schema.bases:read") || !slices.Contains(me.Scopes, "data.records:read")) {
		return "", errors.New("Grant schema.bases:read and data.records:read to the token.")
	}
	return me.ID, nil
}
func execute(ctx context.Context, get tokenapp.Get, name string, args map[string]any) (any, error) {
	q := url.Values{}
	if v, ok := args["offset"]; ok {
		offset, ok := v.(string)
		if !ok || len(offset) > 1024 {
			return nil, errors.New("Invalid Airtable page offset.")
		}
		if offset != "" {
			q.Set("offset", offset)
		}
	}
	var path string
	switch name {
	case "airtable_list_bases":
		path = "/v0/meta/bases"
	case "airtable_list_tables", "airtable_list_records":
		base, _ := args["base_id"].(string)
		if !baseID.MatchString(base) {
			return nil, errors.New("A base_id from airtable_list_bases is required.")
		}
		if name == "airtable_list_tables" {
			var data struct {
				Tables []struct {
					ID   string `json:"id"`
					Name string `json:"name"`
				} `json:"tables"`
			}
			if err := get(ctx, "/v0/meta/bases/"+base+"/tables", nil, &data); err != nil {
				return nil, err
			}
			return data, nil
		}
		table, _ := args["table_id"].(string)
		if !tableID.MatchString(table) {
			return nil, errors.New("A table_id from airtable_list_tables is required.")
		}
		path = "/v0/" + base + "/" + table
		q.Set("pageSize", "20")
	default:
		return nil, errors.New("Unknown Airtable tool.")
	}
	var data json.RawMessage
	if err := get(ctx, path, q, &data); err != nil {
		return nil, err
	}
	return data, nil
}
