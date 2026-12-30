package tokenapp_test

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"sync/atomic"
	"testing"

	"github.com/NeoLabs-Systems/neoagent/internal/integrations"
	"github.com/NeoLabs-Systems/neoagent/internal/integrations/atlassian"
	"github.com/NeoLabs-Systems/neoagent/internal/integrations/cloudflare"
	"github.com/NeoLabs-Systems/neoagent/internal/integrations/datadog"
	"github.com/NeoLabs-Systems/neoagent/internal/integrations/hubspot"
	"github.com/NeoLabs-Systems/neoagent/internal/integrations/integrationstest"
	"github.com/NeoLabs-Systems/neoagent/internal/integrations/intercom"
	"github.com/NeoLabs-Systems/neoagent/internal/integrations/linear"
	"github.com/NeoLabs-Systems/neoagent/internal/integrations/sentry"
	"github.com/NeoLabs-Systems/neoagent/internal/integrations/stripe"
	"github.com/NeoLabs-Systems/neoagent/internal/integrations/supabase"
	"github.com/NeoLabs-Systems/neoagent/internal/integrations/vercel"
	"github.com/NeoLabs-Systems/neoagent/internal/integrations/zendesk"
)

const testToken = "test-token-not-for-production"

type providerStep struct {
	name   string
	method string
	path   string
	query  string
	// match narrows a step to requests whose body contains it, for APIs that
	// use one route for everything (Linear's GraphQL).
	match    string
	args     map[string]any
	response string
	want     string
}

type providerCase struct {
	id       string
	host     string
	provider func(*integrations.Services) integrations.Provider
	config   map[string]any
	auth     func(*http.Request) bool
	// identityMatch narrows the identity response to one request body.
	identityPath  string
	identityMatch string
	identity      string
	steps         []providerStep
	badTool       string
	badArgs       map[string]any
}

