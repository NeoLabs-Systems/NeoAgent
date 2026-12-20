package google

import (
	"encoding/json"
	"net/http"
	"testing"
)

func TestDriveSearchContinuesAfterAnEmptyPage(t *testing.T) {
	const cursor = "opaque+next/page="
	const search = "name contains 'notes'"
	s, fake := setup(t)
	connect(t, s, "drive", "reader@example.test")
	fake.onFunc("GET /drive/v3/files", func(req *http.Request, _ string) (int, string) {
		params := req.URL.Query()
		if params.Get("q") != search || params.Get("pageSize") != "4" {
			t.Errorf("changed search parameters: %v", params)
		}
		switch params.Get("pageToken") {
		case "":
			return http.StatusOK, `{"files":[],"nextPageToken":"opaque+next/page="}`
		case cursor:
			return http.StatusOK, `{"files":[{"id":"notes-b","name":"Meeting notes"}]}`
		default:
			t.Errorf("wrong continuation cursor: %q", params.Get("pageToken"))
			return http.StatusBadRequest, `{"error":{"message":"Invalid test cursor."}}`
		}
	})
	type page struct {
		Count         int
		NextPageToken string
		Files         []struct{ ID string }
	}
	fetch := func(args map[string]any) page {
		t.Helper()
		var p page
		if err := json.Unmarshal([]byte(run(t, s, "google_workspace_drive_search_files", args)), &p); err != nil {
			t.Fatal(err)
		}
		return p
	}
	args := map[string]any{"query": search, "page_size": 4.0}
	first := fetch(args)
	if first.Count != 0 || len(first.Files) != 0 || first.NextPageToken != cursor {
		t.Fatalf("empty page lost its continuation: %+v", first)
	}
	args["page_token"] = first.NextPageToken
	last := fetch(args)
	if last.Count != 1 || len(last.Files) != 1 || last.Files[0].ID != "notes-b" || last.NextPageToken != "" {
		t.Fatalf("final page: %+v", last)
	}
}
