// Package zendesk reads tickets of a Zendesk subdomain.
package zendesk

import (
	"context"
	_ "embed"
	"encoding/base64"
	"errors"
	"net/url"
	"regexp"
	"strconv"
	"strings"

	"github.com/NeoLabs-Systems/neoagent/internal/integrations"
	"github.com/NeoLabs-Systems/neoagent/internal/integrations/tokenapp"
)

//go:embed provider.json
var spec []byte

func New(svc *integrations.Services) *tokenapp.Provider {
	return tokenapp.New(svc, spec, tokenapp.Adapter{
		Fields: []string{"email", "subdomain"},
		BaseURLFor: func(creds map[string]string) (string, error) {
			if !subdomain.MatchString(creds["subdomain"]) {
				return "", errors.New("Enter the subdomain, for example acme for acme.zendesk.com.")
			}
			return "https://" + creds["subdomain"] + ".zendesk.com", nil
		},
		Headers: func(creds map[string]string) map[string]string {
			basic := base64.StdEncoding.EncodeToString([]byte(creds["email"] + "/token:" + creds["token"]))
			return map[string]string{"Authorization": "Basic " + basic, "Accept": "application/json"}
		},
		Identify: identify,
		Execute:  execute,
	})
}

var subdomain = regexp.MustCompile(`^[a-z0-9][a-z0-9-]{0,60}$`)

func identify(ctx context.Context, get tokenapp.Get) (string, error) {
	var me struct {
		User struct {
			ID    int64  `json:"id"`
			Email string `json:"email"`
		} `json:"user"`
	}
	if err := get(ctx, "/api/v2/users/me.json", nil, &me); err != nil {
		return "", err
	}
	if me.User.Email != "" {
		return me.User.Email, nil
	}
	if me.User.ID <= 0 {
		return "", errors.New("Zendesk did not return a user.")
	}
	return "agent-" + strconv.FormatInt(me.User.ID, 10), nil
}

type ticket struct {
	ID          int64  `json:"id"`
	Subject     string `json:"subject"`
	Status      string `json:"status"`
	Priority    string `json:"priority"`
	Type        string `json:"type"`
	RequesterID int64  `json:"requester_id"`
	AssigneeID  int64  `json:"assignee_id"`
	CreatedAt   string `json:"created_at"`
	UpdatedAt   string `json:"updated_at"`
}

func execute(ctx context.Context, get tokenapp.Get, name string, args map[string]any) (any, error) {
	switch name {
	case "zendesk_list_tickets":
		query := url.Values{"per_page": []string{"20"}, "sort_by": []string{"updated_at"}, "sort_order": []string{"desc"}}
		var body struct {
			Tickets []ticket `json:"tickets"`
			Count   int      `json:"count"`
		}
		if err := get(ctx, "/api/v2/tickets.json", query, &body); err != nil {
			return nil, err
		}
		return map[string]any{"tickets": body.Tickets, "count": body.Count}, nil
	case "zendesk_get_ticket":
		id, ok := tokenapp.PositiveInteger(args["ticket_id"])
		if !ok {
			return nil, errors.New("ticket_id must be a ticket ID from zendesk_list_tickets.")
		}
		var body struct {
			Ticket ticket `json:"ticket"`
		}
		if err := get(ctx, "/api/v2/tickets/"+strconv.FormatInt(id, 10)+".json", nil, &body); err != nil {
			return nil, err
		}
		return body.Ticket, nil
	case "zendesk_search":
		text, _ := args["query"].(string)
		text = strings.TrimSpace(text)
		if text == "" || len(text) > 200 || strings.ContainsAny(text, "\r\n\t") {
			return nil, errors.New("query must be one line of 1 to 200 characters.")
		}
		var body struct {
			Results []map[string]any `json:"results"`
			Count   int              `json:"count"`
		}
		if err := get(ctx, "/api/v2/search.json", url.Values{"query": []string{text}}, &body); err != nil {
			return nil, err
		}
		return map[string]any{"results": body.Results, "count": body.Count}, nil
	default:
		return nil, errors.New("Unknown Zendesk tool.")
	}
}
