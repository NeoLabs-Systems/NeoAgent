package agent

import (
	"context"
	"strings"
	"testing"
	"time"

	"github.com/NeoLabs-Systems/neoagent/internal/ai"
	"github.com/NeoLabs-Systems/neoagent/internal/ai/prompts"
	"github.com/NeoLabs-Systems/neoagent/internal/memory"
	"github.com/NeoLabs-Systems/neoagent/internal/memory/jsx"
	"github.com/NeoLabs-Systems/neolabs-go/llm"
)

// The owner tells one agent which language to use. Every run whose words reach
// them hears of it, and of nothing that points elsewhere.
func TestOneLanguageForTheOwner(t *testing.T) {
	ctx := context.Background()
	st := newStack(t)
	mm, err := memory.New(ctx, memory.Config{DB: st.db})
	if err != nil {
		t.Fatal(err)
	}
	sources := &PromptSources{DB: st.db, Memory: mm}
	st.engine.deps.Memory, st.engine.deps.Prompts = mm, &ai.SystemPrompts{Sources: sources}
	if _, err := st.db.W.Exec(`INSERT INTO agents (id, user_id, slug, display_name) VALUES ('helper', 1, 'helper', 'Helper')`); err != nil {
		t.Fatal(err)
	}
	systemOf := func(agentID string, o Options) string {
		t.Helper()
		st.provider.turns = append(st.provider.turns, llm.Event{Content: "ok"})
		before := len(st.provider.seen)
		o.AgentID = agentID
		if _, err := st.engine.Run(ctx, 1, "Check the inbox", o); err != nil {
			t.Fatal(err)
		}
		var system []string
		for _, m := range st.provider.seen[before] {
			if text, _ := m.Content.(string); m.Role == "system" {
				system = append(system, text)
			}
		}
		return strings.Join(system, "\n")
	}

	if got := ownerLanguage(ctx, st.db, mm, 1, "main-agent"); got != "" {
		t.Errorf("nothing is known yet, got %q", got)
	}
	if _, err := st.db.W.Exec(`INSERT INTO user_settings (user_id, key, value) VALUES (1, 'ui_language', '"fr"')`); err != nil {
		t.Fatal(err)
	}
	if got := systemOf("helper", Options{}); !strings.Contains(got, `The language of their app is "fr"`) {
		t.Error("without a wish the app's language was not named")
	}

	const wish = "Please always talk to me in German."
	cue, ok := memory.OwnerConversationCue(memory.Candidate{Category: "assistant_self", Predicate: "language", Evidence: wish, Confidence: 0.9}, wish)
	if !ok {
		t.Fatal("the wish is not kept")
	}
	if _, err := mm.ConsolidateMemoryCandidates(ctx, 1, []memory.Candidate{cue}, memory.ConsolidateOptions{AgentID: "main-agent",
		Metadata: jsx.O("trustLevel", "user_stated", "verification", memory.OwnerVerification(cue.Memory), "conversationCue", true, "ownerMessageId", 1)}); err != nil {
		t.Fatal(err)
	}
	st.engine.deps.Prompts = &ai.SystemPrompts{Sources: sources}
	delivery := map[string]Options{
		"a chat":              {},
		"a routine":           {TaskID: 1, TriggerType: "schedule", TriggerSource: "schedule"},
		"an agent's task":     {TriggerSource: "agent_delegation"},
		"work from a call":    {TriggerSource: "voice_live"},
		"a message elsewhere": {TriggerSource: "messaging", Source: "telegram", ChatID: "1"},
	}
	for name, o := range delivery {
		for _, agentID := range []string{"main-agent", "helper"} {
			got := systemOf(agentID, o)
			if strings.Count(got, wish) != 1 || !strings.Contains(got, prompts.Language()) || strings.Contains(got, `"fr"`) {
				t.Errorf("%s of %s: the wish is there %d times", name, agentID, strings.Count(got, wish))
			}
		}
	}
	if got := systemOf("main-agent", Options{Audience: "shared", MemoryAudience: "shared"}); strings.Contains(got, wish) {
		t.Error("a shared chat got the owner's wish")
	}
	call, err := sources.VoicePersonaSections(ctx, 1, "helper", "")
	if text := strings.Join(call, "\n"); err != nil || !strings.Contains(text, wish) || !strings.Contains(text, prompts.Language()) {
		t.Errorf("the call does not know the language: %v", err)
	}
	facts := buildDocumentFactsPrompt(memory.Owner{}, nil, []string{"User lives in Berlin."}, ownerLanguage(ctx, st.db, mm, 1, "helper"), time.Now())
	if !strings.Contains(facts, wish) || strings.Contains(facts, "write in English") {
		t.Error("memories from documents follow another language")
	}
}
