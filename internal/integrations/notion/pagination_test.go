package notion

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/NeoLabs-Systems/neoagent/internal/integrations"
	"github.com/NeoLabs-Systems/neolabs-go/oauthclient"
)

func TestReadToolsContinueFromNextCursor(t *testing.T) {
	const next = "opaque+/=cursor"
	var spec struct {
		Tools []struct {
			Name       string
			Parameters struct {
				Properties map[string]json.RawMessage
			}
		}
	}
	if err := json.Unmarshal(specJSON, &spec); err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		name, method, path string
		args               map[string]any
	}{
		{"notion_search", http.MethodPost, "/v1/search", map[string]any{"query": "meeting notes"}},
		{"notion_query_database", http.MethodPost, "/v1/databases/db/query", map[string]any{"database_id": "db"}},
		{"notion_get_block_children", http.MethodGet, "/v1/blocks/p/children", map[string]any{"block_id": "p"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var cursorParam json.RawMessage
			for _, tool := range spec.Tools {
				if tool.Name == tc.name {
					cursorParam = tool.Parameters.Properties["start_cursor"]
					break
				}
			}
			if len(cursorParam) == 0 {
				t.Error("tool schema does not expose start_cursor")
			}
			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
				if req.Method != tc.method || req.URL.Path != tc.path {
					t.Errorf("unexpected request: %s %s", req.Method, req.URL.Path)
				}
				cursor := req.URL.Query().Get("start_cursor")
				if req.Method == http.MethodPost {
					var body struct {
						Cursor string `json:"start_cursor"`
					}
					if err := json.NewDecoder(req.Body).Decode(&body); err != nil {
						t.Errorf("invalid body: %v", err)
						http.Error(w, "invalid fixture request", http.StatusBadRequest)
						return
					}
					cursor = body.Cursor
				}
				w.Header().Set("Content-Type", "application/json")
				switch cursor {
				case "":
					_, _ = fmt.Fprintf(w, `{"object":"list","results":[{"id":"first"}],"next_cursor":%q,"has_more":true}`, next)
				case next:
					_, _ = w.Write([]byte(`{"object":"list","results":[{"id":"second"}],"next_cursor":null,"has_more":false}`))
				default:
					t.Errorf("opaque cursor changed in transit: %q", cursor)
					http.Error(w, "wrong cursor", http.StatusBadRequest)
				}
			}))
			defer srv.Close()
			p := newProvider(&integrations.Services{HTTP: srv.Client()}, srv.URL)
			tcCtx := &integrations.ToolContext{Credentials: oauthclient.Credentials{"access_token": "fixture"}}
			fetch := func(wantID string) (string, bool) {
				t.Helper()
				out, err := p.execute(context.Background(), tc.name, tc.args, tcCtx)
				if err != nil {
					t.Fatal(err)
				}
				var page struct {
					Results    []struct{ ID string }
					NextCursor string `json:"next_cursor"`
					HasMore    bool   `json:"has_more"`
				}
				if err := json.Unmarshal(out.(json.RawMessage), &page); err != nil {
					t.Fatal(err)
				}
				if len(page.Results) != 1 || page.Results[0].ID != wantID {
					t.Errorf("expected record %q, got %v", wantID, page.Results)
				}
				return page.NextCursor, page.HasMore
			}
			cursor, more := fetch("first")
			if cursor != next || !more {
				t.Fatalf("first page lost the continuation: %q %t", cursor, more)
			}
			tc.args["start_cursor"] = cursor
			if cursor, more := fetch("second"); cursor != "" || more {
				t.Errorf("second page should finish the list: %q %t", cursor, more)
			}
		})
	}
}
