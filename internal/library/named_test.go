package library

import (
	"fmt"
	"net/http"
	"net/url"
	"strings"
	"testing"
	"time"
)

// An answer names a file by its path in the workspace of the computer its run
// used last, or by the address of one the server keeps.
func TestTheFileAnAnswerNames(t *testing.T) {
	t.Parallel()
	f := setup(t)
	f.fill(t)
	f.exec(t, `UPDATE agent_runs SET device_target = 'sandbox' WHERE id = 'help';
		INSERT INTO agent_steps (id, run_id, step_index, type, tool_name, tool_input) VALUES
			('1', 'chat', 1, 'tool', 'execute_command', '{"_device":{"id":"mac","label":"Mac","provider":"local"}}'),
			('2', 'chat', 2, 'tool', 'web_search', '{"query":"x"}'),
			('3', 'help', 1, 'tool', 'web_search', 'not JSON')`)
	changed := time.Date(2026, 5, 1, 11, 0, 0, 0, time.UTC)
	f.computers.list = []Computer{{ID: "cloud", State: On}, {ID: "sandbox", State: On}, {ID: "local:mac", State: On}}
	f.put("cloud", File{Path: "maker/all 50.png", Size: 7, Changed: changed}, File{Path: "same.png", Size: 1, Changed: changed})
	f.put("sandbox", File{Path: "same.png", Size: 2, Changed: changed})
	f.put("local:mac", File{Path: "same.png", Size: 3, Changed: changed})
	crowd := make([]File, wholeFolder)
	for i := range crowd {
		crowd[i] = File{Path: fmt.Sprintf("crowd/%d.png", i), Changed: changed}
	}
	f.put("local:crowd", crowd...)
	f.computers.list = append(f.computers.list, Computer{ID: "local:crowd", State: On}, Computer{ID: "local:away", State: Away})
	f.exec(t, `INSERT INTO agent_runs (id, user_id, agent_id, title, device_target) VALUES ('crowded', 1, 'main', 'x', 'local:crowd'), ('away', 1, 'main', 'x', 'local:away')`)

	for _, c := range []struct {
		user      int64
		run, path string
		code      int
		want      string // in the answer
	}{
		{1, "plan", "maker/all 50.png", 200, `{"id":"file:cloud:maker/all 50.png","type":"file","kind":"image","title":"all 50.png","name":"all 50.png","contentType":"image/png","size":7,"at":"2026-05-01T11:00:00.000Z","device":"cloud","path":"maker/all 50.png","content":"/api/library/file?device=cloud&path=maker%2Fall+50.png","preview":"/api/library/file?device=cloud&path=maker%2Fall+50.png&width=480"}`},
		{1, "plan", "/home/neo/workspace/maker/all 50.png", 200, `"path":"maker/all 50.png"`},
		{1, "plan", "./maker/../maker/all 50.png", 200, `"path":"maker/all 50.png"`},
		{1, "plan", "same.png", 200, `"device":"cloud"`},
		{1, "help", "same.png", 200, `"device":"sandbox"`},
		{1, "chat", "same.png", 200, `"device":"local:mac"`},
		{1, "", "same.png", 200, `"device":"cloud"`},
		{1, "plan", "/api/artifacts/fox/content", 200, `"title":"A red fox.png"`},
		{1, "plan", "/api/artifacts/theirs/content", 404, `LIBRARY_FILE_GONE`},
		{1, "plan", "maker/never.png", 404, `LIBRARY_FILE_GONE`},
		{1, "plan", "never/there.png", 404, `LIBRARY_FILE_GONE`},
		{1, "plan", "../../etc/passwd", 404, `LIBRARY_FILE_GONE`},
		{1, "away", "same.png", 409, `LIBRARY_COMPUTER_OFF`},
		// A folder too large to be listed whole does not say what is missing.
		{1, "crowded", "crowd/more.png", 200, `"path":"crowd/more.png"`},
		// The run of another account says nothing about where to look.
		{2, "chat", "same.png", 200, `"device":"cloud"`},
	} {
		code, _, body := f.get(t, c.user, "/api/library/named?"+url.Values{"run": {c.run}, "path": {c.path}}.Encode())
		if code != c.code || !strings.Contains(body, c.want) {
			t.Errorf("%s in %s for %d: %d %s", c.path, c.run, c.user, code, body)
		}
	}
	if code, _, _ := f.get(t, 1, "/api/library/file?device=cloud&path="+url.QueryEscape("/home/neo/workspace/maker/all 50.png")); code != http.StatusOK {
		t.Errorf("the path as agents write it: %d", code)
	}
}
