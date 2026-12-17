package tokenapp_test

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"sync/atomic"
	"testing"

	"github.com/NeoLabs-Systems/neoagent/internal/integrations"
	"github.com/NeoLabs-Systems/neoagent/internal/integrations/airtable"
	"github.com/NeoLabs-Systems/neoagent/internal/integrations/gitlab"
	"github.com/NeoLabs-Systems/neoagent/internal/integrations/integrationstest"
)

type roundTrip func(*http.Request) (*http.Response, error)

func (f roundTrip) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }

// Use the same signed-in routes, agent-scoped store and tool entry point as
// the application, with only the outbound vendor HTTP transport replaced.
func TestReadOnlyProviders(t *testing.T) {
	for _, id := range []string{"gitlab", "airtable"} {
		t.Run(id, func(t *testing.T) {
			const token = "test-token-not-for-production"
			route := "/api/integrations/" + id + "/config"
			type step struct {
				name                        string
				args                        map[string]any
				path, query, response, want string
			}
			host := "gitlab.com"
			identityPath := "/api/v4/user"
			identity := `{"id":123}`
			steps := []step{
				{"gitlab_list_projects", map[string]any{"search": "a & b", "page": 2}, "/api/v4/projects", "membership=true&order_by=id&page=2&per_page=20&search=a+%26+b&simple=true&sort=asc", `[{"id":9,"path_with_namespace":"team/sample","secret":"omit-me"}]`, "team/sample"},
				{"gitlab_list_issues", map[string]any{"project_id": float64(12345678)}, "/api/v4/projects/12345678/issues", "order_by=created_at&page=1&per_page=20&sort=desc&state=opened", `[{"iid":2,"title":"Fix bug","secret":"omit-me"}]`, "Fix bug"},
				{"gitlab_get_issue", map[string]any{"project_id": float64(12345678), "issue_iid": 2}, "/api/v4/projects/12345678/issues/2", "", `{"iid":2,"title":"Fix bug","description":"Steps to follow","labels":["backend"],"private_field":"omit-me"}`, "Steps to follow"},
			}
			if id == "airtable" {
				host = "api.airtable.com"
				identityPath = "/v0/meta/whoami"
				identity = `{"id":"usrABC","scopes":["schema.bases:read","data.records:read"]}`
				steps = []step{
					{"airtable_list_bases", map[string]any{"offset": "a/b&x"}, "/v0/meta/bases", "offset=a%2Fb%26x", `{"bases":[{"id":"app123"}],"offset":"second","unrelated":"omit-me"}`, "second"},
					{"airtable_list_tables", map[string]any{"base_id": "app123"}, "/v0/meta/bases/app123/tables", "", `{"tables":[{"id":"tblABC","name":"orders","fields":"omit-me"}]}`, "orders"},
					{"airtable_list_records", map[string]any{"base_id": "app123", "table_id": "tblABC", "page_size": 3}, "/v0/app123/tblABC", "pageSize=3", `{"records":[{"id":"recXYZ","fields":{"name":"alice"},"unrelated":"omit-me"}],"private":"omit-me"}`, "recXYZ"},
				}
			}
			var requests atomic.Int64
			stack := integrationstest.New(t, func(s *integrations.Services) []integrations.Provider {
				s.HTTP = &http.Client{Transport: roundTrip(func(r *http.Request) (*http.Response, error) {
					requests.Add(1)
					if r.Method != "GET" || r.URL.Scheme != "https" || r.URL.Host != host {
						t.Errorf("unexpected request %s %s", r.Method, r.URL)
						return nil, fmt.Errorf("unexpected destination")
					}
					status := 200
					body := identity
					headers := http.Header{}
					switch r.Header.Get("Authorization") {
					case "Bearer other-account":
						if r.URL.Path != identityPath {
							t.Errorf("wrong account used for a tool call")
						}
						if id == "airtable" {
							body = `{"id":"usrOther","scopes":["schema.bases:read","data.records:read"]}`
						} else {
							body = `{"id":456}`
						}
					case "Bearer bad":
						status = 401
						body = "bad secret-token echo"
					case "Bearer oversized":
						body = strings.Repeat("x", (1<<20)+1)
					case "Bearer rate-limited":
						status = http.StatusTooManyRequests
						headers.Set("Retry-After", "3")
					case "Bearer redirect":
						status = 302
						headers.Set("Location", "https://unauthorized.invalid/")
						body = ""
					case "Bearer " + token:
						if r.URL.Path != identityPath {
							found := false
							for _, s := range steps {
								if r.URL.Path == s.path {
									found = true
									if s.query != r.URL.RawQuery {
										t.Errorf("query %q, want %q", r.URL.RawQuery, s.query)
									}
									body = s.response
									break
								}
							}
							if !found {
								t.Errorf("unexpected path %s", r.URL)
								status = 404
							}
						}
					default:
						t.Errorf("missing/incorrect test credential")
						status = 403
					}
					return &http.Response{StatusCode: status, Header: headers, Body: io.NopCloser(strings.NewReader(body)), Request: r}, nil
				})}
				if id == "gitlab" {
					return []integrations.Provider{gitlab.New(s)}
				}
				return []integrations.Provider{airtable.New(s)}
			}, integrations.Hooks{})
			call := func(method, path string, user int, body string, status int) string {
				t.Helper()
				got := stack.Call(t, method, path, user, body, nil)
				if got.Status != status || strings.Contains(got.Raw, token) || strings.Contains(got.Raw, "secret-token echo") {
					t.Fatalf("%s %s: %d %s", method, path, got.Status, got.Raw)
				}
				return got.Raw
			}
			// Directory rows are available without leaking accounts; invalid and
			// redirected tokens leave no row, and cannot follow an off-host redirect.
			if got := call("GET", "/api/integrations", 1, "", 200); !strings.Contains(got, `"id":"`+id+`"`) {
				t.Fatal(got)
			}
			call("PUT", route, 0, `{"token":"bad"}`, 401)
			call("PUT", route, 1, `{"token":"bad"}`, 400)
			call("PUT", route, 1, `{"token":"redirect"}`, 400)
			if got := call("PUT", route, 1, `{"token":"oversized"}`, 400); !strings.Contains(got, "1 MiB") {
				t.Fatal(got)
			}
			if got := call("PUT", route, 1, `{"token":"rate-limited"}`, 400); !strings.Contains(got, "rate limit") {
				t.Fatal(got)
			}
			if got := call("GET", route, 1, "", 200); !strings.Contains(got, `"accountCount":0`) {
				t.Fatal(got)
			}
			for i := 0; i < 2; i++ {
				call("PUT", route, 1, `{"config":{"token":"`+token+`"}}`, 200)
			}
			if got := call("GET", route, 1, "", 200); !strings.Contains(got, `"accountCount":1`) {
				t.Fatal(got)
			}
			if got := call("GET", route, 2, "", 200); !strings.Contains(got, `"accountCount":0`) {
				t.Fatal(got)
			}
			ctx := context.Background()
			agent := stack.MainAgent(t, 1)
			rows, err := stack.Svc.ListConnections(ctx, 1, id, agent)
			if err != nil || len(rows) != 1 {
				t.Fatalf("rows=%d err=%v", len(rows), err)
			}
			if strings.Contains(rows[0].CredentialsJSON, token) || stack.Svc.Credentials(rows[0]).String("token") != token || integrations.AccessMode(&rows[0]) != integrations.AccessReadOnly {
				t.Fatal("expected a sealed, read-only connection")
			}
			call("POST", "/api/integrations/"+id+"/test", 1, fmt.Sprintf(`{"connectionId":%d}`, rows[0].ID), 200)
			call("PUT", route, 1, `{"token":"other-account"}`, 200)
			ambiguous, err := stack.Mgr.ExecuteTool(ctx, 1, steps[0].name, nil, agent, integrations.ExecOptions{})
			if failure, ok := ambiguous.(*integrations.ToolFailure); err != nil || !ok || !strings.Contains(failure.Error, "Multiple") {
				t.Fatalf("multiple accounts not disambiguated: %v %v", ambiguous, err)
			}
			for _, step := range steps {
				step.args["connection_id"] = float64(rows[0].ID)
				result, err := stack.Mgr.ExecuteTool(ctx, 1, step.name, step.args, agent, integrations.ExecOptions{})
				raw, _ := json.Marshal(result)
				if err != nil || !strings.Contains(string(raw), step.want) || strings.Contains(string(raw), "omit-me") {
					t.Fatalf("%s: %s (%v)", step.name, raw, err)
				}
			}
			// Bad identifiers, another user, and disconnected accounts must not
			// contact the vendor, even if a working token is stored for the owner.
			before := requests.Load()
			last := steps[len(steps)-1]
			bad := map[string]any{"connection_id": float64(rows[0].ID), "base_id": "not a base", "project_id": "not a project"}
			assertFails := func(user int, tool string, args map[string]any) {
				t.Helper()
				result, err := stack.Mgr.ExecuteTool(ctx, int64(user), tool, args, "", integrations.ExecOptions{})
				if _, ok := result.(*integrations.ToolFailure); !ok || err != nil {
					t.Fatalf("wanted tool failure: %T %v", result, err)
				}
			}
			assertFails(1, last.name, bad)
			assertFails(2, steps[0].name, steps[0].args)
			call("POST", "/api/integrations/"+id+"/disconnect", 1, fmt.Sprintf(`{"connectionId":%d}`, rows[0].ID), 200)
			assertFails(1, steps[0].name, steps[0].args)
			if requests.Load() != before {
				t.Fatal("an unavailable or invalid tool made an outbound request")
			}
		})
	}
}
