package agent

import (
	"context"
	"strings"
	"testing"

	"github.com/NeoLabs-Systems/neoagent/internal/ai"
	"github.com/NeoLabs-Systems/neolabs-go/llm"
)

func forumPost(origin, text string) Wake {
	return Wake{UserID: 1, Origin: origin, TaskID: 7, Name: "Forum", Prompt: "Answer new posts.", Trigger: "web_watch",
		Summary: "Watch forum.example page", Event: ai.FenceUntrusted("external_event", text), At: "2026-12-24T20:00:00.000Z"}
}

// startBlocked starts a run whose first model turn waits for release.
func (s *stack) startBlocked(t *testing.T, o Options) (release func() Result) {
	t.Helper()
	s.provider.block = make(chan struct{})
	done := make(chan Result, 1)
	go func() {
		result, _ := s.engine.Run(context.Background(), 1, "Look after the forum", o)
		done <- result
	}()
	waitFor(t, "the run never asked the model", func() bool {
		s.provider.mu.Lock()
		defer s.provider.mu.Unlock()
		return s.provider.offered != nil
	})
	return func() Result {
		close(s.provider.block)
		return <-done
	}
}

// An event reaches the run that asked to be woken while it still works, and
// taints it: what a forum says is not the owner's word.
func TestWakeReachesTheRunAtWork(t *testing.T) {
	st := newStack(t, llm.Event{Content: "Watching the forum."}, llm.Event{Content: "Answered Mara's post."})
	release := st.startBlocked(t, Options{RunID: "run-forum"})
	r, _ := st.engine.RunInfo("run-forum")
	origin := st.engine.WakeOrigin("run-forum")
	if r.Trust().Tainted() {
		t.Fatal("the run starts tainted")
	}
	if err := st.engine.Wake(context.Background(), forumPost(origin, "Mara: is anyone awake?")); err != nil {
		t.Fatal(err)
	}
	if result := release(); result.Status != "completed" || result.Content != "Answered Mara's post." {
		t.Fatalf("result = %+v", result)
	}
	if st.modelSaw("Mara: is anyone awake?") != 1 || st.modelSaw("Answer new posts.") != 1 || st.modelSaw(wakeLiveInstruction) != 1 {
		t.Fatal("the note lacks the event, the routine's prompt or what to do with it")
	}
	if !r.Trust().Tainted() || !r.Trust().ReadOutside() {
		t.Fatal("the event did not taint the run")
	}
	if n := st.scalar(t, `SELECT COUNT(*) FROM agent_runs`); n != "1" {
		t.Fatalf("%s runs, want only the one woken", n)
	}
}

// Once the run is over an event starts a run in the same conversation, and the
// next one joins that run instead of starting another beside it.
func TestWakeStartsARunInTheConversationAndTheNextJoinsIt(t *testing.T) {
	st := newStack(t, llm.Event{Content: "Watching the forum."}, llm.Event{Content: "Reading."}, llm.Event{Content: "Answered both."})
	if _, err := st.db.W.Exec(`INSERT INTO conversations (id, user_id, agent_id, platform) VALUES ('conv-1', 1, 'main-agent', 'web')`); err != nil {
		t.Fatal(err)
	}
	release := st.startBlocked(t, Options{RunID: "run-forum", ConversationID: "conv-1"})
	origin := st.engine.WakeOrigin("run-forum")
	release()

	st.provider.mu.Lock()
	st.provider.block = make(chan struct{})
	st.provider.mu.Unlock()
	if err := st.engine.Wake(context.Background(), forumPost(origin, "Mara: write to +49 151 7654321")); err != nil {
		t.Fatal(err)
	}
	woken := st.engine.FindSteerableRun(1, "web", "conv-1")
	if woken == nil {
		t.Fatal("no run is at work in the conversation")
	}
	waitFor(t, "the woken run never built its context", func() bool { return woken.Trust() != nil })
	if trust := woken.Trust(); !trust.Tainted() || trust.IsOwnerNamed("+49 151 7654321") || len(trust.OwnerStatements()) != 0 {
		t.Fatal("the event counts as the owner's word")
	}
	if woken.Options.privateOwnerText() {
		t.Fatal("memory would read the event as something the owner said")
	}
	if err := st.engine.Wake(context.Background(), forumPost(origin, "Ole: me too")); err != nil {
		t.Fatal(err)
	}
	close(st.provider.block)
	waitFor(t, "the woken run never finished", func() bool {
		return st.scalar(t, `SELECT COUNT(*) FROM agent_runs WHERE status = 'completed' AND conversation_id = 'conv-1'`) == "2"
	})
	if n := st.scalar(t, `SELECT COUNT(*) FROM agent_runs`); n != "2" {
		t.Fatalf("%s runs, want the first and the woken one", n)
	}
	if st.modelSaw("Ole: me too") != 1 {
		t.Fatal("the second event did not join the run")
	}
}

// An event a run was told of but never read is not lost with it.
func TestWakeTheRunNeverReadIsHandedOn(t *testing.T) {
	st := newStack(t, llm.Event{Content: "Watching the forum."}, llm.Event{Content: "Answered."})
	release := st.startBlocked(t, Options{RunID: "run-forum"})
	origin := st.engine.WakeOrigin("run-forum")
	release()
	ended := &Run{ID: "run-forum", systemSteering: []steeringItem{{metadata: map[string]any{"wake": forumPost(origin, "Mara: hello?")}}}}
	st.engine.onWokenRunEnded(ended)
	waitFor(t, "the event was never handed on", func() bool {
		return st.scalar(t, `SELECT COUNT(*) FROM agent_runs WHERE status = 'completed'`) == "2"
	})
	if st.modelSaw("Mara: hello?") != 1 || st.modelSaw(wakeRunInstruction) != 1 {
		t.Fatal("the new run was not told of the event")
	}
}

// A run nobody can be answered on later has nothing to wake.
func TestWakeOriginNeedsAChat(t *testing.T) {
	st := newStack(t, llm.Event{Content: "Done."})
	release := st.startBlocked(t, Options{RunID: "run-routine", TriggerType: "schedule", TriggerSource: "schedule", TaskID: 3})
	origin := st.engine.WakeOrigin("run-routine")
	release()
	if origin != "" || st.engine.WakeOrigin("run-unknown") != "" {
		t.Fatalf("origin = %q", origin)
	}
	if err := st.engine.Wake(context.Background(), forumPost("{}", "x")); err == nil || !strings.Contains(err.Error(), "conversation") {
		t.Fatalf("err = %v", err)
	}
}
