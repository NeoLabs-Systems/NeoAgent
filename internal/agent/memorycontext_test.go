package agent

import (
	"context"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/NeoLabs-Systems/neoagent/internal/ai"
	"github.com/NeoLabs-Systems/neoagent/internal/ai/dyn"
	"github.com/NeoLabs-Systems/neoagent/internal/memory"
	"github.com/NeoLabs-Systems/neolabs-go/llm"
)

// What a chat run knows about the owner: the brief in the system prompt, the
// memories the message calls up beside it (never the brief again), and their
// other chats lately. The live call gets the same brief and recall.
func TestRunsKnowTheOwnerTheSameWayEverywhere(t *testing.T) {
	st := newStack(t, llm.Event{Content: "brandt.hausverwaltung@example.de"})
	ctx := context.Background()
	mm, err := memory.New(ctx, memory.Config{DB: st.db})
	if err != nil {
		t.Fatal(err)
	}
	sources := &PromptSources{DB: st.db, Memory: mm}
	st.engine.deps.Memory = mm
	st.engine.deps.Prompts = &ai.SystemPrompts{Sources: sources}
	save := func(text, category string, importance float64) {
		t.Helper()
		if _, err := mm.SaveMemory(ctx, 1, text, category, importance, memory.SaveOptions{AgentID: "main-agent"}); err != nil {
			t.Fatal(err)
		}
	}
	// Stronger memories fill the brief; one of them matches the message well.
	inBrief := "Herr Brandt answers email within a day."
	save(inBrief, "contacts", 9)
	for i, name := range strings.Fields("Alder Basil Cedar Dahlia Elm Fennel Ginger Hazel Iris Jasmine Kale Laurel Maple Nettle Olive Poppy Quince Rowan Sage Thyme Umber Violet Willow Yarrow Zinnia Aster Briar Clover Daisy") {
		if i%2 == 0 {
			save(name+" is an old friend from school.", "contacts", 8)
		} else {
			save(name+" ships the garden plan after the review.", "projects", 8)
		}
	}
	// Weaker ones only recall brings; the second matches at two thirds of the
	// first, which a floor relative to the best match used to drop.
	callUps := []string{"Herr Brandt's email is brandt.hausverwaltung@example.de.", "Herr Brandt is Neo's landlord."}
	for _, text := range callUps {
		save(text, "contacts", 3)
	}
	if _, err := st.db.W.ExecContext(ctx, `INSERT INTO conversations (id, user_id, agent_id) VALUES ('here', 1, 'main-agent')`); err != nil {
		t.Fatal(err)
	}
	if _, err := st.db.W.ExecContext(ctx, `INSERT INTO conversations (id, user_id, agent_id, working_state_json, updated_at) VALUES ('trip', 1, 'main-agent', '{"summary":"Booked flights to Lisbon."}', ?)`,
		time.Now().UTC().Add(-time.Hour).Format(time.DateTime)); err != nil {
		t.Fatal(err)
	}

	message := "whats herr brandts email again"
	if _, err := st.engine.Run(ctx, 1, message, Options{ConversationID: "here", TriggerSource: "web", TriggerType: "user"}); err != nil {
		t.Fatal(err)
	}
	// The system prompt comes as several system messages; recall is one more.
	var system, recalled string
	for _, m := range st.provider.seen[0] {
		if text := dyn.Str(m.Content); strings.HasPrefix(text, "[Recalled context") {
			recalled = text
		} else if m.Role == "system" {
			system += text + "\n"
		}
	}
	brief, err := mm.Brief(ctx, 1, "main-agent")
	if err != nil || !slices.Contains(brief.Lines, inBrief) || slices.ContainsFunc(callUps, func(c string) bool { return slices.Contains(brief.Lines, c) }) {
		t.Fatalf("the brief is not what the test needs: %q %v", brief.Lines, err)
	}
	for _, line := range brief.Lines {
		if !strings.Contains(system, "\n- "+line) {
			t.Fatalf("the system prompt misses %q", line)
		}
		if strings.Contains(recalled, line) {
			t.Fatalf("recall repeated the brief's %q", line)
		}
	}
	callUps = append(callUps, "web chat, an hour ago: Booked flights to Lisbon.")
	for _, want := range callUps {
		if !strings.Contains(recalled, want) {
			t.Fatalf("the run missed %q in\n%s", want, recalled)
		}
	}

	sections, err := sources.VoicePersonaSections(ctx, 1, "main-agent", message)
	if err != nil {
		t.Fatal(err)
	}
	call := strings.Join(sections, "\n")
	for _, want := range append(brief.Lines, callUps...) {
		if !strings.Contains(call, want) {
			t.Fatalf("the live call missed %q", want)
		}
	}
}
