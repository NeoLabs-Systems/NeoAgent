// Package gitlab provides read-only project and issue discovery on GitLab.com.
package gitlab

import (
	"context"
	_ "embed"
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"net/url"
	"strconv"
	"strings"

	"github.com/NeoLabs-Systems/neoagent/internal/integrations"
	"github.com/NeoLabs-Systems/neoagent/internal/integrations/tokenapp"
)

//go:embed provider.json
var spec []byte

func New(svc *integrations.Services) *tokenapp.Provider {
	return tokenapp.New(svc, spec, tokenapp.Adapter{BaseURL: "https://gitlab.com", Identify: identify, Execute: execute})
}

func identify(ctx context.Context, get tokenapp.Get) (string, error) {
	var user struct{ ID int64 }
	if err := get(ctx, "/api/v4/user", nil, &user); err != nil {
		return "", err
	}
	if user.ID <= 0 {
		return "", errors.New("GitLab did not return a user ID.")
	}
	return fmt.Sprintf("GitLab #%d", user.ID), nil
}

type project struct {
	ID   int64  `json:"id"`
	Name string `json:"path_with_namespace"`
	URL  string `json:"web_url"`
}
type issue struct {
	IID   int64  `json:"iid"`
	Title string `json:"title"`
	State string `json:"state"`
	URL   string `json:"web_url"`
}

// JSON decoders in the tool runtimes use both json.Number and float64.
// Do not convert through fmt.Sprint: common GitLab IDs then become 1.23e+07.
func positiveID(value any) (int64, bool) {
	var n int64
	switch v := value.(type) {
	case int:
		n = int64(v)
	case int64:
		n = v
	case float64:
		if math.Trunc(v) != v || v < 1 || v > (1<<53)-1 {
			return 0, false
		}
		n = int64(v)
	case json.Number:
		var err error
		n, err = v.Int64()
		if err != nil {
			return 0, false
		}
	default:
		return 0, false
	}
	return n, n > 0
}

func execute(ctx context.Context, get tokenapp.Get, name string, args map[string]any) (any, error) {
	const size = 20
	page := 1
	if value, ok := args["page"]; ok {
		n, err := strconv.Atoi(fmt.Sprint(value))
		if err != nil || n < 1 || n > 10000 {
			return nil, errors.New("page must be between 1 and 10000.")
		}
		page = n
	}
	q := url.Values{"page": {strconv.Itoa(page)}, "per_page": {strconv.Itoa(size)}}
	switch name {
	case "gitlab_list_projects":
		q.Set("membership", "true")
		q.Set("simple", "true")
		q.Set("order_by", "id")
		q.Set("sort", "asc")
		if value, ok := args["search"]; ok {
			s, ok := value.(string)
			if !ok || len(s) > 200 {
				return nil, errors.New("Use a search term of at most 200 bytes.")
			}
			if s = strings.TrimSpace(s); s != "" {
				q.Set("search", s)
			}
		}
		var rows []project
		if err := get(ctx, "/api/v4/projects", q, &rows); err != nil {
			return nil, err
		}
		return rows, nil
	case "gitlab_list_issues", "gitlab_get_issue":
		id, ok := positiveID(args["project_id"])
		if !ok {
			return nil, errors.New("A numeric project_id from gitlab_list_projects is required.")
		}
		path := fmt.Sprintf("/api/v4/projects/%d/issues", id)
		if name == "gitlab_get_issue" {
			iid, ok := positiveID(args["issue_iid"])
			if !ok {
				return nil, errors.New("A numeric issue_iid within the selected project is required.")
			}
			var detail struct {
				issue
				Description string   `json:"description"`
				Labels      []string `json:"labels"`
			}
			if err := get(ctx, fmt.Sprintf("%s/%d", path, iid), nil, &detail); err != nil {
				return nil, err
			}
			return detail, nil
		}
		q.Set("state", "opened")
		q.Set("order_by", "created_at")
		q.Set("sort", "desc")
		var rows []issue
		if err := get(ctx, path, q, &rows); err != nil {
			return nil, err
		}
		return rows, nil
	default:
		return nil, errors.New("Unknown GitLab tool.")
	}
}
