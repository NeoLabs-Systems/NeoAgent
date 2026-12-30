// Package linear reads issues and teams from a Linear workspace.
package linear

import (
	"context"
	_ "embed"
	"encoding/json"
	"errors"
	"net/http"
	"regexp"

	"github.com/NeoLabs-Systems/neoagent/internal/integrations"
	"github.com/NeoLabs-Systems/neoagent/internal/integrations/tokenapp"
)

//go:embed provider.json
var spec []byte

func New(svc *integrations.Services) *tokenapp.Provider {
	return tokenapp.New(svc, spec, tokenapp.Adapter{
		BaseURL: "https://api.linear.app",
		// A personal API key is sent as it is, without a Bearer prefix.
		Headers: func(creds map[string]string) map[string]string {
			return map[string]string{"Authorization": creds["token"]}
		},
		IdentifyRequest: identify,
		ExecuteRequest:  execute,
	})
}

var teamKey = regexp.MustCompile(`^[A-Z0-9]{1,10}$`)
var issueID = regexp.MustCompile(`^[A-Za-z][A-Za-z0-9]{0,9}-[0-9]{1,9}$`)

type graphqlRequest struct {
	Query     string         `json:"query"`
	Variables map[string]any `json:"variables,omitempty"`
}

func query(ctx context.Context, request tokenapp.Request, q string, vars map[string]any, dest any) error {
	var envelope struct {
		Data   json.RawMessage `json:"data"`
		Errors []struct {
			Message string `json:"message"`
		} `json:"errors"`
	}
	if err := request(ctx, http.MethodPost, "/graphql", nil, graphqlRequest{q, vars}, &envelope); err != nil {
		return err
	}
	if len(envelope.Errors) > 0 {
		return errors.New("Linear rejected the query: " + envelope.Errors[0].Message)
	}
	if len(envelope.Data) == 0 {
		return errors.New("Linear returned an unexpected response.")
	}
	if err := json.Unmarshal(envelope.Data, dest); err != nil {
		return errors.New("Linear returned an unexpected response.")
	}
	return nil
}

func identify(ctx context.Context, request tokenapp.Request) (string, error) {
	var data struct {
		Viewer struct {
			ID string `json:"id"`
		} `json:"viewer"`
	}
	if err := query(ctx, request, "query { viewer { id } }", nil, &data); err != nil {
		return "", err
	}
	if data.Viewer.ID == "" {
		return "", errors.New("Linear did not return a user ID.")
	}
	return data.Viewer.ID, nil
}

type issue struct {
	Identifier  string `json:"identifier"`
	Title       string `json:"title"`
	Description string `json:"description,omitempty"`
	Priority    int    `json:"priority"`
	URL         string `json:"url"`
	CreatedAt   string `json:"createdAt,omitempty"`
	UpdatedAt   string `json:"updatedAt"`
	State       *struct {
		Name string `json:"name"`
	} `json:"state"`
	Assignee *struct {
		Name string `json:"name"`
	} `json:"assignee"`
}

func execute(ctx context.Context, request tokenapp.Request, name string, args map[string]any) (any, error) {
	switch name {
	case "linear_list_teams":
		var data struct {
			Teams struct {
				Nodes []struct {
					ID   string `json:"id"`
					Key  string `json:"key"`
					Name string `json:"name"`
				} `json:"nodes"`
			} `json:"teams"`
		}
		if err := query(ctx, request, "query { teams(first: 50) { nodes { id key name } } }", nil, &data); err != nil {
			return nil, err
		}
		return data.Teams.Nodes, nil
	case "linear_list_issues":
		limit := 20
		if value, ok := args["limit"]; ok {
			n, ok := tokenapp.PositiveInteger(value)
			if !ok || n > 20 {
				return nil, errors.New("limit must be an integer from 1 to 20.")
			}
			limit = int(n)
		}
		vars := map[string]any{"first": limit}
		q := "query($first: Int!) { issues(first: $first) { nodes { identifier title priority url updatedAt state { name } assignee { name } } } }"
		if value, ok := args["team_key"]; ok {
			team, _ := value.(string)
			if !teamKey.MatchString(team) {
				return nil, errors.New("team_key must be a team key from linear_list_teams.")
			}
			q = "query($first: Int!, $team: String!) { issues(first: $first, filter: {team: {key: {eq: $team}}}) { nodes { identifier title priority url updatedAt state { name } assignee { name } } } }"
			vars["team"] = team
		}
		var data struct {
			Issues struct {
				Nodes []issue `json:"nodes"`
			} `json:"issues"`
		}
		if err := query(ctx, request, q, vars, &data); err != nil {
			return nil, err
		}
		return data.Issues.Nodes, nil
	case "linear_get_issue":
		id, _ := args["identifier"].(string)
		if !issueID.MatchString(id) {
			return nil, errors.New("identifier must look like ENG-123.")
		}
		var data struct {
			Issue *issue `json:"issue"`
		}
		const q = "query($id: String!) { issue(id: $id) { identifier title description priority url createdAt updatedAt state { name } assignee { name } } }"
		if err := query(ctx, request, q, map[string]any{"id": id}, &data); err != nil {
			return nil, err
		}
		if data.Issue == nil {
			return nil, errors.New("Linear did not find that issue.")
		}
		return data.Issue, nil
	default:
		return nil, errors.New("Unknown Linear tool.")
	}
}
