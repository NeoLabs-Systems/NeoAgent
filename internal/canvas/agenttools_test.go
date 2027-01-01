package canvas

import (
	"context"
	"encoding/json"
	"slices"
	"strings"
	"testing"
)

var me = Caller{Owner: Owner{UserID: 1, AgentID: "ada", ConversationID: "chat"}}

func (f *fixture) tools() *AgentTools {
	return &AgentTools{Service: f.service, Keep: func(_ context.Context, _ int64, file File) (string, error) {
		return "/kept/" + file.Name + "?" + string(file.Content), nil
	}}
}

func TestAgentMakesACanvas(t *testing.T) {
	t.Parallel()
	f := setup(t)
	tools, ctx := f.tools(), t.Context()
	if a, err := tools.Open(ctx, me, OpenRequest{}); err != nil || len(a.Kinds) != 1 || a.Kinds[0].Kind != "notes" || len(a.Canvases) != 0 {
		t.Fatalf("what there is: %+v, %v", a, err)
	}
	if a, _ := tools.Open(ctx, me, OpenRequest{Kind: "music"}); a.Success || a.Error == "" || len(a.Kinds) == 0 {
		t.Errorf("an unknown kind gave %+v", a)
	}
	opened, err := tools.Open(ctx, me, OpenRequest{Kind: "notes", Title: "List"})
	if err != nil || opened.Guide != "Write main.txt." || !strings.Contains(opened.Note, "main.txt") {
		t.Fatalf("open: %+v, %v", opened, err)
	}

	made, err := tools.Edit(ctx, me, opened.ID, write("hello"))
	if err != nil || !made.Success || made.Version != 1 || made.Picture != "/kept/list.png?picture of hello" || made.Controls["size"] != 10.0 || len(made.Findings) != 1 || made.Note != "Read it once more." {
		t.Fatalf("edit: %+v, %v", made, err)
	}
	pictured := func() (picture string) {
		_ = f.service.cfg.Store.DB.R.QueryRow(`SELECT picture FROM canvases WHERE id = ?`, opened.ID).Scan(&picture)
		return picture
	}
	if got := pictured(); got != made.Picture {
		t.Errorf("remembers %q as its picture", got)
	}
	if made.Files != nil || made.Guide != "" {
		t.Error("the answer to an edit repeats what the agent knows")
	}
	broken, _ := tools.Edit(ctx, me, opened.ID, write("broken"))
	if broken.Success || !strings.Contains(broken.Error, "main.txt:1") || broken.Picture != "" || broken.Note == "" {
		t.Errorf("a broken version: %+v", broken)
	}
	saved, err := tools.Export(ctx, me, opened.ID, ExportRequest{Format: "txt"})
	if err != nil || saved.Path != "/kept/list.txt?hello" || saved.Version != 1 {
		t.Errorf("export: %+v, %v", saved, err)
	}
	if _, err := tools.Export(ctx, me, opened.ID, ExportRequest{Format: "doc"}); err == nil || !strings.Contains(err.Error(), "txt") {
		t.Errorf("an unknown format gave %v", err)
	}

	read, err := tools.Read(ctx, me, ReadRequest{ID: opened.ID, Version: 1, Files: []string{"main.txt"}, View: json.RawMessage(`{"from":"moon"}`)})
	if err != nil || read.Files["main.txt"] != "hello" || len(read.Versions) != 2 || !strings.Contains(read.Note, "no moon") {
		t.Errorf("read: %+v, %v", read, err)
	}
}

func TestTheAppHearsInWhichRunsACanvasCameUp(t *testing.T) {
	t.Parallel()
	f := setup(t)
	tools, ctx := f.tools(), t.Context()
	in := func(run string) Caller { c := me; c.RunID = run; return c }
	last := func() []any { runs, _ := f.events[len(f.events)-1]["runs"].([]any); return runs }

	opened, err := tools.Open(ctx, in("r1"), OpenRequest{Kind: "notes", Title: "List"})
	if err != nil {
		t.Fatal(err)
	}
	if got := last(); !slices.Equal(got, []any{"r1"}) {
		t.Errorf("a new canvas is told with runs %v", got)
	}
	if _, err := tools.Edit(ctx, in("r1"), opened.ID, write("hello")); err != nil {
		t.Fatal(err)
	}
	f.change(t, opened.ID, ByUser, write("mine"))
	if got := last(); !slices.Equal(got, []any{"r1"}) {
		t.Errorf("after more work in the same run and by the user: %v", got)
	}
	if _, err := tools.Open(ctx, in("r2"), OpenRequest{ID: opened.ID}); err != nil {
		t.Fatal(err)
	}
	if got := last(); !slices.Equal(got, []any{"r1", "r2"}) {
		t.Errorf("after it was opened again: %v", got)
	}
	// Only looking at it is no reason to show it.
	if _, err := tools.Read(ctx, in("r3"), ReadRequest{ID: opened.ID}); err != nil {
		t.Fatal(err)
	}
	list, err := f.service.List(ctx, 1, Filter{})
	if err != nil || !slices.Equal(list[0].runs, []string{"r1", "r2"}) {
		t.Errorf("the list has %+v, %v", list, err)
	}
}

func TestAgentHearsWhatTheUserChanged(t *testing.T) {
	t.Parallel()
	f := setup(t)
	tools, ctx, id := f.tools(), t.Context(), f.create(t)
	if _, err := tools.Edit(ctx, me, id, write("mine")); err != nil {
		t.Fatal(err)
	}
	f.change(t, id, ByUser, Change{Hand: json.RawMessage(`"theirs"`), Values: Values{"size": 5.0}, Note: "bigger"})
	want := []string{"file main.txt", "control size = 5", "note: bigger"}

	refused, err := tools.Edit(ctx, me, id, write("mine again"))
	if err != nil || refused.Success || !strings.Contains(refused.Error, "canvas_read") || !slices.Equal(refused.ByUser, want) {
		t.Fatalf("writing over the user's work gave %+v, %v", refused, err)
	}
	read, err := tools.Read(ctx, me, ReadRequest{ID: id})
	if err != nil || read.Files["main.txt"] != "theirs" || !slices.Equal(read.ByUser, want) {
		t.Fatalf("read: %+v, %v", read, err)
	}
	after, err := tools.Edit(ctx, me, id, write("both"))
	if err != nil || !after.Success || after.ByUser != nil || after.Controls["size"] != 5.0 {
		t.Errorf("after reading: %+v, %v", after, err)
	}
}

func TestChatsAreToldToSendAPicture(t *testing.T) {
	t.Parallel()
	f := setup(t)
	chat := me
	chat.Chat = true
	a, err := f.tools().Open(t.Context(), chat, OpenRequest{Kind: "notes"})
	if err != nil || !strings.Contains(a.Note, "send_message") {
		t.Errorf("open from a chat: %+v, %v", a, err)
	}
}
