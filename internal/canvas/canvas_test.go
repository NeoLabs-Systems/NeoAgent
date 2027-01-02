package canvas

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"
	"testing/fstest"

	"github.com/NeoLabs-Systems/neoagent/internal/canvas/parallel"
	"github.com/NeoLabs-Systems/neoagent/internal/schema/schematest"
	"github.com/NeoLabs-Systems/neoagent/internal/workspace"
)

// notes is a small kind of canvas: its result is the text of its files, and a
// text with "broken" in it does not build.
type notes struct {
	builds atomic.Int32
	scenes chan float64
}

func (n *notes) Info() Info {
	return Info{Kind: "notes", Purpose: "tests", Guide: "Write main.txt.", Check: "Read it once more.", Main: "main.txt",
		Exports: []Export{{Format: "txt", Label: "Text", ContentType: "text/plain"}, {Format: "film", Label: "Film", ContentType: "text/film", Rendered: true}}}
}

func (n *notes) Build(_ context.Context, src Source) (*Result, error) {
	n.builds.Add(1)
	text := src.Files["main.txt"]
	if strings.Contains(text, "broken") {
		return nil, &SourceError{Message: "it is broken", Where: "main.txt:1"}
	}
	if strings.Contains(text, "crash") {
		var g parallel.Group
		g.Go(func() { panic("out of range") })
		g.Wait()
	}
	size := src.Values["size"]
	if size == nil {
		size = 10.0
	}
	return &Result{
		Controls: []Control{{Name: "size", Label: "Size", Type: "number", Value: size, Default: 10.0}}, Facts: map[string]any{"length": len(text)},
		Scene: map[string]any{"text": "main"}, Assets: map[string]Asset{"main": {ContentType: "text/plain", Content: []byte(text)}}, Kept: text,
	}, nil
}

func (n *notes) Picture(_ context.Context, _ Source, built *Result, view json.RawMessage) (*Picture, error) {
	if strings.Contains(string(view), "moon") {
		return nil, &SourceError{Message: "there is no moon"}
	}
	return &Picture{PNG: []byte("picture of " + built.Kept.(string)), Findings: []Finding{{Kind: "look", Text: "seen"}}}, nil
}

// Export makes a film that the test turns on: it reads how far it is from scenes.
func (n *notes) Export(ctx context.Context, _ Source, built *Result, req ExportRequest) (*Output, error) {
	if req.Format == "film" {
		if string(req.Render) == `"backwards"` {
			return nil, &SourceError{Message: "a film does not run backwards"}
		}
		for {
			select {
			case done, more := <-n.scenes:
				if !more {
					return &Output{Content: []byte("film of " + built.Kept.(string) + string(req.Render)), Picture: []byte("scenes")}, nil
				}
				req.Progress(done)
			case <-ctx.Done():
				return nil, ctx.Err()
			}
		}
	}
	return &Output{Content: []byte(built.Kept.(string))}, nil
}

func (n *notes) Viewer() fs.FS { return fstest.MapFS{"viewer.js": {Data: []byte("export default 1")}} }

func (n *notes) HandEdit(files Files, edit json.RawMessage) (Files, error) {
	var text string
	if err := json.Unmarshal(edit, &text); err != nil {
		return nil, &SourceError{Message: "not a text"}
	}
	files["main.txt"] = text
	return files, nil
}

// Adopt stands for copying a picture that a source names.
func (n *notes) Adopt(_ context.Context, userID int64, files Files) Files {
	out := Files{}
	for name, text := range files {
		out[name] = strings.ReplaceAll(text, "mine.png", fmt.Sprintf("kept-by-%d.png", userID))
	}
	return out
}

// reading is a kept file.
type reading struct{ *strings.Reader }

func (reading) Close() error { return nil }

type fixture struct {
	service *Service
	module  *notes
	events  []map[string]any
}

func setup(t *testing.T) *fixture {
	t.Helper()
	db := schematest.Open(t, filepath.Join(t.TempDir(), "canvas.db"))
	if _, err := db.W.Exec(`INSERT INTO users (id, username, password) VALUES (1, 'owner', 'x'), (2, 'other', 'x')`); err != nil {
		t.Fatal(err)
	}
	f := &fixture{module: &notes{scenes: make(chan float64)}}
	f.service = New(Config{Store: &Store{DB: db}, Modules: []Module{f.module}, Keep: func(_ context.Context, _ int64, file File) (string, error) {
		return "/kept/" + file.Name + "?" + string(file.Content), nil
	}, Open: func(_ context.Context, _ int64, path string) (io.ReadSeekCloser, error) {
		_, content, _ := strings.Cut(path, "?")
		return reading{strings.NewReader(content)}, nil
	}, Emit: func(_ int64, _ string, payload any) {
		// As the app gets it.
		raw, err := json.Marshal(payload)
		if err != nil {
			t.Error(err)
		}
		var event map[string]any
		if err := json.Unmarshal(raw, &event); err != nil {
			t.Error(err)
		}
		f.events = append(f.events, event)
	}})
	return f
}

