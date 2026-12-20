package messaging

import (
	"context"
	"errors"
	"strconv"
	"strings"
	"unicode"
)

// Interaction is a question put in a chat with answers to tap: approvals and
// the questions an agent asks. Adapters render it with what their platform
// has (buttons, a poll); the rest get Text.
type Interaction struct {
	// Title is a short heading, shown bold where the platform can.
	Title   string
	Body    []Block
	Options []InteractionOption
	// Multi lets the person pick more than one option.
	Multi bool
	// TypedHint says how to answer by typing; it is shown only where the
	// interaction goes as text.
	TypedHint string
}

// BlockKind is how a block of an interaction's body is shown.
type BlockKind string

const (
	BlockText  BlockKind = "text"
	BlockCode  BlockKind = "code"
	BlockQuote BlockKind = "quote"
	// BlockNote is small print (a time limit, how to answer by typing).
	BlockNote BlockKind = "note"
)

// Block is one paragraph of an interaction's body.
type Block struct {
	Kind BlockKind
	Text string
}

// InteractionOption is one answer.
type InteractionOption struct {
	// ID identifies the answer to whoever asked; adapters return it. Keep it
	// short: Telegram carries it in 64 bytes of callback data.
	ID    string
	Label string
	Emoji string
	// Words are typed answers that pick it, besides its number and label.
	Words []string
}

// InteractionRef identifies a sent interaction in its chat. MessageID is the
// adapter's own and opaque to everyone else.
type InteractionRef struct {
	MessageID string
	// Numbered: the interaction went as text with numbered options, so a typed
	// number answers it.
	Numbered bool
}

// InteractionResponse is an answer by button, poll vote or reaction.
type InteractionResponse struct {
	Platform  string
	ChatID    string
	MessageID string
	// Choices are the IDs of the picked options.
	Choices []string
	// Pending marks a selection the person may still change (a vote on a
	// poll that takes several answers).
	Pending bool
	Actor   Actor
}

// Text is the whole interaction as plain text: the title, the body and the
// options numbered, which MatchReply understands typed back.
func (in Interaction) Text() string {
	var parts []string
	if in.Title != "" {
		parts = append(parts, in.Title)
	}
	for _, b := range in.Body {
		if t := strings.TrimSpace(b.Text); t != "" {
			parts = append(parts, t)
		}
	}
	if len(in.Options) > 0 {
		lines := make([]string, len(in.Options))
		for i, o := range in.Options {
			lines[i] = strconv.Itoa(i+1) + ". " + o.Label
		}
		parts = append(parts, strings.Join(lines, "\n"))
	}
	if in.TypedHint != "" {
		parts = append(parts, in.TypedHint)
	}
	return strings.Join(parts, "\n\n")
}

// Prompt is the interaction without its options: title and body.
func (in Interaction) Prompt() string {
	return Interaction{Title: in.Title, Body: in.Body}.Text()
}

// Option is the option with an ID, if any.
func (in Interaction) Option(id string) (InteractionOption, bool) {
	for _, o := range in.Options {
		if o.ID == id {
			return o, true
		}
	}
	return InteractionOption{}, false
}

// MatchReply finds the options a typed reply picks: by label or one of its
// words, and by number when the options were shown numbered, ignoring case,
// emoji and punctuation. Several options can be named, separated by commas,
// when the interaction takes several.
func (in Interaction) MatchReply(text string, numbered bool) []string {
	parts := []string{text}
	if in.Multi {
		parts = strings.FieldsFunc(text, func(r rune) bool { return r == ',' || r == '\n' || r == ';' })
	}
	var picked []string
	for _, part := range parts {
		id := in.matchOne(part, numbered)
		if id == "" {
			return nil
		}
		picked = append(picked, id)
	}
	return picked
}

