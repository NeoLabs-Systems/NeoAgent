// Package surfaces keeps the A2UI surfaces an agent asks the user with. It
// stores each one until it is answered, renders it as a chat interaction
// where no A2UI renderer runs, and turns every way of answering (a tap in the
// app, a button or poll vote in a chat, a typed reply) into the person's next
// message to the agent.
package surfaces

import (
	"context"
	"errors"
	"log/slog"
	"strconv"
	"sync"
	"time"

	"github.com/NeoLabs-Systems/neoagent/internal/a2ui"
	"github.com/NeoLabs-Systems/neoagent/internal/messaging"
	"github.com/NeoLabs-Systems/neolabs-go/dbx"
	"github.com/google/uuid"
)

// Channels a surface can be asked in. Only ChannelWeb has a renderer.
const (
	ChannelWeb       = "web"
	ChannelMessaging = "messaging"
	ChannelVoice     = "voice_live"
)

// ResolvedEvent tells the user's clients that a surface was answered (or
// passed over by a typed message).
const ResolvedEvent = "a2ui:resolved"

// Messenger is the chat side: taking an interaction down and handing an
// answer to the inbound pipeline as the person's message.
type Messenger interface {
	DeleteInteraction(ctx context.Context, userID int64, agentID, platform, chatID string, ref messaging.InteractionRef) error
	Ingest(userID int64, agentID, platform string, in messaging.Inbound)
}

// Emitter reaches the user's connected clients.
type Emitter interface {
	EmitToUser(userID int64, event string, payload any)
}

// Service is the surfaces domain.
type Service struct {
	DB        *dbx.DB
	Messenger Messenger
	Emitter   Emitter
	Log       *slog.Logger
	Now       func() time.Time
	// SettleDelay is how long a selection that may still change (a vote on a
	// poll taking several answers) has to stay put before it answers.
	SettleDelay time.Duration

	mu       sync.Mutex
	settling map[string]*time.Timer
}

var _ messaging.InteractionHandler = (*Service)(nil)

func (s *Service) now() time.Time {
	if s.Now != nil {
		return s.Now()
	}
	return time.Now()
}

func (s *Service) log() *slog.Logger {
	if s.Log != nil {
		return s.Log
	}
	return slog.Default()
}

// Ask is a surface an agent asks with.
type Ask struct {
	UserID         int64
	AgentID, RunID string
	ConversationID string
	// Channel is where the run answers: web, messaging or voice_live.
	Channel          string
	Platform, ChatID string
	// AskedOf is the sender the run answers; in a chat only they (or the
	// account holder) answer.
	AskedOf string
	Surface a2ui.Surface
}

// Opened is a stored surface, ready to deliver.
type Opened struct {
	Surface a2ui.Surface
	// Prompt is what the surface asks, as text.
	Prompt string
	// Interaction is the surface as a chat asks it.
	Interaction messaging.Interaction
}

// Refusal is a surface the agent has to fix. Its text is for the model.
type Refusal struct{ Reason string }

func (r *Refusal) Error() string { return r.Reason }

// Declined is a question the asking guard turns down: the agent goes on
// without asking. Its text is for the model.
type Declined struct{ Reason string }

func (d *Declined) Error() string { return d.Reason }

func refuse(format string, err error) error {
	return &Refusal{Reason: format + err.Error()}
}

// Open checks a surface, lets the guard look at it, and stores it as the
// open question in its conversation or chat; a question still open there is
// passed over.
func (s *Service) Open(ctx context.Context, a Ask) (Opened, error) {
	if a.Surface.ID == "" {
		a.Surface.ID = uuid.NewString()
	}
	if a.Surface.CatalogID == "" {
		a.Surface.CatalogID = a2ui.BasicCatalogID()
	}
	// The renderer sends the inputs' values back with the action.
	a.Surface.SendDataModel = true
	if err := a.Surface.Validate(a2ui.DefaultLimits); err != nil {
		return Opened{}, refuse("The surface is not valid A2UI: ", err)
	}
	form, err := a.Surface.Project()
	if err != nil {
		return Opened{}, err
	}
	if !form.Answerable() {
		return Opened{}, &Refusal{Reason: `Nothing on the surface answers it: add a Button whose action is {"event": {"name": ...}}.`}
	}
	if a.Channel != ChannelWeb && !form.Supported() {
		return Opened{}, &Refusal{Reason: "This chat has no A2UI renderer, and these components cannot be asked in it: " + joinUnique(form.Unsupported)}
	}
	sig := signature(form)
	if reason, err := s.admit(ctx, a, sig); err != nil {
		return Opened{}, err
	} else if reason != "" {
		return Opened{}, &Declined{Reason: reason}
	}
	s.supersedeOpen(ctx, a.UserID, a.AgentID, a.ConversationID, a.Platform, a.ChatID)
	if err := s.insert(ctx, a, sig); err != nil {
		return Opened{}, err
	}
	return Opened{Surface: a.Surface, Prompt: form.Prompt(), Interaction: interactionFor(form)}, nil
}

// Delivered records where a surface landed in a chat, so it can be taken
// down once answered.
func (s *Service) Delivered(ctx context.Context, surfaceID string, ref messaging.InteractionRef) {
	if _, err := s.DB.W.ExecContext(ctx, `UPDATE ui_surfaces SET message_ref = ?, numbered = ? WHERE id = ?`,
		ref.MessageID, boolInt(ref.Numbered), surfaceID); err != nil {
		s.log().Warn("Could not record a delivered surface", "surface", surfaceID, "error", err)
	}
}

// interactionFor is a form as a chat asks it: one choice becomes tappable
// options, identified by position; anything else is its text and the person
// answers by writing.
func interactionFor(f *a2ui.Form) messaging.Interaction {
	in := messaging.Interaction{}
	for _, t := range f.Text {
		in.Body = append(in.Body, messaging.Block{Kind: messaging.BlockText, Text: t})
	}
	if c, ok := f.Choice(); ok {
		in.Multi = c.Multi
		for i, o := range c.Options {
			in.Options = append(in.Options, messaging.InteractionOption{ID: strconv.Itoa(i), Label: o.Label})
		}
		return in
	}
	for _, field := range f.Fields {
		line := field.Label
		if len(field.Options) > 0 {
			labels := make([]string, len(field.Options))
			for i, o := range field.Options {
				labels[i] = o.Label
			}
			line = joinNonEmpty(": ", line, joinNonEmpty(" / ", labels...))
		}
		if line != "" {
			in.Body = append(in.Body, messaging.Block{Kind: messaging.BlockText, Text: line})
		}
	}
	return in
}

// ErrClosed is an answer to a surface that is no longer open.
var ErrClosed = errors.New("this question was already answered")

// ErrElsewhere is an answer in the app to a question asked in a chat.
var ErrElsewhere = errors.New("this question is answered in the chat it was asked in")

// Interaction is a surface as a chat asks it.
func Interaction(surface a2ui.Surface) (messaging.Interaction, error) {
	form, err := surface.Project()
	if err != nil {
		return messaging.Interaction{}, err
	}
	return interactionFor(form), nil
}
