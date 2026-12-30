// Package sentry reads projects and issues from a Sentry organization.
package sentry

import (
	"context"
	_ "embed"
	"errors"
	"net/url"
	"regexp"
	"strings"

	"github.com/NeoLabs-Systems/neoagent/internal/integrations"
	"github.com/NeoLabs-Systems/neoagent/internal/integrations/tokenapp"
)

//go:embed provider.json
var spec []byte

func New(svc *integrations.Services) *tokenapp.Provider {
	return tokenapp.New(svc, spec, tokenapp.Adapter{
		Fields: []string{"site"},
		BaseURLFor: func(creds map[string]string) (string, error) {
			if !host.MatchString(creds["site"]) {
				return "", errors.New("Enter the Sentry host, for example sentry.io or de.sentry.io.")
			}
			return "https://" + creds["site"], nil
		},
		Identify: identify,
		Execute:  execute,
	})
}

var host = regexp.MustCompile(`^[a-z0-9]([a-z0-9-]{0,30}[a-z0-9])?(\.[a-z0-9]([a-z0-9-]{0,30}[a-z0-9])?)+$`)
var slug = regexp.MustCompile(`^[a-z0-9][a-z0-9._-]{0,99}$`)

func identify(ctx context.Context, get tokenapp.Get) (string, error) {
	var me struct {
		User *struct {
			Email string `json:"email"`
			ID    string `json:"id"`
		} `json:"user"`
	}
	if err := get(ctx, "/api/0/", nil, &me); err != nil {
		return "", err
	}
	if me.User == nil || (me.User.Email == "" && me.User.ID == "") {
		return "", errors.New("Sentry did not return a user.")
	}
	if me.User.Email != "" {
		return me.User.Email, nil
	}
	return me.User.ID, nil
}

func execute(ctx context.Context, get tokenapp.Get, name string, args map[string]any) (any, error) {
	switch name {
	case "sentry_list_organizations":
		var organizations []struct {
			ID   string `json:"id"`
			Slug string `json:"slug"`
			Name string `json:"name"`
		}
		if err := get(ctx, "/api/0/organizations/", nil, &organizations); err != nil {
			return nil, err
		}
		return organizations, nil
	case "sentry_list_projects":
		organization, _ := args["organization"].(string)
		if !slug.MatchString(organization) {
			return nil, errors.New("organization must be an organization slug from sentry_list_organizations.")
		}
		var projects []struct {
			ID     string `json:"id"`
			Slug   string `json:"slug"`
			Name   string `json:"name"`
			Status string `json:"status"`
		}
		if err := get(ctx, "/api/0/organizations/"+organization+"/projects/", nil, &projects); err != nil {
			return nil, err
		}
		return projects, nil
	case "sentry_list_issues":
		organization, _ := args["organization"].(string)
		if !slug.MatchString(organization) {
			return nil, errors.New("organization must be an organization slug from sentry_list_organizations.")
		}
		path := "/api/0/organizations/" + organization + "/issues/"
		if value, ok := args["project"]; ok {
			project, _ := value.(string)
			if !slug.MatchString(project) {
				return nil, errors.New("project must be a project slug from sentry_list_projects.")
			}
			path = "/api/0/projects/" + organization + "/" + project + "/issues/"
		}
		query := url.Values{"limit": []string{"20"}}
		if value, ok := args["query"]; ok {
			text, _ := value.(string)
			text = strings.TrimSpace(text)
			if len(text) > 200 || strings.ContainsAny(text, "\r\n\t") {
				return nil, errors.New("query must be one line of at most 200 characters.")
			}
			if text != "" {
				query.Set("query", text)
			}
		}
		var issues []struct {
			ID        string `json:"id"`
			ShortID   string `json:"shortId"`
			Title     string `json:"title"`
			Culprit   string `json:"culprit"`
			Level     string `json:"level"`
			Status    string `json:"status"`
			Count     string `json:"count"`
			LastSeen  string `json:"lastSeen"`
			Permalink string `json:"permalink"`
		}
		if err := get(ctx, path, query, &issues); err != nil {
			return nil, err
		}
		return issues, nil
	default:
		return nil, errors.New("Unknown Sentry tool.")
	}
}