func (in Interaction) matchOne(text string, numbered bool) string {
	typed := replyKey(text)
	if typed == "" {
		return ""
	}
	if n, err := strconv.Atoi(typed); numbered && err == nil && n >= 1 && n <= len(in.Options) {
		return in.Options[n-1].ID
	}
	for _, o := range in.Options {
		if replyKey(o.Label) == typed {
			return o.ID
		}
		for _, w := range o.Words {
			if replyKey(w) == typed {
				return o.ID
			}
		}
	}
	return ""
}

// replyKey is text reduced to letters, digits and single spaces, lowercased.
func replyKey(s string) string {
	var b strings.Builder
	space := false
	for _, r := range strings.ToLower(s) {
		switch {
		case unicode.IsLetter(r) || unicode.IsDigit(r):
			if space && b.Len() > 0 {
				b.WriteByte(' ')
			}
			space = false
			b.WriteRune(r)
		default:
			space = true
		}
	}
	return b.String()
}

// InteractionHandler answers interactions in chats. Handlers are asked in
// the order they were added.
type InteractionHandler interface {
	// HandleResponse is an answer by button, vote or reaction; true means it
	// was this handler's interaction.
	HandleResponse(userID int64, agentID string, r InteractionResponse) bool
	// HandleInbound sees every inbound message first. It may rewrite the
	// message (a typed answer); true consumes it, so it starts no run.
	HandleInbound(userID int64, agentID, platform string, in *Inbound) bool
}

// AddInteractionHandler installs a handler for interaction answers.
func (m *Manager) AddInteractionHandler(h InteractionHandler) {
	m.handlersMu.Lock()
	m.handlers = append(m.handlers, h)
	m.handlersMu.Unlock()
}

func (m *Manager) interactionHandlers() []InteractionHandler {
	m.handlersMu.RLock()
	defer m.handlersMu.RUnlock()
	return append([]InteractionHandler(nil), m.handlers...)
}

func (m *Manager) handleResponse(userID int64, agentID string, r InteractionResponse) {
	for _, h := range m.interactionHandlers() {
		if h.HandleResponse(userID, agentID, r) {
			return
		}
	}
}

// SendInteraction puts an interaction in a chat: tappable where the platform
// has interactions, as text with numbered options elsewhere.
func (m *Manager) SendInteraction(ctx context.Context, userID int64, agentID, platform, chatID string, in Interaction) (InteractionRef, error) {
	mc, _ := m.live(ctx, userID, agentID, platform)
	if mc == nil || mc.platform == nil {
		return InteractionRef{}, errors.New(platform + " is not connected")
	}
	return sendInteraction(ctx, mc.platform, chatID, in)
}

func sendInteraction(ctx context.Context, p Platform, chatID string, in Interaction) (InteractionRef, error) {
	if i, ok := p.(Interactor); ok && len(in.Options) > 0 {
		return i.SendInteraction(ctx, chatID, in)
	}
	return SendAsText(ctx, p, chatID, in)
}

// SendAsText sends an interaction as text with numbered options, for a
// platform (or an interaction) without tappable answers.
func SendAsText(ctx context.Context, p Platform, chatID string, in Interaction) (InteractionRef, error) {
	res, err := p.SendMessage(ctx, chatID, in.Text(), SendOptions{})
	if err != nil {
		return InteractionRef{}, err
	}
	if err := res.rejection(); err != nil {
		return InteractionRef{}, err
	}
	return InteractionRef{MessageID: res.MessageID, Numbered: len(in.Options) > 0}, nil
}

// DeleteInteraction takes an interaction down, where the platform can.
func (m *Manager) DeleteInteraction(ctx context.Context, userID int64, agentID, platform, chatID string, ref InteractionRef) error {
	mc, _ := m.live(ctx, userID, agentID, platform)
	if mc == nil || mc.platform == nil || ref.MessageID == "" {
		return nil
	}
	if i, ok := mc.platform.(Interactor); ok {
		return i.DeleteInteraction(ctx, chatID, ref)
	}
	return nil
}
