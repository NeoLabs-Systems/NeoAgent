// Package vercel reads projects and deployments of a Vercel account.
package vercel

import (
	"context"
	_ "embed"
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
		BaseURL:  "https://api.vercel.com",
		Identify: identify,
		Execute:  execute,
	})
}

var projectID = regexp.MustCompile(`^prj_[A-Za-z0-9]{8,40}$`)
var deploymentID = regexp.MustCompile(`^dpl_[A-Za-z0-9]{8,60}$`)

func identify(ctx context.Context, get tokenapp.Get) (string, error) {
	var data struct {
		User struct {
			ID       string `json:"id"`
			Username string `json:"username"`
		} `json:"user"`
	}
	if err := get(ctx, "/v2/user", nil, &data); err != nil {
		return "", err
	}
	if data.User.ID == "" {
		return "", errors.New("Vercel did not return a user ID.")
	}
	if data.User.Username != "" {
		return data.User.Username, nil
	}
	return data.User.ID, nil
}

func execute(ctx context.Context, get tokenapp.Get, name string, args map[string]any) (any, error) {
	switch name {
	case "vercel_list_projects":
		var data struct {
			Projects []struct {
				ID        string `json:"id"`
				Name      string `json:"name"`
				Framework string `json:"framework"`
				UpdatedAt int64  `json:"updatedAt"`
				Link      *struct {
					Type string `json:"type"`
					Repo string `json:"repo"`
				} `json:"link"`
			} `json:"projects"`
		}
		query := url.Values{"limit": []string{"20"}}
		if err := get(ctx, "/v9/projects", query, &data); err != nil {
			return nil, err
		}
		return data.Projects, nil
	case "vercel_list_deployments":
		query := url.Values{"limit": []string{"20"}}
		if value, ok := args["project_id"]; ok {
			id, _ := value.(string)
			if !projectID.MatchString(id) {
				return nil, errors.New("project_id must be a project ID from vercel_list_projects.")
			}
			query.Set("projectId", id)
		}
		var data struct {
			Deployments []struct {
				UID     string `json:"uid"`
				Name    string `json:"name"`
				URL     string `json:"url"`
				State   string `json:"state"`
				Target  string `json:"target"`
				Created int64  `json:"created"`
				Creator struct {
					Username string `json:"username"`
				} `json:"creator"`
			} `json:"deployments"`
		}
		if err := get(ctx, "/v6/deployments", query, &data); err != nil {
			return nil, err
		}
		return data.Deployments, nil
	case "vercel_get_deployment":
		id, _ := args["deployment_id"].(string)
		if !deploymentID.MatchString(id) {
			return nil, errors.New("deployment_id must be a deployment ID from vercel_list_deployments.")
		}
		var data struct {
			ID           string `json:"id"`
			Name         string `json:"name"`
			URL          string `json:"url"`
			State        string `json:"state"`
			Target       string `json:"target"`
			Created      int64  `json:"created"`
			Ready        int64  `json:"ready"`
			BuildingAt   int64  `json:"buildingAt"`
			ErrorCode    string `json:"errorCode"`
			ErrorMessage string `json:"errorMessage"`
		}
		if err := get(ctx, "/v13/deployments/"+id, nil, &data); err != nil {
			return nil, err
		}
		return data, nil
	default:
		return nil, errors.New("Unknown Vercel tool.")
	}
}
