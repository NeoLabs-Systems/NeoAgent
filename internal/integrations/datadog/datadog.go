// Package datadog reads monitors, dashboards and incidents of a Datadog site.
package datadog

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
		Fields: []string{"app_key", "site"},
		BaseURLFor: func(creds map[string]string) (string, error) {
			if !site.MatchString(creds["site"]) {
				return "", errors.New("Enter the Datadog site, for example datadoghq.com or datadoghq.eu.")
			}
			return "https://api." + creds["site"], nil
		},
		Headers: func(creds map[string]string) map[string]string {
			return map[string]string{
				"DD-API-KEY":         creds["token"],
				"DD-APPLICATION-KEY": creds["app_key"],
			}
		},
		Identify: identify,
		Execute:  execute,
	})
}

var site = regexp.MustCompile(`^[a-z0-9]([a-z0-9-]{0,30}[a-z0-9])?(\.[a-z0-9]([a-z0-9-]{0,30}[a-z0-9])?)+$`)

func identify(ctx context.Context, get tokenapp.Get) (string, error) {
	var check struct {
		Valid bool `json:"valid"`
	}
	if err := get(ctx, "/api/v1/validate", nil, &check); err != nil {
		return "", err
	}
	if !check.Valid {
		return "", errors.New("Datadog rejected the API key.")
	}
	// The validate route only checks the API key, so one monitor page proves
	// the application key may read what the tools need.
	var monitors []map[string]any
	if err := get(ctx, "/api/v1/monitor", url.Values{"page_size": []string{"1"}}, &monitors); err != nil {
		return "", err
	}
	return "datadog", nil
}

func execute(ctx context.Context, get tokenapp.Get, name string, args map[string]any) (any, error) {
	switch name {
	case "datadog_list_monitors":
		var monitors []struct {
			ID           int64  `json:"id"`
			Name         string `json:"name"`
			Type         string `json:"type"`
			OverallState string `json:"overall_state"`
			Modified     string `json:"modified"`
		}
		if err := get(ctx, "/api/v1/monitor", nil, &monitors); err != nil {
			return nil, err
		}
		return monitors, nil
	case "datadog_list_dashboards":
		var body struct {
			Dashboards []struct {
				ID       string `json:"id"`
				Title    string `json:"title"`
				URL      string `json:"url"`
				Modified string `json:"modified"`
				Author   struct {
					Handle string `json:"handle"`
				} `json:"author"`
			} `json:"dashboards"`
		}
		if err := get(ctx, "/api/v1/dashboard", nil, &body); err != nil {
			return nil, err
		}
		return body.Dashboards, nil
	case "datadog_list_incidents":
		var body struct {
			Data []struct {
				ID         string `json:"id"`
				Attributes struct {
					Title            string `json:"title"`
					State            string `json:"state"`
					Severity         string `json:"severity"`
					Created          string `json:"created"`
					Modified         string `json:"modified"`
					CustomerImpacted bool   `json:"customer_impacted"`
				} `json:"attributes"`
			} `json:"data"`
		}
		if err := get(ctx, "/api/v2/incidents", nil, &body); err != nil {
			return nil, err
		}
		return body.Data, nil
	default:
		return nil, errors.New("Unknown Datadog tool.")
	}
}
