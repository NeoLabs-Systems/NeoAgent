package wiring

import (
	"context"
	"log/slog"
	"time"

	"github.com/NeoLabs-Systems/neoagent/internal/agent"
	"github.com/NeoLabs-Systems/neoagent/internal/chats"
	"github.com/NeoLabs-Systems/neoagent/internal/memory"
	"github.com/NeoLabs-Systems/neoagent/internal/messaging"
	"github.com/NeoLabs-Systems/neoagent/internal/voice"
	"github.com/NeoLabs-Systems/neolabs-go/dbx"
)

// newChats builds the app's chats.
func newChats(db *dbx.DB, mem *memory.Manager, msg *messaging.Manager, link *engineLink, emitter *deferredEmitter, log *slog.Logger) *chats.Service {
	service := &chats.Service{DB: db, Runs: link, Context: mem, Addresses: msg.ConversationChatIDs, Infer: link.inferForChats, Behind: link.behind,
		Emit: emitter.EmitToUser, Log: log}
	emitter.onChatEvent = service.Refresh
	return service
}

// currentChat is the id of the chat a user means who names none.
func currentChat(ctx context.Context, from *chats.Service, userID int64, agentID string) (string, error) {
	chat, err := from.Current(ctx, userID, agentID)
	return chat.ID, err
}

// callChats shows calls in the app's chats.
type callChats struct{ chats *chats.Service }

func (c callChats) ForCall(ctx context.Context, userID int64, agentID, conversationID string) (string, error) {
	if chat, err := c.chats.Chat(ctx, userID, conversationID); err == nil {
		return chat.ID, nil
	}
	return currentChat(ctx, c.chats, userID, agentID)
}

func (c callChats) Add(ctx context.Context, m voice.ChatMessage) error {
	entry := chats.Entry{UserID: m.UserID, AgentID: m.AgentID, RunID: m.RunID, ChatID: m.ChatID, Content: m.Content, Metadata: m.Metadata}
	if m.Role == "user" {
		return c.chats.AddUserMessage(ctx, entry)
	}
	return c.chats.AddReply(ctx, entry)
}

func (l *engineLink) inferForChats(ctx context.Context, q chats.Question) (map[string]any, error) {
	return l.inferStructured(ctx, agent.StructuredRequest{UserID: q.UserID, AgentID: q.AgentID, RunID: q.RunID, Purpose: "fast", Phase: "chat_labels",
		System: q.System, Prompt: q.Prompt, MaxTokens: 800, Background: true})
}

// behind runs a task as background work of the engine, which a shutdown ends.
func (l *engineLink) behind(key string, task func(context.Context) error) error {
	e := l.get()
	if e == nil {
		return errEngineNotReady
	}
	return e.Background(key, true, task)
}

func (l *engineLink) Working(userID int64) map[string]bool {
	if e := l.get(); e != nil {
		return e.Working(userID)
	}
	return nil
}

func (l *engineLink) StopConversation(userID int64, conversationID string) {
	if e := l.get(); e != nil {
		e.StopConversation(userID, conversationID)
	}
}

func (l *engineLink) StopSince(ctx context.Context, userID int64, conversationID string, since time.Time) {
	if e := l.get(); e != nil {
		e.StopSince(ctx, userID, conversationID, since)
	}
}
