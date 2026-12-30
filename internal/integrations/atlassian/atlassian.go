// Package atlassian reads Jira issues and Confluence pages of an Atlassian site.
package atlassian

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
		Fields: []string{"email", "site"},
		BaseURLFor: func(creds map[string]string) (string, error) {
			if !siteName.MatchString(creds["site"]) {
				return "", errors.New("Enter the site subdomain, for example acme for acme.atlassian.net.")
			}
			return "https://" + creds["site"] + ".atlassian.net", nil
		},
		Headers: func(creds map[string]string) map[string]string {
			basic := base64.StdEncoding.EncodeToString([]byte(creds["email"] + ":" + creds["token"]))
			return map[string]string{"Authorization": "Basic " + basic, "Accept": "application/json"}
		},
		Identify: identify,
		Execute:  execute,
	})
}

var siteName = regexp.MustCompile(`^[a-z0-9][a-z0-9-]{1,30}$`)
var issueKey = regexp.MustCompile(`^[A-Z][A-Z0-9_]{0,19}-[0-9]{1,9}$`)
var pageID = regexp.MustCompile(`^[0-9]{1,20}$`)

func identify(ctx context.Context, get tokenapp.Get) (string, error) {
	var me struct {
		AccountID    string `json:"accountId"`
		EmailAddress string `json:"emailAddress"`
		DisplayName  string `json:"displayName"`
	}
	if err := get(ctx, "/rest/api/3/myself", nil, &me); err != nil {
		return "", err
	}
	if me.EmailAddress != "" {
		return me.EmailAddress, nil
	}
	if me.AccountID == "" {
		return "", errors.New("Atlassian did not return an account ID.")
	}
	return me.AccountID, nil
}

type jiraUser struct {
	DisplayName string `json:"displayName"`
}

type jiraIssue struct {
	Key    string `json:"key"`
	Fields struct {
		Summary     string `json:"summary"`
		Description any    `json:"description,omitempty"`
		Status      *struct {
			Name string `json:"name"`
		} `json:"status"`
		Priority *struct {
			Name string `json:"name"`
		} `json:"priority"`
		Assignee *jiraUser `json:"assignee"`
		Reporter *jiraUser `json:"reporter"`
		Created  string    `json:"created,omitempty"`
		Updated  string    `json:"updated,omitempty"`
	} `json:"fields"`
}

func execute(ctx context.Context, get tokenapp.Get, name string, args map[string]any) (any, error) {
	switch name {
	case "atlassian_jira_search":
		limit := 20
		if value, ok := args["limit"]; ok {
			n, ok := tokenapp.PositiveInteger(value)
			if !ok || n > 20 {
				return nil, errors.New("limit must be an integer from 1 to 20.")
			}
			limit = int(n)
		}
		query := url.Values{
			"maxResults": []string{strconv.Itoa(limit)},
			"fields":     []string{"summary,status,assignee,priority,updated"},
		}
		if value, ok := args["jql"]; ok {
			jql, _ := value.(string)
			if len(jql) > 1000 || strings.ContainsAny(jql, "\r\n\t") {
				return nil, errors.New("jql must be a single line of at most 1000 characters.")
			}
			if strings.TrimSpace(jql) != "" {
				query.Set("jql", jql)
			}
		}
		var body struct {
			Issues []jiraIssue `json:"issues"`
			IsLast bool        `json:"isLast"`
		}
		if err := get(ctx, "/rest/api/3/search/jql", query, &body); err != nil {
			return nil, err
		}
		return map[string]any{"issues": body.Issues, "is_last": body.IsLast}, nil
	case "atlassian_jira_get_issue":
		key, _ := args["issue_key"].(string)
		if !issueKey.MatchString(key) {
			return nil, errors.New("issue_key must look like ABC-123.")
		}
		query := url.Values{"fields": []string{"summary,description,status,assignee,priority,reporter,created,updated"}}
		var issue jiraIssue
		if err := get(ctx, "/rest/api/3/issue/"+key, query, &issue); err != nil {
			return nil, err
		}
		return issue, nil
	case "atlassian_confluence_search":
		text, _ := args["query"].(string)
		text = strings.TrimSpace(text)
		if text == "" || len(text) > 200 || strings.ContainsAny(text, "\r\n\t") {
			return nil, errors.New("query must be one line of 1 to 200 characters.")
		}
		escaped := strings.ReplaceAll(strings.ReplaceAll(text, `\`, `\\`), `"`, `\"`)
		query := url.Values{
			"cql":   []string{`text ~ "` + escaped + `"`},
			"limit": []string{"20"},
		}
		var body struct {
			Results []struct {
				Excerpt string `json:"excerpt"`
				Content struct {
					ID    string `json:"id"`
					Type  string `json:"type"`
					Title string `json:"title"`
					Links struct {
						WebUI string `json:"webui"`
					} `json:"_links"`
				} `json:"content"`
			} `json:"results"`
		}
		if err := get(ctx, "/wiki/rest/api/search", query, &body); err != nil {
			return nil, err
		}
		return body.Results, nil
	case "atlassian_confluence_get_page":
		id, _ := args["page_id"].(string)
		if !pageID.MatchString(id) {
			return nil, errors.New("page_id must be a page ID from atlassian_confluence_search.")
		}
		query := url.Values{"expand": []string{"body.storage"}}
		var page struct {
			ID    string `json:"id"`
			Type  string `json:"type"`
			Title string `json:"title"`
			Body  struct {
				Storage struct {
					Value string `json:"value"`
				} `json:"storage"`
			} `json:"body"`
			Links struct {
				WebUI string `json:"webui"`
			} `json:"_links"`
		}
		if err := get(ctx, "/wiki/rest/api/content/"+id, query, &page); err != nil {
			return nil, err
		}
		return page, nil
	default:
		return nil, errors.New("Unknown Atlassian tool.")
	}
}
