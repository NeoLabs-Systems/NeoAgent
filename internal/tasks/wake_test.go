package tasks

import (
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/NeoLabs-Systems/neoagent/internal/tasks/jsv"
)

type stubWaker struct {
	woken []WakeRequest
	err   error
}

func (w *stubWaker) WakeForTask(_ context.Context, req WakeRequest) error {
	w.woken = append(w.woken, req)
	return w.err
}

func TestWakingTaskHandsItsEventOnInsteadOfRunning(t *testing.T) {
	eng := &stubEngine{resp: RunResult{RunID: "run", Result: jsv.NewObject().Set("content", "ok")}}
	rt, db, _ := newTestRuntime(t, eng)
	web, waker := &stubWeb{}, &stubWaker{}
	rt.cfg.Web, rt.cfg.Waker = web, waker
	ctx := context.Background()
	created, err := rt.CreateWakingTask(ctx, 1, "main", jsv.NewObject().Set("name", "Forum").Set("prompt", "Answer new posts").
		Set("triggerType", "web_watch").Set("triggerConfig", jsv.NewObject().Set("url", "https://forum.example/new")), `{"runId":"r"}`)
	if err != nil {
		t.Fatal(err)
	}
	if created.Val("wakesConversation") != true {
		t.Fatalf("the task does not say it wakes its conversation: %v", created)
	}
	id := int64(jsv.Number(created.Val("id")))
	poll := func() {
		rt.mu.Lock()
		clear(rt.polledAt)
		rt.mu.Unlock()
		if err := rt.pollTriggers(ctx); err != nil {
			t.Fatal(err)
		}
	}
	web.set("https://forum.example/new", "nothing yet")
	poll()
	web.set("https://forum.example/new", "Mara: hello?")
	poll()
	if len(waker.woken) != 1 || runCount(eng) != 0 {
		t.Fatalf("woken %d times, %d runs", len(waker.woken), runCount(eng))
	}
	got := waker.woken[0]
	if got.UserID != 1 || got.TaskID != id || got.Wakes != `{"runId":"r"}` || got.Prompt != "Answer new posts" || got.TriggerType != "web_watch" {
		t.Fatalf("request = %+v", got)
	}
	if !strings.Contains(got.Event, "<external_event>") || !strings.Contains(got.Event, "Mara: hello?") {
		t.Fatalf("event = %q", got.Event)
	}
	poll()
	if len(waker.woken) != 1 {
		t.Fatal("the same event was handed on twice")
	}

	// What could not be handed on comes again with the next poll.
	waker.err = errors.New("no run to be had")
	web.set("https://forum.example/new", "Ole: anyone?")
	poll()
	waker.err = nil
	poll()
	poll()
	if len(waker.woken) != 3 || !strings.Contains(waker.woken[2].Event, "Ole: anyone?") {
		t.Fatalf("woken %d times", len(waker.woken))
	}

	// The Run button runs the task itself.
	if _, err := rt.RunTaskNow(ctx, id, 1); err != nil {
		t.Fatal(err)
	}
	rt.Wait()
	if runCount(eng) != 1 || len(waker.woken) != 3 {
		t.Fatalf("%d runs, woken %d times", runCount(eng), len(waker.woken))
	}

	// Another agent's task is no news for the one that set it up.
	if _, err := db.W.Exec(`INSERT INTO agents (id, user_id, slug, display_name) VALUES ('other', 1, 'other', 'Other')`); err != nil {
		t.Fatal(err)
	}
	if updated, err := rt.UpdateTask(ctx, id, 1, jsv.NewObject().Set("name", "Forum watch")); err != nil || updated.Val("wakesConversation") != true {
		t.Fatalf("a renamed task no longer wakes: %v, %v", updated, err)
	}
	if updated, err := rt.UpdateTask(ctx, id, 1, jsv.NewObject().Set("agentId", "other")); err != nil || updated.Val("wakesConversation") != nil {
		t.Fatalf("a moved task still wakes: %v, %v", updated, err)
	}
}
