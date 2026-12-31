package library

import (
	"fmt"
	"net/http"
	"strings"
	"testing"
	"time"
)

var plan = Run{ID: "plan", AgentID: "main", UserID: 1}

// heard waits until the apps of account 1 were told of a change.
func (f *fixture) heard(t *testing.T) {
	t.Helper()
	select {
	case <-f.told:
	case <-time.After(5 * time.Second):
		t.Fatal("the apps heard nothing")
	}
}

func (f *fixture) put(computer string, files ...File) {
	f.computers.mu.Lock()
	defer f.computers.mu.Unlock()
	f.computers.files[computer] = files
}

func (f *fixture) paths(t *testing.T) string {
	t.Helper()
	var out string
	if err := f.db.R.QueryRow(`SELECT COALESCE(group_concat(device || ':' || path || CASE folder WHEN 1 THEN '/' ELSE '' END || '=' || run_id, ' '), '')
		FROM (SELECT * FROM workspace_files ORDER BY device, path)`).Scan(&out); err != nil {
		t.Fatal(err)
	}
	return out
}

// What a run changed on the computers it used is listed once it is over.
func TestFilesOfARun(t *testing.T) {
	t.Parallel()
	f := setup(t)
	now := time.Now()
	f.put("cloud", File{Path: "report.md", Size: 3, Changed: now}, File{Path: "old.md", Changed: now.Add(-time.Hour)}, File{Path: ".cache/x", Changed: now},
		File{Path: "app/node_modules/a.js", Changed: now})
	f.service.Working(plan, "cloud")
	f.service.Working(plan, "local:mac") // away, so nothing can be asked
	f.service.Working(plan, "")
	f.service.RunEnded("plan")
	f.heard(t)
	if got := f.paths(t); got != "cloud:report.md=plan" {
		t.Fatal(got)
	}
	// A later run that did not touch the file does not take it over; one that did does.
	other := Run{ID: "chat", AgentID: "second", UserID: 1}
	f.service.Working(other, "cloud")
	f.service.RunEnded("chat")
	f.heard(t)
	if got := f.paths(t); got != "cloud:report.md=plan" {
		t.Fatal(got)
	}
	f.put("cloud", File{Path: "report.md", Size: 4, Changed: time.Now()})
	f.service.Finished(other, "cloud", time.Minute)
	f.heard(t)
	if got := f.paths(t); got != "cloud:report.md=chat" {
		t.Fatal(got)
	}
	// A run that made nothing is nothing to talk about.
	f.service.RunEnded("unknown")
	select {
	case <-f.told:
		t.Fatal("told the apps about a run that did nothing")
	case <-time.After(50 * time.Millisecond):
	}
}

// Many files of one project are one folder, now and when it changes again.
func TestAProjectIsOneFolder(t *testing.T) {
	t.Parallel()
	f := setup(t)
	now := time.Now()
	files := []File{{Path: "notes.md", Changed: now}, {Path: "site/index.html", Changed: now}}
	for i := range 40 {
		files = append(files, File{Path: fmt.Sprintf("site/src/%d.js", i), Changed: now})
	}
	f.put("cloud", files[1], files[2])
	f.service.Finished(plan, "cloud", time.Minute)
	f.heard(t)
	if got := f.paths(t); got != "cloud:site/index.html=plan cloud:site/src/0.js=plan" {
		t.Fatal(got)
	}
	f.put("cloud", files...)
	f.service.Finished(plan, "cloud", time.Minute)
	f.heard(t)
	if got := f.paths(t); got != "cloud:notes.md=plan cloud:site/=plan" {
		t.Fatal(got)
	}
	for _, item := range f.list(t, "").Items {
		if item.Path == "site" && (item.Type != "folder" || item.Count != 41 || item.Size != 0) {
			t.Fatalf("%+v", item)
		}
	}
	f.service.late.Wait() // the list still compares itself with the files so far
	f.put("cloud", File{Path: "site/index.html", Changed: time.Now().Add(time.Second)}, File{Path: "site-2/index.html", Changed: now})
	f.service.Finished(Run{ID: "chat", AgentID: "second", UserID: 1}, "cloud", time.Minute)
	f.heard(t)
	if got := f.paths(t); got != "cloud:notes.md=plan cloud:site/=chat cloud:site-2/index.html=chat" {
		t.Fatal(got)
	}
}

