package wiring

import (
	"log/slog"

	"github.com/NeoLabs-Systems/neoagent/internal/chats"
	"github.com/NeoLabs-Systems/neoagent/internal/memory"
	"github.com/NeoLabs-Systems/neolabs-go/dbx"
)

// newChats builds the app's chats on the conversations the memory keeps.
func newChats(db *dbx.DB, mem *memory.Manager, link *engineLink, emitter *deferredEmitter, log *slog.Logger) *chats.Service {
	service := &chats.Service{DB: db, MainChat: mem.DefaultWebConversationID, Runs: link, Emit: emitter.EmitToUser, Log: log}
	emitter.onChatEvent = service.Refresh
	return service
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
