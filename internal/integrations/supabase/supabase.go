// Package supabase reads projects and Edge Functions through the management API.
package supabase

import (
	"context"
	_ "embed"
	"errors"
	"regexp"

	"github.com/NeoLabs-Systems/neoagent/internal/integrations"
	"github.com/NeoLabs-Systems/neoagent/internal/integrations/tokenapp"
)

//go:embed provider.json
var spec []byte

func New(svc *integrations.Services) *tokenapp.Provider {
	return tokenapp.New(svc, spec, tokenapp.Adapter{
		BaseURL:  "https://api.supabase.com",
		Identify: identify,
		Execute:  execute,
	})
}

var projectRef = regexp.MustCompile(`^[a-z]{20}$`)

func identify(ctx context.Context, get tokenapp.Get) (string, error) {
	var organizations []struct {
		ID   string `json:"id"`
		Slug string `json:"slug"`
	}
	if err := get(ctx, "/v1/organizations", nil, &organizations); err != nil {
		return "", err
	}
	if len(organizations) == 0 {
		return "supabase", nil
	}
	if organizations[0].Slug != "" {
		return organizations[0].Slug, nil
	}
	return organizations[0].ID, nil
}

func execute(ctx context.Context, get tokenapp.Get, name string, args map[string]any) (any, error) {
	switch name {
	case "supabase_list_organizations":
		var organizations []struct {
			ID   string `json:"id"`
			Name string `json:"name"`
			Slug string `json:"slug"`
		}
		if err := get(ctx, "/v1/organizations", nil, &organizations); err != nil {
			return nil, err
		}
		return organizations, nil
	case "supabase_list_projects":
		var projects []struct {
			ID             string `json:"id"`
			Name           string `json:"name"`
			OrganizationID string `json:"organization_id"`
			Region         string `json:"region"`
			Status         string `json:"status"`
			CreatedAt      string `json:"created_at"`
		}
		if err := get(ctx, "/v1/projects", nil, &projects); err != nil {
			return nil, err
		}
		return projects, nil
	case "supabase_get_project":
		ref, _ := args["project_ref"].(string)
		if !projectRef.MatchString(ref) {
			return nil, errors.New("project_ref must be the project ID from supabase_list_projects.")
		}
		var project map[string]any
		if err := get(ctx, "/v1/projects/"+ref, nil, &project); err != nil {
			return nil, err
		}
		return project, nil
	case "supabase_list_edge_functions":
		ref, _ := args["project_ref"].(string)
		if !projectRef.MatchString(ref) {
			return nil, errors.New("project_ref must be the project ID from supabase_list_projects.")
		}
		var functions []struct {
			ID        string `json:"id"`
			Slug      string `json:"slug"`
			Name      string `json:"name"`
			Status    string `json:"status"`
			UpdatedAt string `json:"updated_at"`
		}
		if err := get(ctx, "/v1/projects/"+ref+"/functions", nil, &functions); err != nil {
			return nil, err
		}
		return functions, nil
	default:
		return nil, errors.New("Unknown Supabase tool.")
	}
}
