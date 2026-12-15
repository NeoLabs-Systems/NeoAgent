package agent

import (
	"context"
	"testing"

	"github.com/NeoLabs-Systems/neoagent/internal/a2ui"
	"github.com/NeoLabs-Systems/neoagent/internal/ai"
	"github.com/NeoLabs-Systems/neolabs-go/llm"
)

type fakeSurfaces struct {
	asked    []SurfaceAsk
	declined string
}

func (f *fakeSurfaces) Open(_ context.Context, ask SurfaceAsk) (SurfaceOutcome, error) {
	if f.declined != "" {
		return SurfaceOutcome{Declined: f.declined}, nil
	}
	f.asked = append(f.asked, ask)
	return SurfaceOutcome{Prompt: "Which table?"}, nil
}

func askingStack(t *testing.T, surfaces *fakeSurfaces, turns ...llm.Event) *stack {
	st := newStack(t, turns...)
	st.engine.deps.Surfaces = surfaces
	st.backend.handle = map[string]func(context.Context, *ai.Session, ai.Call) (any, error){
		"ask_user": func(ctx context.Context, s *ai.Session, call ai.Call) (any, error) {
			res, err := st.engine.AskUser(ctx, AskRequest{RunID: s.RunID, Surface: a2ui.Surface{
				Components: []a2ui.Component{{"id": "root", "component": "Text", "text": "Which table?"}}}})
			if err != nil || res.Invalid != "" {
				return map[string]any{"error": res.Invalid}, err
			}
			if res.Declined != "" {
				return map[string]any{"declined": true, "message": res.Declined}, nil
			}
			return map[string]any{"success": true, "id": res.SurfaceID, "content": res.Content}, nil
		},
	}
	return st
}

func TestAskingEndsTheTurnAndDeliversTheSurface(t *testing.T) {
	surfaces := &fakeSurfaces{}
	st := askingStack(t, surfaces,
		llm.Event{ToolCalls: []llm.ToolCall{toolCall("c1", "ask_user", map[string]any{"components": []any{}})}},
		llm.Event{Content: "should never be asked for"},
	)
	result, err := st.engine.Run(context.Background(), 1, "Book a table", Options{RunID: "run-ask"})
	if err != nil {
		t.Fatal(err)
	}
	if result.Status != "completed" || result.Content != "Which table?" || result.A2UI == nil {
		t.Fatalf("result = %+v", result)
	}
	if len(st.provider.seen) != 1 {
		t.Fatalf("asking ends the turn; the model was called %d times", len(st.provider.seen))
	}
	if len(surfaces.asked) != 1 || surfaces.asked[0].Channel != "web" || surfaces.asked[0].RunID != "run-ask" {
		t.Fatalf("asked %+v", surfaces.asked)
	}
	complete := st.events.first("run:complete")
	create, _ := complete["a2ui"].(map[string]any)
	if complete["content"] != "Which table?" || create == nil || create["version"] != a2ui.Version {
		t.Fatalf("run:complete = %v", complete)
	}
	surface, _ := create["createSurface"].(a2ui.Surface)
	if surface.ID != surfaces.asked[0].Surface.ID || surface.CatalogID != a2ui.BasicCatalogID() {
		t.Fatalf("surface %+v", surface)
	}
}

func TestDeclinedAskLetsTheModelCarryOn(t *testing.T) {
	surfaces := &fakeSurfaces{declined: "Decide this one yourself."}
	st := askingStack(t, surfaces,
		llm.Event{ToolCalls: []llm.ToolCall{toolCall("c1", "ask_user", map[string]any{"components": []any{}})}},
		llm.Event{Content: "Noted."},
	)
	result, err := st.engine.Run(context.Background(), 1, "Book a table", Options{RunID: "run-refused"})
	if err != nil {
		t.Fatal(err)
	}
	if result.Content != "Noted." || result.A2UI != nil || len(st.provider.seen) != 2 {
		t.Fatalf("result = %+v, calls %d", result, len(st.provider.seen))
	}
}

type chatSends struct{ sent []SendRequest }

func (c *chatSends) Send(_ context.Context, req SendRequest) (SendResult, error) {
	c.sent = append(c.sent, req)
	return SendResult{Success: true, PlatformMessageID: "m1"}, nil
}
func (c *chatSends) SendTyping(context.Context, int64, string, string, string) {}
func (c *chatSends) Normalize(_, content string) string                        { return content }
func (c *chatSends) NormalizeInterim(_, content string) string                 { return content }
func (c *chatSends) Split(_, content string) []string                          { return []string{content} }
func (c *chatSends) Guide(string) string                                       { return "" }

func TestAskingInAChatSendsTheQuestion(t *testing.T) {
	surfaces := &fakeSurfaces{}
	st := askingStack(t, surfaces,
		llm.Event{ToolCalls: []llm.ToolCall{toolCall("c1", "ask_user", map[string]any{"components": []any{}})}},
	)
	chat := &chatSends{}
	st.engine.deps.Messaging = chat
	result, err := st.engine.Run(context.Background(), 1, "Book a table", Options{RunID: "run-chat-ask", TriggerSource: "messaging",
		Source: "telegram", ChatID: "42"})
	if err != nil {
		t.Fatal(err)
	}
	if result.Status != "completed" {
		t.Fatalf("result = %+v", result)
	}
	var question *SendRequest
	for i := range chat.sent {
		if chat.sent[i].Surface != nil {
			question = &chat.sent[i]
		}
	}
	if question == nil || question.Content != "Which table?" || question.ChatID != "42" || question.Surface.ID != surfaces.asked[0].Surface.ID {
		t.Fatalf("the question never reached the chat: %+v", chat.sent)
	}
}

func TestAskingPreservesAccompanyingDraftText(t *testing.T) {
	surfaces := &fakeSurfaces{}
	st := askingStack(t, surfaces,
		llm.Event{
			Content:   "Draft: Table for two at 7pm.",
			ToolCalls: []llm.ToolCall{toolCall("c1", "ask_user", map[string]any{"components": []any{}})},
		},
	)
	chat := &chatSends{}
	st.engine.deps.Messaging = chat
	result, err := st.engine.Run(context.Background(), 1, "Book a table", Options{
		RunID: "run-chat-draft-ask", TriggerSource: "messaging", Source: "whatsapp", ChatID: "42",
	})
	if err != nil {
		t.Fatal(err)
	}
	want := "Draft: Table for two at 7pm.\n\nWhich table?"
	if result.Content != want {
		t.Fatalf("result.Content = %q, want %q", result.Content, want)
	}
	var question *SendRequest
	for i := range chat.sent {
		if chat.sent[i].Surface != nil {
			question = &chat.sent[i]
		}
	}
	if question == nil || question.Content != want {
		t.Fatalf("question send = %+v, want Content %q", question, want)
	}
}