func (f *fixture) create(t *testing.T) string {
	t.Helper()
	c, err := f.service.Create(t.Context(), Owner{UserID: 1, AgentID: "ada", ConversationID: "chat"}, "notes", "My  notes")
	if err != nil {
		t.Fatal(err)
	}
	return c.ID
}

func (f *fixture) change(t *testing.T, id, author string, change Change) *State {
	t.Helper()
	state, err := f.service.Change(t.Context(), 1, id, author, change)
	if err != nil {
		t.Fatal(err)
	}
	return state
}

func write(text string) Change { return Change{Files: map[string]*string{"main.txt": &text}} }

func TestVersions(t *testing.T) {
	t.Parallel()
	f := setup(t)
	id := f.create(t)
	if state, err := f.service.OpenShown(t.Context(), 1, id); err != nil || state.Result != nil || state.Canvas.Title != "My notes" {
		t.Fatalf("an empty canvas opens as %+v, %v", state, err)
	}
	f.change(t, id, ByAgent, write("one two"))
	state := f.change(t, id, ByAgent, Change{Edits: map[string][]workspace.Edit{"": {{OldText: "two", NewText: "three"}}}, Values: Values{"size": 12.0}})
	if state.Version.Number != 2 || state.Version.Files["main.txt"] != "one three" || state.Result.Controls[0].Value != 12.0 {
		t.Fatalf("after an edit: %+v", state.Version)
	}
	if again := f.change(t, id, ByAgent, write("one three")); again.Version.Number != 2 {
		t.Errorf("a change that changes nothing made version %d", again.Version.Number)
	}

	broken := f.change(t, id, ByAgent, write("broken"))
	if broken.Version.Number != 3 || !strings.Contains(broken.Version.Problem, "main.txt:1") {
		t.Fatalf("a version that does not build: %+v", broken.Version)
	}
	shown, err := f.service.OpenShown(t.Context(), 1, id)
	if err != nil || shown.Version.Number != 2 || shown.Versions[0].Problem == "" {
		t.Fatalf("people see version %d while the newest is broken, %v", shown.Version.Number, err)
	}

	back := f.change(t, id, ByUser, Change{Restore: 2, Values: Values{"size": 20.0}})
	if back.Version.Number != 4 || back.Version.Files["main.txt"] != "one three" || back.Result.Controls[0].Value != 20.0 {
		t.Errorf("restoring gave %+v", back.Version)
	}
	if reset := f.change(t, id, ByUser, Change{Values: Values{"size": nil}}); reset.Result.Controls[0].Value != 10.0 {
		t.Errorf("a control did not go back to its default: %v", reset.Result.Controls)
	}
	last := f.events[len(f.events)-1]
	if last["id"] != id || last["conversationId"] != "chat" {
		t.Errorf("the apps heard %v", last)
	}
}

func TestEditsThatDoNotMatchChangeNothing(t *testing.T) {
	t.Parallel()
	f := setup(t)
	id := f.create(t)
	f.change(t, id, ByAgent, write("one one"))
	for _, edits := range [][]workspace.Edit{{{OldText: "one", NewText: "x"}}, {{OldText: "nine", NewText: "x"}}} {
		_, err := f.service.Change(t.Context(), 1, id, ByAgent, Change{Edits: map[string][]workspace.Edit{"main.txt": edits}})
		var mismatch *EditError
		if !errors.As(err, &mismatch) || len(mismatch.Report) == 0 {
			t.Errorf("%v gave %v", edits, err)
		}
	}
	for _, bad := range []string{"../up.txt", "a/b.txt", ".hidden", "plain"} {
		if _, err := f.service.Change(t.Context(), 1, id, ByAgent, Change{Files: map[string]*string{bad: &bad}}); err == nil {
			t.Errorf("the file name %q was taken", bad)
		}
	}
	if state, _ := f.service.Open(t.Context(), 1, id, 0); state.Version.Number != 1 {
		t.Errorf("version %d after changes that failed", state.Version.Number)
	}
}

