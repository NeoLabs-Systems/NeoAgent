package whatsapp

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"strings"

	"go.mau.fi/whatsmeow/types"
	"go.mau.fi/whatsmeow/types/events"

	"github.com/NeoLabs-Systems/neoagent/internal/messaging"
)

// WhatsApp polls hold a name of up to 255 characters and 2 to 12 options.
const (
	pollMinOptions = 2
	pollMaxOptions = 12
)

// sentPoll is a poll this connection put in a chat, keyed by its message id.
// A vote names its poll and the hashes of the picked labels.
type sentPoll struct {
	ref     string
	options []messaging.InteractionOption
	multi   bool
}

func optionHash(label string) string {
	sum := sha256.Sum256([]byte(label))
	return hex.EncodeToString(sum[:])
}

// pollParts splits an interaction into an optional text message sent before
// the poll (preface) and the short poll title. WhatsApp polls only display a
// single header and options, so multi-block, multi-paragraph, or over-limit
// text is sent first as a normal message so the user sees the full details.
func pollParts(in messaging.Interaction) (preface, title string) {
	prompt := strings.TrimSpace(in.Prompt())
	var bodies []string
	for _, b := range in.Body {
		if t := strings.TrimSpace(b.Text); t != "" {
			bodies = append(bodies, t)
		}
	}
	if in.Title != "" {
		if len([]rune(prompt)) > pollNameLimit || len(bodies) > 1 || (len(bodies) == 1 && strings.Contains(bodies[0], "\n")) {
			return prompt, in.Title
		}
		return "", prompt
	}
	if len(bodies) > 1 {
		last := bodies[len(bodies)-1]
		if len([]rune(last)) <= pollNameLimit && !strings.Contains(last, "\n\n") {
			return strings.Join(bodies[:len(bodies)-1], "\n\n"), last
		}
		return prompt, pollFallbackTitle(last)
	}
	if len([]rune(prompt)) > pollNameLimit || strings.Contains(prompt, "\n\n") {
		return prompt, pollFallbackTitle(prompt)
	}
	return "", prompt
}

func pollFallbackTitle(text string) string {
	lines := strings.Split(strings.TrimSpace(text), "\n")
	for i := len(lines) - 1; i >= 0; i-- {
		if line := strings.TrimSpace(lines[i]); line != "" {
			return truncateUTF16(line, pollNameLimit)
		}
	}
	return truncateUTF16(strings.TrimSpace(text), pollNameLimit)
}

// SendInteraction asks as a poll: one choice, or several when the
// interaction takes several. Detailed or long text goes first as its own
// message so the user sees it before voting; what a poll cannot hold goes as text.
func (p *Platform) SendInteraction(ctx context.Context, chatID string, in messaging.Interaction) (messaging.InteractionRef, error) {
	if len(in.Options) < pollMinOptions || len(in.Options) > pollMaxOptions {
		return messaging.SendAsText(ctx, p, chatID, in)
	}
	cl, err := p.connected()
	if err != nil {
		return messaging.InteractionRef{}, err
	}
	jid, err := parseTarget(chatID, "Invalid WhatsApp chat")
	if err != nil {
		return messaging.InteractionRef{}, err
	}
	var ids []string
	preface, name := pollParts(in)
	if preface != "" {
		res, err := p.SendMessage(ctx, chatID, preface, messaging.SendOptions{})
		if err != nil {
			return messaging.InteractionRef{}, err
		}
		ids = append(ids, res.MessageID)
	}
	labels := make([]string, len(in.Options))
	for i, o := range in.Options {
		labels[i] = o.Label
	}
	selectable := 1
	if in.Multi {
		selectable = 0
	}
	id, err := cl.Send(ctx, jid, cl.BuildPoll(truncateUTF16(p.withAgentLabel(name), pollNameLimit), labels, selectable))
	if err != nil {
		return messaging.InteractionRef{}, err
	}
	p.remember(id)
	ids = append(ids, id)
	ref := strings.Join(ids, ",")
	p.mu.Lock()
	p.polls[id] = sentPoll{ref: ref, options: in.Options, multi: in.Multi}
	p.mu.Unlock()
	return messaging.InteractionRef{MessageID: ref}, nil
}

// DeleteInteraction revokes the interaction's messages.
func (p *Platform) DeleteInteraction(ctx context.Context, chatID string, ref messaging.InteractionRef) error {
	p.mu.Lock()
	for id, poll := range p.polls {
		if poll.ref == ref.MessageID {
			delete(p.polls, id)
		}
	}
	cl := p.cl
	p.mu.Unlock()
	if cl == nil {
		return nil
	}
	jid, err := parseTarget(chatID, "Invalid WhatsApp chat")
	if err != nil {
		return err
	}
	for _, msgID := range strings.Split(ref.MessageID, ",") {
		id, err := cl.Send(ctx, jid, cl.BuildRevoke(jid, types.EmptyJID, msgID))
		p.remember(id)
		if err != nil {
			return err
		}
	}
	return nil
}

// pollVote turns a vote on one of this connection's polls into an
// interaction response. A poll that takes several answers sends its whole
// selection again on every tap, so such a vote is still pending.
func (p *Platform) pollVote(ctx context.Context, cl waClient, evt *events.Message) {
	update := unwrap(evt.Message).GetPollUpdateMessage()
	p.mu.Lock()
	poll, ok := p.polls[update.GetPollCreationMessageKey().GetID()]
	p.mu.Unlock()
	if !ok {
		return
	}
	selected, err := cl.DecryptVote(ctx, evt)
	if err != nil {
		p.log.Warn("Could not read a poll vote.", "error", err)
		return
	}
	chosen := map[string]bool{}
	for _, hash := range selected {
		chosen[hex.EncodeToString(hash)] = true
	}
	var choices []string
	for _, o := range poll.options {
		if chosen[optionHash(o.Label)] {
			choices = append(choices, o.ID)
		}
	}
	// An empty selection means the vote was taken back.
	if len(choices) == 0 {
		return
	}
	info := evt.Info
	chatID := info.Chat.ToNonAD().String()
	fromMe := info.IsFromMe
	// An instance-wide account's holder is not whoever linked this chat, and
	// self-chat mode only answers in the account's own chat.
	if fromMe && p.guard.Gated() {
		return
	}
	if p.selfChat && !(fromMe && p.isSelfChat(cl, chatID)) {
		return
	}
	addr := p.senderAddresses(ctx, cl, info.MessageSource)
	actor := messaging.Actor{Sender: addr.sender, SenderName: info.PushName, IsGroup: info.IsGroup, IsAccountHolder: fromMe}
	if info.IsGroup {
		actor.GroupID = chatID
	}
	if p.selfChat {
		actor.Metadata = map[string]any{"selfChat": true}
	}
	p.ev.InteractionResponse(messaging.InteractionResponse{
		Platform: "whatsapp", ChatID: chatID, MessageID: poll.ref, Choices: choices, Pending: poll.multi, Actor: actor,
	})
}
