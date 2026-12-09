package wiring

import (
	"context"
	"errors"
	"fmt"

	"github.com/NeoLabs-Systems/neoagent/internal/agent"
	"github.com/NeoLabs-Systems/neoagent/internal/memory"
	"github.com/NeoLabs-Systems/neoagent/internal/rooms"
)

// roomRuns runs a room member's turn as a run of that agent, in a
// conversation the agent keeps for the room. A turn another agent handed
// over reads model output, so its "room_relay" source starts it tainted.
type roomRuns struct {
	memory *memory.Manager
	engine func() *agent.Engine
}

func (r roomRuns) Run(ctx context.Context, t rooms.Turn) (string, error) {
	engine := r.engine()
	if engine == nil {
		return "", errEngineNotReady
	}
	conversation, err := r.memory.EnsureConversation(ctx, t.UserID, memory.ConversationParams{
		Platform: "room", PlatformChatID: t.RoomID, Title: t.Title, AgentID: t.AgentID,
	})
	if err != nil {
		return "", err
	}
	source := "room"
	if t.HeardAgents {
		source = "room_agents"
	}
	res, err := engine.Run(ctx, t.UserID, t.Text, agent.Options{RunID: t.RunID, AgentID: t.AgentID, ConversationID: conversation,
		TriggerType: "user", TriggerSource: source, Context: agent.RunContext{AdditionalContext: t.Context}})
	switch {
	case err != nil && res.Status == "":
		return "", err
	case res.Status == "completed":
		return res.Content, nil
	case res.Error != "":
		return "", errors.New(res.Error)
	}
	return "", fmt.Errorf("Run %s", res.Status)
}

func (r roomRuns) Abort(userID int64, runID string) {
	if engine := r.engine(); engine != nil {
		engine.Abort(runID, userID, "Stopped in the room.")
	}
}