// The list is corrected by what is really on a computer that is on.
func TestTheListFollowsTheComputers(t *testing.T) {
	t.Parallel()
	f := setup(t)
	f.exec(t, `INSERT INTO workspace_files (user_id, device, path, folder, content_type, size, changed_at) VALUES
		(1, 'cloud', 'kept.txt', 0, 'text/plain', 5, '2026-05-01T10:00:00.000Z'), (1, 'cloud', 'edited.txt', 0, 'text/plain', 5, '2026-05-01T10:01:00.000Z'),
		(1, 'cloud', 'deleted.txt', 0, 'text/plain', 5, '2026-05-01T10:02:00.000Z'), (1, 'cloud', 'a/b/c.txt', 0, 'text/plain', 5, '2026-05-01T10:03:00.000Z'),
		(1, 'local:mac', 'away.txt', 0, 'text/plain', 5, '2026-05-01T10:04:00.000Z')`)
	f.put("cloud", File{Path: "kept.txt", Size: 5, Changed: time.Date(2026, 5, 1, 9, 0, 0, 0, time.UTC)}, File{Path: "edited.txt", Size: 7, Changed: time.Date(2026, 5, 2, 0, 0, 0, 0, time.UTC)})
	if got := titles(f.list(t, "").Items); got != "away.txt | c.txt | deleted.txt | edited.txt | kept.txt" {
		t.Fatal(got)
	}
	f.heard(t)
	page := f.list(t, "")
	if got := titles(page.Items); got != "edited.txt | away.txt | kept.txt" || page.Items[0].Size != 7 {
		t.Fatal(got, page.Items)
	}
	// Looking again right away asks no computer again.
	f.service.late.Wait()
	f.computers.mu.Lock()
	asked := f.computers.asked
	f.computers.mu.Unlock()
	f.list(t, "")
	f.service.late.Wait()
	if f.computers.asked != asked {
		t.Fatal("asked the computer again")
	}
}

func TestOpeningFiles(t *testing.T) {
	t.Parallel()
	f := setup(t)
	now := time.Now()
	f.put("cloud", File{Path: "site/index.html", Size: 5, Changed: now}, File{Path: "site/css/main.css", Size: 5, Changed: now}, File{Path: "huge.bin", Size: 1000, Changed: now})
	f.exec(t, `INSERT INTO workspace_files (user_id, device, path, folder, content_type, size, changed_at) VALUES (1, 'cloud', 'gone.txt', 0, 'text/plain', 5, '2026-05-01T10:00:00.000Z')`)
	code, header, body := f.get(t, 1, "/api/library/file?device=cloud&path=site/index.html")
	if code != http.StatusOK || body != "content of site/index.html" || !strings.Contains(header.Get("Content-Security-Policy"), "sandbox") {
		t.Errorf("%d %s %v", code, body, header)
	}
	if code, _, body := f.get(t, 1, "/api/library/folder?device=cloud&path=site"); code != http.StatusOK ||
		strings.Index(body, `"title":"css"`) > strings.Index(body, `"title":"index.html"`) || !strings.Contains(body, `"path":"site"`) {
		t.Errorf("%d %s", code, body)
	}
	if code, _, body := f.get(t, 1, "/api/library/file?device=cloud&path=huge.bin"); code != http.StatusUnprocessableEntity || !strings.Contains(body, "This file is too large.") {
		t.Errorf("%d %s", code, body)
	}
	// One that is gone leaves the list.
	if code, _, _ := f.get(t, 1, "/api/library/file?device=cloud&path=gone.txt"); code != http.StatusNotFound || f.paths(t) != "" {
		t.Errorf("%d, listed %s", code, f.paths(t))
	}
	f.heard(t)
}
