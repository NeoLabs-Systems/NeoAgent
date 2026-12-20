// Package airtable browses the bases, tables and records granted to a user's token.
package airtable

import (
	"context"
	_ "embed"
	"encoding/json"
	"errors"
	"net/url"
	"regexp"
	"slices"
	"strconv"

	"github.com/NeoLabs-Systems/neoagent/internal/integrations"
	"github.com/NeoLabs-Systems/neoagent/internal/integrations/tokenapp"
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

type resource struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

type record struct {
	ID          string                     `json:"id"`
	CreatedTime string                     `json:"createdTime,omitempty"`
	Fields      map[string]json.RawMessage `json:"fields"`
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
	switch name {
	case "airtable_list_bases":
		var result struct {
			Bases  []resource `json:"bases"`
			Offset string     `json:"offset,omitempty"`
		}
		if err := get(ctx, "/v0/meta/bases", q, &result); err != nil {
			return nil, err
		}
		return result, nil
	case "airtable_list_tables", "airtable_list_records":
		base, _ := args["base_id"].(string)
		if !baseID.MatchString(base) {
			return nil, errors.New("A base_id from airtable_list_bases is required.")
		}
		if name == "airtable_list_tables" {
			var data struct {
				Tables []resource `json:"tables"`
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
		size := 20
		if value, ok := args["page_size"]; ok {
			n, ok := tokenapp.PositiveInteger(value)
			if !ok || n > 20 {
				return nil, errors.New("page_size must be an integer from 1 to 20.")
			}
			size = int(n)
		}
		q.Set("pageSize", strconv.Itoa(size))
		var result struct {
			Records []record `json:"records"`
			Offset  string   `json:"offset,omitempty"`
		}
		if err := get(ctx, "/v0/"+base+"/"+table, q, &result); err != nil {
			return nil, err
		}
		return result, nil
	default:
		return nil, errors.New("Unknown Airtable tool.")
	}
}
