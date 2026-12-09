package handlers

import (
	"context"
	"strings"
)

// The a2a_* tools: the remote agents (Agent2Agent protocol) the owner
// connected, and giving one of them a message. What a remote agent answers is
// outside content.

var remoteAgentHandlers = map[string]handler{
	"a2a_list": a2aList,
	"a2a_call": a2aCall,
}

func a2aList(ctx context.Context, c *call) (any, error) {
	if c.b.d.RemoteAgents == nil {
		return errResult("Remote agents are not available."), nil
	}
	agents, err := c.b.d.RemoteAgents.List(ctx, c.run.UserID)
	if err != nil {
		return failure(ctx, err)
	}
	return map[string]any{"agents": agents}, nil
}

func a2aCall(ctx context.Context, c *call) (any, error) {
	if c.b.d.RemoteAgents == nil {
		return errResult("Remote agents are not available."), nil
	}
	agent, message := strings.TrimSpace(str(c.args["agent"])), strings.TrimSpace(str(c.args["message"]))
	if agent == "" || message == "" {
		return errResult("agent and message are required."), nil
	}
	reply, err := c.b.d.RemoteAgents.Call(ctx, c.run.UserID, agent, message, str(c.args["context_id"]))
	if err != nil {
		if ctx.Err() != nil {
			return nil, ctx.Err()
		}
		return errResult(err.Error()), nil
	}
	return reply, nil
}