func TestMoreReadOnlyProviders(t *testing.T) {
	basic := func(pair string) func(*http.Request) bool {
		return func(r *http.Request) bool {
			return r.Header.Get("Authorization") == "Basic "+base64.StdEncoding.EncodeToString([]byte(pair))
		}
	}
	bearer := func(r *http.Request) bool {
		return r.Header.Get("Authorization") == "Bearer "+testToken
	}
	atlassianEmail := "tester-at-example.invalid"
	zendeskEmail := "agent-at-example.invalid"
	zoneID := "023e105f4ecef8ad9ca31a8372d0c353"
	projectRef := "abcdefghijklmnopqrst"

	cases := []providerCase{
		{
			id: "linear", host: "api.linear.app",
			provider: func(s *integrations.Services) integrations.Provider { return linear.New(s) },
			config:   map[string]any{"token": testToken},
			auth:     func(r *http.Request) bool { return r.Header.Get("Authorization") == testToken },
			identityPath: "/graphql", identityMatch: "viewer",
			identity: `{"data":{"viewer":{"id":"user-1"}}}`,
			steps: []providerStep{
				{name: "linear_list_teams", method: "POST", path: "/graphql", match: "teams", response: `{"data":{"teams":{"nodes":[{"id":"t1","key":"ENG","name":"Engineering"}]}}}`, want: "Engineering"},
				{name: "linear_list_issues", method: "POST", path: "/graphql", match: "issues(first", args: map[string]any{"team_key": "ENG", "limit": float64(5)}, response: `{"data":{"issues":{"nodes":[{"identifier":"ENG-7","title":"Fix bug","priority":2}]}}}`, want: "ENG-7"},
				{name: "linear_get_issue", method: "POST", path: "/graphql", match: "issue(id", args: map[string]any{"identifier": "ENG-7"}, response: `{"data":{"issue":{"identifier":"ENG-7","title":"Fix bug","description":"Steps"}}}`, want: "Steps"},
			},
			badTool: "linear_get_issue", badArgs: map[string]any{"identifier": "not an issue"},
		},
		{
			id: "atlassian", host: "acme.atlassian.net",
			provider: func(s *integrations.Services) integrations.Provider { return atlassian.New(s) },
			config:   map[string]any{"token": testToken, "email": atlassianEmail, "site": "acme"},
			auth:     basic(atlassianEmail + ":" + testToken),
			identityPath: "/rest/api/3/myself",
			identity:     `{"accountId":"acc1","emailAddress":"dev-at-example.invalid"}`,
			steps: []providerStep{
				{name: "atlassian_jira_search", method: "GET", path: "/rest/api/3/search/jql", query: "fields=summary%2Cstatus%2Cassignee%2Cpriority%2Cupdated&jql=project+%3D+ABC&maxResults=20", args: map[string]any{"jql": "project = ABC"}, response: `{"issues":[{"key":"ABC-1","fields":{"summary":"Broken build"}}],"isLast":true}`, want: "ABC-1"},
				{name: "atlassian_jira_get_issue", method: "GET", path: "/rest/api/3/issue/ABC-1", query: "fields=summary%2Cdescription%2Cstatus%2Cassignee%2Cpriority%2Creporter%2Ccreated%2Cupdated", args: map[string]any{"issue_key": "ABC-1"}, response: `{"key":"ABC-1","fields":{"summary":"Broken build","description":"Steps to follow"}}`, want: "Broken build"},
				{name: "atlassian_confluence_search", method: "GET", path: "/wiki/rest/api/search", query: "cql=text+~+%22deploy%22&limit=20", args: map[string]any{"query": "deploy"}, response: `{"results":[{"content":{"id":"123","title":"Deploy guide"}}]}`, want: "Deploy guide"},
				{name: "atlassian_confluence_get_page", method: "GET", path: "/wiki/rest/api/content/123", query: "expand=body.storage", args: map[string]any{"page_id": "123"}, response: `{"id":"123","title":"Deploy guide","body":{"storage":{"value":"<p>steps</p>"}}}`, want: "steps"},
			},
			badTool: "atlassian_jira_get_issue", badArgs: map[string]any{"issue_key": "not a key"},
		},
		{
			id: "sentry", host: "sentry.io",
			provider: func(s *integrations.Services) integrations.Provider { return sentry.New(s) },
			config:   map[string]any{"token": testToken, "site": "sentry.io"},
			auth:     bearer,
			identityPath: "/api/0/",
			identity:     `{"user":{"id":"1","email":"dev-at-example.invalid"}}`,
			steps: []providerStep{
				{name: "sentry_list_organizations", method: "GET", path: "/api/0/organizations/", response: `[{"id":"1","slug":"acme","name":"Acme"}]`, want: "acme"},
				{name: "sentry_list_projects", method: "GET", path: "/api/0/organizations/acme/projects/", args: map[string]any{"organization": "acme"}, response: `[{"id":"2","slug":"backend","name":"backend"}]`, want: "backend"},
				{name: "sentry_list_issues", method: "GET", path: "/api/0/projects/acme/backend/issues/", query: "limit=20", args: map[string]any{"organization": "acme", "project": "backend"}, response: `[{"id":"9","shortId":"BACKEND-1","title":"TypeError"}]`, want: "TypeError"},
			},
			badTool: "sentry_list_projects", badArgs: map[string]any{"organization": "Not A Slug"},
		},
		{
			id: "datadog", host: "api.datadoghq.com",
			provider: func(s *integrations.Services) integrations.Provider { return datadog.New(s) },
			config:   map[string]any{"token": testToken, "app_key": "app-key", "site": "datadoghq.com"},
			auth: func(r *http.Request) bool {
				return r.Header.Get("DD-API-KEY") == testToken && r.Header.Get("DD-APPLICATION-KEY") == "app-key"
			},
			identityPath: "/api/v1/validate",
			identity:     `{"valid":true}`,
			steps: []providerStep{
				{method: "GET", path: "/api/v1/monitor", query: "page_size=1", response: `[]`},
				{name: "datadog_list_monitors", method: "GET", path: "/api/v1/monitor", response: `[{"id":1,"name":"High CPU","type":"metric alert","overall_state":"Alert"}]`, want: "High CPU"},
				{name: "datadog_list_dashboards", method: "GET", path: "/api/v1/dashboard", response: `{"dashboards":[{"id":"abc","title":"Ops"}]}`, want: "Ops"},
				{name: "datadog_list_incidents", method: "GET", path: "/api/v2/incidents", response: `{"data":[{"id":"inc1","attributes":{"title":"Outage","state":"active"}}]}`, want: "Outage"},
			},
		},
		{
			id: "cloudflare", host: "api.cloudflare.com",
			provider: func(s *integrations.Services) integrations.Provider { return cloudflare.New(s) },
			config:   map[string]any{"token": testToken},
			auth:     bearer,
			identityPath: "/client/v4/user",
			identity:     `{"success":true,"result":{"id":"u1","email":"ops-at-example.invalid"}}`,
			steps: []providerStep{
				{name: "cloudflare_list_accounts", method: "GET", path: "/client/v4/accounts", query: "per_page=20", response: `{"success":true,"result":[{"id":"` + zoneID + `","name":"Neo Labs"}],"result_info":{"page":1,"per_page":20,"total_count":1}}`, want: "Neo Labs"},
				{name: "cloudflare_list_zones", method: "GET", path: "/client/v4/zones", query: "per_page=20", response: `{"success":true,"result":[{"id":"` + zoneID + `","name":"example.com","status":"active"}]}`, want: "example.com"},
				{name: "cloudflare_list_dns_records", method: "GET", path: "/client/v4/zones/" + zoneID + "/dns_records", query: "per_page=20", args: map[string]any{"zone_id": zoneID}, response: `{"success":true,"result":[{"id":"r1","type":"A","name":"example.com","content":"dns-target.invalid"}]}`, want: "dns-target.invalid"},
				{name: "cloudflare_list_workers", method: "GET", path: "/client/v4/accounts/" + zoneID + "/workers/scripts", args: map[string]any{"account_id": zoneID}, response: `{"success":true,"result":[{"id":"my-worker"}]}`, want: "my-worker"},
			},
			badTool: "cloudflare_list_dns_records", badArgs: map[string]any{"zone_id": "not a zone"},
		},
		{
			id: "vercel", host: "api.vercel.com",
			provider: func(s *integrations.Services) integrations.Provider { return vercel.New(s) },
			config:   map[string]any{"token": testToken},
			auth:     bearer,
			identityPath: "/v2/user",
			identity:     `{"user":{"id":"usr_1","username":"neo"}}`,
			steps: []providerStep{
				{name: "vercel_list_projects", method: "GET", path: "/v9/projects", query: "limit=20", response: `{"projects":[{"id":"prj_abc12345","name":"site"}]}`, want: "site"},
				{name: "vercel_list_deployments", method: "GET", path: "/v6/deployments", query: "limit=20", response: `{"deployments":[{"uid":"dpl_abc12345","name":"site","state":"READY"}]}`, want: "READY"},
				{name: "vercel_get_deployment", method: "GET", path: "/v13/deployments/dpl_abc12345", args: map[string]any{"deployment_id": "dpl_abc12345"}, response: `{"id":"dpl_abc12345","state":"READY","errorCode":""}`, want: "READY"},
			},
			badTool: "vercel_get_deployment", badArgs: map[string]any{"deployment_id": "not a deployment"},
		},
		{
			id: "supabase", host: "api.supabase.com",
			provider: func(s *integrations.Services) integrations.Provider { return supabase.New(s) },
			config:   map[string]any{"token": testToken},
			auth:     bearer,
			identityPath: "/v1/organizations",
			identity:     `[{"id":"org1","name":"Neo","slug":"neo"}]`,
			steps: []providerStep{
				{name: "supabase_list_organizations", method: "GET", path: "/v1/organizations", response: `[{"id":"org1","name":"Neo","slug":"neo"}]`, want: "neo"},
				{name: "supabase_list_projects", method: "GET", path: "/v1/projects", response: `[{"id":"` + projectRef + `","name":"db","status":"ACTIVE_HEALTHY"}]`, want: "db"},
				{name: "supabase_get_project", method: "GET", path: "/v1/projects/" + projectRef, args: map[string]any{"project_ref": projectRef}, response: `{"id":"` + projectRef + `","name":"db","region":"eu-central-1"}`, want: "eu-central-1"},
				{name: "supabase_list_edge_functions", method: "GET", path: "/v1/projects/" + projectRef + "/functions", args: map[string]any{"project_ref": projectRef}, response: `[{"id":"f1","slug":"hello","status":"ACTIVE"}]`, want: "hello"},
			},
			badTool: "supabase_get_project", badArgs: map[string]any{"project_ref": "not a ref"},
		},
		{
			id: "stripe", host: "api.stripe.com",
			provider: func(s *integrations.Services) integrations.Provider { return stripe.New(s) },
			config:   map[string]any{"token": testToken},
			auth:     bearer,
			identityPath: "/v1/account",
			identity:     `{"id":"acct_1"}`,
			steps: []providerStep{
				{name: "stripe_list_customers", method: "GET", path: "/v1/customers", query: "limit=20", response: `{"data":[{"id":"cus_1","email":"c-at-example.invalid"}],"has_more":false}`, want: "cus_1"},
				{name: "stripe_list_subscriptions", method: "GET", path: "/v1/subscriptions", query: "limit=20&status=all", response: `{"data":[{"id":"sub_1","status":"active"}],"has_more":false}`, want: "sub_1"},
				{name: "stripe_list_invoices", method: "GET", path: "/v1/invoices", query: "limit=20", response: `{"data":[{"id":"in_1"}],"has_more":false}`, want: "in_1"},
			},
			badTool: "stripe_list_subscriptions", badArgs: map[string]any{"status": "bogus"},
		},
		{
			id: "hubspot", host: "api.hubapi.com",
			provider: func(s *integrations.Services) integrations.Provider { return hubspot.New(s) },
			config:   map[string]any{"token": testToken},
			auth:     bearer,
			identityPath: "/account-info/v3/details",
			identity:     `{"portalId":12345678}`,
			steps: []providerStep{
				{name: "hubspot_list_contacts", method: "GET", path: "/crm/v3/objects/contacts", query: "limit=20&properties=email%2Cfirstname%2Clastname%2Ccompany%2Clifecyclestage", response: `{"results":[{"id":"1","properties":{"email":"c-at-example.invalid"}}]}`, want: "c-at-example.invalid"},
				{name: "hubspot_list_companies", method: "GET", path: "/crm/v3/objects/companies", query: "limit=20&properties=name%2Cdomain%2Cindustry", response: `{"results":[{"id":"2","properties":{"name":"Acme"}}]}`, want: "Acme"},
				{name: "hubspot_list_deals", method: "GET", path: "/crm/v3/objects/deals", query: "limit=20&properties=dealname%2Cdealstage%2Camount%2Cclosedate", response: `{"results":[{"id":"3","properties":{"dealname":"Big"}}]}`, want: "Big"},
			},
			badTool: "hubspot_list_deals", badArgs: map[string]any{"after": "not a cursor!"},
		},
		{
			id: "zendesk", host: "acme.zendesk.com",
			provider: func(s *integrations.Services) integrations.Provider { return zendesk.New(s) },
			config:   map[string]any{"token": testToken, "email": zendeskEmail, "subdomain": "acme"},
			auth:     basic(zendeskEmail + "/token:" + testToken),
			identityPath: "/api/v2/users/me.json",
			identity:     `{"user":{"id":7,"email":"agent-at-example.invalid"}}`,
			steps: []providerStep{
				{name: "zendesk_list_tickets", method: "GET", path: "/api/v2/tickets.json", query: "per_page=20&sort_by=updated_at&sort_order=desc", response: `{"tickets":[{"id":42,"subject":"Printer on fire","status":"open"}],"count":1}`, want: "Printer on fire"},
				{name: "zendesk_get_ticket", method: "GET", path: "/api/v2/tickets/42.json", args: map[string]any{"ticket_id": float64(42)}, response: `{"ticket":{"id":42,"subject":"Printer on fire"}}`, want: "Printer on fire"},
				{name: "zendesk_search", method: "GET", path: "/api/v2/search.json", query: "query=status%3Aopen", args: map[string]any{"query": "status:open"}, response: `{"results":[{"id":42,"title":"Printer on fire"}],"count":1}`, want: "Printer on fire"},
			},
			badTool: "zendesk_search", badArgs: map[string]any{"query": ""},
		},
		{
			id: "intercom", host: "api.intercom.io",
			provider: func(s *integrations.Services) integrations.Provider { return intercom.New(s) },
			config:   map[string]any{"token": testToken},
			auth: func(r *http.Request) bool {
				return r.Header.Get("Authorization") == "Bearer "+testToken && r.Header.Get("Intercom-Version") == "2.11"
			},
			identityPath: "/me",
			identity:     `{"type":"admin","id":"admin1","email":"ops-at-example.invalid"}`,
			steps: []providerStep{
				{name: "intercom_list_conversations", method: "GET", path: "/conversations", query: "per_page=20", response: `{"data":[{"id":"conv1","state":"open","source":{"type":"email","subject":"Hello"}}],"total_count":1}`, want: "conv1"},
				{name: "intercom_get_conversation", method: "GET", path: "/conversations/conv1", args: map[string]any{"conversation_id": "conv1"}, response: `{"id":"conv1","state":"open"}`, want: "conv1"},
				{name: "intercom_get_contact", method: "GET", path: "/contacts/cont1", args: map[string]any{"contact_id": "cont1"}, response: `{"id":"cont1","email":"user-at-example.invalid"}`, want: "cont1"},
			},
			badTool: "intercom_get_contact", badArgs: map[string]any{"contact_id": "not a contact"},
		},
	}

	for _, c := range cases {
		t.Run(c.id, func(t *testing.T) {
			route := "/api/integrations/" + c.id + "/config"
			var requests atomic.Int64
			stack := integrationstest.New(t, func(s *integrations.Services) []integrations.Provider {
				s.HTTP = &http.Client{Transport: roundTrip(func(r *http.Request) (*http.Response, error) {
					requests.Add(1)
					var body []byte
					if r.Body != nil {
						body, _ = io.ReadAll(r.Body)
					}
					if r.URL.Scheme != "https" || r.URL.Host != c.host || !c.auth(r) {
						t.Errorf("unexpected request %s %s", r.Method, r.URL)
						return nil, fmt.Errorf("unexpected destination")
					}
					status, response := 404, ""
					if r.URL.Path == c.identityPath && (c.identityMatch == "" || strings.Contains(string(body), c.identityMatch)) {
						status, response = 200, c.identity
					} else {
						for _, step := range c.steps {
							if r.Method == step.method && r.URL.Path == step.path && r.URL.RawQuery == step.query && (step.match == "" || strings.Contains(string(body), step.match)) {
								status, response = 200, step.response
								break
							}
						}
						if status != 200 {
							t.Errorf("unexpected path %s %s", r.Method, r.URL)
						}
					}
					return &http.Response{StatusCode: status, Header: http.Header{}, Body: io.NopCloser(strings.NewReader(response)), Request: r}, nil
				})}
				return []integrations.Provider{c.provider(s)}
			}, integrations.Hooks{})

			call := func(method, path string, user int, body string, wantStatus int) string {
				t.Helper()
				got := stack.Call(t, method, path, user, body, nil)
				if got.Status != wantStatus || strings.Contains(got.Raw, testToken) {
					t.Fatalf("%s %s: %d %s", method, path, got.Status, got.Raw)
				}
				return got.Raw
			}
			if got := call("GET", "/api/integrations", 1, "", 200); !strings.Contains(got, `"id":"`+c.id+`"`) {
				t.Fatal(got)
			}
			// A missing setup field is refused before the provider is contacted.
			before := requests.Load()
			for key := range c.config {
				incomplete := map[string]any{}
				for other, value := range c.config {
					if other != key {
						incomplete[other] = value
					}
				}
				payload, _ := json.Marshal(map[string]any{"config": incomplete})
				call("PUT", route, 1, string(payload), 400)
			}
			if requests.Load() != before {
				t.Fatal("an incomplete setup contacted the provider")
			}
			payload, _ := json.Marshal(map[string]any{"config": c.config})
			call("PUT", route, 1, string(payload), 200)
			if got := call("GET", route, 1, "", 200); !strings.Contains(got, `"accountCount":1`) {
				t.Fatal(got)
			}
			ctx := context.Background()
			agent := stack.MainAgent(t, 1)
			rows, err := stack.Svc.ListConnections(ctx, 1, c.id, agent)
			if err != nil || len(rows) != 1 {
				t.Fatalf("rows=%d err=%v", len(rows), err)
			}
			if strings.Contains(rows[0].CredentialsJSON, testToken) || integrations.AccessMode(&rows[0]) != integrations.AccessReadOnly {
				t.Fatal("expected a sealed, read-only connection")
			}
			call("POST", "/api/integrations/"+c.id+"/test", 1, fmt.Sprintf(`{"connectionId":%d}`, rows[0].ID), 200)
			for _, step := range c.steps {
				if step.name == "" {
					continue
				}
				args := map[string]any{"connection_id": float64(rows[0].ID)}
				for key, value := range step.args {
					args[key] = value
				}
				result, err := stack.Mgr.ExecuteTool(ctx, 1, step.name, args, agent, integrations.ExecOptions{})
				raw, _ := json.Marshal(result)
				if err != nil || !strings.Contains(string(raw), step.want) || strings.Contains(string(raw), "omit-me") {
					t.Fatalf("%s: %s (%v)", step.name, raw, err)
				}
			}
			if c.badTool != "" {
				before = requests.Load()
				args := map[string]any{"connection_id": float64(rows[0].ID)}
				for key, value := range c.badArgs {
					args[key] = value
				}
				result, err := stack.Mgr.ExecuteTool(ctx, 1, c.badTool, args, agent, integrations.ExecOptions{})
				if _, ok := result.(*integrations.ToolFailure); !ok || err != nil {
					t.Fatalf("wanted tool failure: %T %v", result, err)
				}
				if requests.Load() != before {
					t.Fatal("an invalid argument made an outbound request")
				}
			}
		})
	}
}