// TestTryingControlsMakesOneVersion checks the history while a user plays with a
// slider, also when the agent looks in between.
func TestTryingControlsMakesOneVersion(t *testing.T) {
	t.Parallel()
	f := setup(t)
	tools := f.tools()
	id := f.create(t)
	f.change(t, id, ByAgent, write("text"))
	for size := range 5 {
		f.change(t, id, ByUser, Change{Values: Values{"size": float64(size)}})
	}
	state, _ := f.service.Open(t.Context(), 1, id, 0)
	if len(state.Versions) != 2 || state.Version.Values["size"] != 4.0 {
		t.Fatalf("versions = %+v", state.Versions)
	}
	if _, err := tools.Read(t.Context(), me, ReadRequest{ID: id}); err != nil {
		t.Fatal(err)
	}
	f.change(t, id, ByUser, Change{Values: Values{"size": 8.0}})
	answer, err := tools.Read(t.Context(), me, ReadRequest{ID: id})
	if err != nil || len(answer.ByUser) != 1 || answer.ByUser[0] != "control size = 8" {
		t.Errorf("the agent reads %+v, %v", answer.ByUser, err)
	}
}

func TestOldVersionsGoButTheLastGoodOneStays(t *testing.T) {
	t.Parallel()
	f := setup(t)
	id := f.create(t)
	f.change(t, id, ByAgent, write("good"))
	for i := range keptVersions + 5 {
		f.change(t, id, ByAgent, write("broken"+strings.Repeat("!", i)))
	}
	state, err := f.service.OpenShown(t.Context(), 1, id)
	if err != nil || state.Version.Number != 1 || len(state.Versions) != keptVersions+1 {
		t.Fatalf("shown version %d of %d, %v", state.Version.Number, len(state.Versions), err)
	}
}

func TestCanvasesBelongToTheirAccount(t *testing.T) {
	t.Parallel()
	f := setup(t)
	id := f.create(t)
	f.change(t, id, ByAgent, write("secret"))
	if _, err := f.service.Open(t.Context(), 2, id, 0); err == nil {
		t.Error("another account opened the canvas")
	}
	if _, err := f.service.Change(t.Context(), 2, id, ByUser, write("mine")); err == nil {
		t.Error("another account changed the canvas")
	}
	if err := f.service.Remove(t.Context(), 2, id); err == nil {
		t.Error("another account removed the canvas")
	}
	if list, _ := f.service.List(t.Context(), 2, Filter{}); len(list) != 0 {
		t.Errorf("another account sees %v", list)
	}
	if list, _ := f.service.List(t.Context(), 1, Filter{AgentID: "ada", ConversationID: "chat"}); len(list) != 1 {
		t.Error("the owner does not see the canvas")
	}
	if list, _ := f.service.List(t.Context(), 1, Filter{AgentID: "bob"}); len(list) != 0 {
		t.Error("the canvas shows up at another agent")
	}
	if err := f.service.Remove(t.Context(), 1, id); err != nil {
		t.Fatal(err)
	}
	if _, err := f.service.Open(t.Context(), 1, id, 0); err == nil {
		t.Error("a removed canvas still opens")
	}
}

func TestBuildsAreShared(t *testing.T) {
	t.Parallel()
	f := setup(t)
	id := f.create(t)
	f.change(t, id, ByAgent, write("text"))
	for range 3 {
		if _, err := f.service.Open(t.Context(), 1, id, 0); err != nil {
			t.Fatal(err)
		}
	}
	if n := f.module.builds.Load(); n != 1 {
		t.Errorf("built %d times, want once", n)
	}
	key, r, err := f.service.Preview(t.Context(), 1, id, 1, Values{"size": 30.0})
	if err != nil || r.Controls[0].Value != 30.0 {
		t.Fatalf("preview: %+v, %v", r, err)
	}
	if _, err := f.service.Asset(t.Context(), 1, id, key, "main"); err != nil {
		t.Error(err)
	}
	if state, _ := f.service.Open(t.Context(), 1, id, 0); len(state.Versions) != 1 {
		t.Error("a preview made a version")
	}
}

// A mistake in a module must not take the server along.
func TestCrashOfAModuleFailsOnlyTheBuild(t *testing.T) {
	t.Parallel()
	f := setup(t)
	id := f.create(t)
	if _, err := f.service.Change(t.Context(), 1, id, ByAgent, write("crash")); err == nil || !strings.Contains(err.Error(), "out of range") {
		t.Errorf("got %v", err)
	}
	if state := f.change(t, id, ByAgent, write("text")); state.Result == nil {
		t.Error("the canvas is lost")
	}
}

func TestFilesOfTheUserAreAdoptedWhenTheyAreWritten(t *testing.T) {
	t.Parallel()
	f := setup(t)
	id := f.create(t)
	if got := f.change(t, id, ByAgent, write("see mine.png")).Version.Files["main.txt"]; got != "see kept-by-1.png" {
		t.Errorf("the source says %q", got)
	}
	edit := Change{Edits: map[string][]workspace.Edit{"": {{OldText: "see", NewText: "mine.png and"}}}}
	if got := f.change(t, id, ByAgent, edit).Version.Files["main.txt"]; got != "kept-by-1.png and kept-by-1.png" {
		t.Errorf("after an edit it says %q", got)
	}
}
