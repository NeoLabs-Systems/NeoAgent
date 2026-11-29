package agent

import (
	"context"

	"github.com/NeoLabs-Systems/neoagent/internal/a2ui"
	"github.com/google/uuid"
)

// Surfaces stores the questions runs ask (internal/surfaces).
type Surfaces interface {
	// Open checks and stores a surface.
	Open(ctx context.Context, ask SurfaceAsk) (SurfaceOutcome, error)
}

// SurfaceOutcome is how opening a surface went: its prompt when it is open,
// or why not, for the model: an invalid surface it has to fix, or a question
// the asking guard declined so it goes on without asking.
type SurfaceOutcome struct {
	Prompt   string
	Invalid  string
	Declined string
}

// SurfaceAsk is a surface a run asks with, and where it is asked.
type SurfaceAsk struct {
	UserID           int64
	AgentID, RunID   string
	ConversationID   string
	Channel          string
	Platform, ChatID string
	AskedOf          string
	Surface          a2ui.Surface
}

// AskRequest is ask_user's request.
type AskRequest struct {
	RunID string
	// AskedOf is the sender of the chat message the run answers.
	AskedOf string
	Surface a2ui.Surface
}

// AskResult is how asking went.
type AskResult struct {
	Asked     bool   `json:"asked"`
	SurfaceID string `json:"surfaceId,omitempty"`
	// Content is what the surface asks, as text: the run's answer.
	Content  string `json:"content,omitempty"`
	Invalid  string `json:"invalid,omitempty"`
	Declined string `json:"declined,omitempty"`
}

// AskUser makes a surface the run's question. The run's final answer then
// delivers it: rendered in the app, as an interaction in a chat, spoken on a
// call. The person's answer starts the next run.
func (e *Engine) AskUser(ctx context.Context, req AskRequest) (AskResult, error) {
	r, ok := e.RunInfo(req.RunID)
	if !ok || r.Aborted() {
		return AskResult{Invalid: "Run is no longer active."}, nil
	}
	if e.deps.Surfaces == nil {
		return AskResult{Declined: "Asking with a surface is not available here; ask in your reply."}, nil
	}
	surface := req.Surface
	surface.ID = uuid.NewString()
	surface.CatalogID = a2ui.BasicCatalogID()
	channel := deliveryChannel(r.TriggerSource)
	opened, err := e.deps.Surfaces.Open(ctx, SurfaceAsk{UserID: r.UserID, AgentID: r.AgentID, RunID: r.ID, ConversationID: r.ConversationID,
		Channel: channel, Platform: r.MessagingPlatform, ChatID: r.MessagingChatID, AskedOf: req.AskedOf, Surface: surface})
	if err != nil {
		return AskResult{}, err
	}
	if opened.Invalid != "" || opened.Declined != "" {
		return AskResult{Invalid: opened.Invalid, Declined: opened.Declined}, nil
	}
	prompt := opened.Prompt
	r.Delivery.Lock()
	r.Delivery.Question = &Question{Surface: surface, Prompt: prompt}
	r.Delivery.AwaitingReply = &AwaitingReply{Kind: "question", Content: prompt, CreatedAt: isoNow()}
	r.Delivery.Unlock()
	return AskResult{Asked: true, SurfaceID: surface.ID, Content: prompt}, nil
}

// question is the surface the run asked, if any.
func (r *Run) question() *Question {
	if r == nil || r.Delivery == nil {
		return nil
	}
	r.Delivery.Lock()
	defer r.Delivery.Unlock()
	return r.Delivery.Question
}
