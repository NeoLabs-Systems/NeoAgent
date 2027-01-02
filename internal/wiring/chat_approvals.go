package wiring

import (
	"context"
	"encoding/json"
	"log/slog"
	"sync"

	"github.com/NeoLabs-Systems/neoagent/internal/agent"
	"github.com/NeoLabs-Systems/neoagent/internal/messaging"
	"github.com/NeoLabs-Systems/neoagent/internal/security"
)

// Always understood, on top of the words the prompt offers in the owner's language.
var approvalReplyWords = map[string][]string{"allow": {"allow"}, "always": {"always", "allow always"}, "deny": {"deny", "disallow"}}

// Public threads are read by anyone, so a call is never put up for a vote there.
var noPromptPlatforms = map[string]bool{"github": true}

type chatPrompt struct {
	approvalID, agentID, platform, chatID string
	ref                                   messaging.InteractionRef
	userID                                int64
	options                               []security.Option
	interaction                           messaging.Interaction
	timedOutNotice                        string
	// order is the prompt's place among all that were put up.
	order int
}

// chatApprovals puts approvals up in the chat a run came from, or for a routine
// in the owner's own, and takes the answer from there. The app keeps getting
// them too; whichever answers first decides.
type chatApprovals struct {
	mgr     *messaging.Manager
	gate    *security.Gate
	inbound *inboundHandler
	log     *slog.Logger

	mu      sync.Mutex
	prompts map[string]*chatPrompt
	added   int
}

var _ messaging.InteractionHandler = (*chatApprovals)(nil)

func newChatApprovals(mgr *messaging.Manager, gate *security.Gate, inbound *inboundHandler, log *slog.Logger) *chatApprovals {
	if log == nil {
		log = slog.Default()
	}
	return &chatApprovals{mgr: mgr, gate: gate, inbound: inbound, log: log, prompts: map[string]*chatPrompt{}}
}

func (c *chatApprovals) PlaceFor(userID int64, agentID string, trust *agent.Trust) *security.ChatPlace {
	switch {
	case trust == nil || trust.Audience == "public":
		return nil
	case trust.Origin != nil && trust.Origin.ChatID != "" && trust.Origin.Platform != "":
		if !c.answersWhereItBegan(userID, agentID, trust) {
			return nil
		}
		return &security.ChatPlace{Platform: trust.Origin.Platform, ChatID: trust.Origin.ChatID, IsGroup: trust.Origin.IsGroup}
	case trust.Routine != nil:
		return c.routinePlace(context.Background(), userID, agentID, trust.Routine)
	}
	return nil
}

// routinePlace is the private chat a routine asks in: the one its result goes
// to, else the one last written from. Either way the person writing there has
// to speak for the owner as the access policy stands now.
func (c *chatApprovals) routinePlace(ctx context.Context, userID int64, agentID string, routine *agent.TrustRoutine) *security.ChatPlace {
	agentID = c.mgr.ResolveAgent(ctx, userID, agentID)
	latest, err := c.inbound.store.LatestPerChat(ctx, userID, agentID)
	if err != nil {
		c.log.Warn("Could not look for a chat to ask for approval in", "error", err)
		return nil
	}
	var place *security.ChatPlace
	for i := range latest {
		m := &latest[i]
		reports := m.Platform == routine.Platform && m.ChatID == routine.ChatID
		if place != nil && !reports || noPromptPlatforms[m.Platform] || !c.mgr.PlatformConnected(userID, agentID, m.Platform) {
			continue
		}
		// A group never speaks for the owner.
		if !c.inbound.resolveSenderTrust(ctx, userID, m) || !m.OwnerTrusted {
			continue
		}
		place = &security.ChatPlace{Platform: m.Platform, ChatID: m.ChatID, Routine: routine.Name}
		if reports {
			break
		}
	}
	return place
}

// answersWhereItBegan: someone in the chat the run came from may decide.
func (c *chatApprovals) answersWhereItBegan(userID int64, agentID string, trust *agent.Trust) bool {
	if noPromptPlatforms[trust.Origin.Platform] {
		return false
	}
	policy, connected := c.mgr.ConnectedAccessPolicy(context.Background(), userID, agentID, trust.Origin.Platform)
	if !connected {
		return false
	}
	if trust.Audience != "shared" {
		return true
	}
	// Someone unvetted in a DM, or a group nobody in it was listed for: no one
	// there could answer, and asking would only show them the request.
	if !trust.Origin.IsGroup {
		return false
	}
	for _, rule := range policy.SharedActorRules {
		if rule.Scope != "role" {
			return true
		}
	}
	return false
}

func (c *chatApprovals) Offer(o security.ChatOffer) {
	ctx := context.Background()
	place := o.Place
	copy := c.gate.Describer.Describe(ctx, o.UserID, o.AgentID, o.ToolName, o.Args, o.ArgOrder, o.Category, o.Reason, o.ReasonKey, o.ReasonParams)
	detail, reason := copy.Detail, copy.Reason
	if place.IsGroup {
		// What a group sees stops at what is being asked: the details may be the owner's.
		detail, reason = "", ""
	}
	var body []messaging.Block
	if place.Routine != "" {
		body = append(body, messaging.Block{Kind: messaging.BlockText, Text: "⏰ " + place.Routine})
	}
	body = append(body, messaging.Block{Kind: messaging.BlockText, Text: copy.Action})
	if detail != "" {
		body = append(body, messaging.Block{Kind: messaging.BlockCode, Text: detail})
	}
	if reason != "" {
		body = append(body, messaging.Block{Kind: messaging.BlockQuote, Text: reason})
	}
	body = append(body, messaging.Block{Kind: messaging.BlockNote, Text: security.TimeLimitNote(copy.Language, int(o.Timeout.Minutes()+0.5))})
	options := security.Options(copy.Language)
	in := messaging.Interaction{Title: "🔐 " + copy.Title, Body: body, TypedHint: security.ReplyHint(copy.Language)}
	for _, op := range options {
		in.Options = append(in.Options, messaging.InteractionOption{ID: op.ID, Label: op.Label, Emoji: op.Emoji,
			Words: append([]string{op.Word}, approvalReplyWords[op.ID]...)})
	}
	entry := &chatPrompt{approvalID: o.ApprovalID, userID: o.UserID, agentID: c.mgr.ResolveAgent(ctx, o.UserID, o.AgentID), platform: place.Platform,
		chatID: place.ChatID, options: options, interaction: in, timedOutNotice: security.TimedOutNotice(copy.Language, copy.Action)}
	c.add(entry)
	ref, err := c.mgr.SendInteraction(ctx, o.UserID, o.AgentID, place.Platform, place.ChatID, in)
	if err != nil {
		c.log.Warn("Could not ask for approval in chat", "platform", place.Platform, "error", err)
		c.mu.Lock()
		delete(c.prompts, o.ApprovalID)
		c.mu.Unlock()
		return
	}
	c.mu.Lock()
	entry.ref = ref
	c.mu.Unlock()
	// The app can answer while the prompt is on its way.
	if !c.gate.IsPending(o.ApprovalID) {
		c.remove(entry, ref)
	}
}

func (c *chatApprovals) add(entry *chatPrompt) {
	c.mu.Lock()
	c.added++
	entry.order = c.added
	c.prompts[entry.approvalID] = entry
	c.mu.Unlock()
}

func (c *chatApprovals) Withdraw(approvalID string, timedOut bool) {
	c.mu.Lock()
	entry := c.prompts[approvalID]
	delete(c.prompts, approvalID)
	var ref messaging.InteractionRef
	if entry != nil {
		ref = entry.ref
	}
	c.mu.Unlock()
	if entry == nil {
		return
	}
	if ref.MessageID != "" {
		c.remove(entry, ref)
	}
	if timedOut {
		go func() {
			if err := c.mgr.SendPlain(context.Background(), entry.userID, entry.agentID, entry.platform, entry.chatID, entry.timedOutNotice); err != nil {
				c.log.Warn("Could not say an approval timed out", "error", err)
			}
		}()
	}
}

func (c *chatApprovals) remove(entry *chatPrompt, ref messaging.InteractionRef) {
	c.mu.Lock()
	delete(c.prompts, entry.approvalID)
	c.mu.Unlock()
	go func() {
		if err := c.mgr.DeleteInteraction(context.Background(), entry.userID, entry.agentID, entry.platform, entry.chatID, ref); err != nil {
			c.log.Warn("Could not remove an approval prompt", "error", err)
		}
	}()
}

// mayDecide: only someone who speaks for the owner decides.
func (c *chatApprovals) mayDecide(entry *chatPrompt, actor messaging.Actor, content string) bool {
	if actor.IsAccountHolder {
		return true
	}
	raw, _ := json.Marshal(map[string]any{"agentId": entry.agentID, "platform": entry.platform, "chatId": entry.chatID, "sender": actor.Sender,
		"senderName": actor.SenderName, "senderUsername": actor.SenderUsername, "isGroup": actor.IsGroup, "content": content, "metadata": actor.Metadata,
		"roleIds": actor.RoleIDs, "groupId": actor.GroupID, "channelId": actor.ChannelID, "guildId": actor.GuildID})
	msg := &messaging.Message{}
	_ = json.Unmarshal(raw, msg)
	if !c.inbound.resolveSenderTrust(context.Background(), entry.userID, msg) {
		return false
	}
	return msg.OwnerTrusted || msg.ApprovedSpeaker
}

func (c *chatApprovals) decide(entry *chatPrompt, choiceID string, actor messaging.Actor, content string) bool {
	var option *security.Option
	for i := range entry.options {
		if entry.options[i].ID == choiceID {
			option = &entry.options[i]
		}
	}
	if option == nil || !c.mayDecide(entry, actor, content) {
		return false
	}
	return c.gate.Decide(context.Background(), security.Decision{ID: entry.approvalID, UserID: entry.userID, Decision: option.Decision, Scope: option.Scope}) != nil
}

// find returns the oldest matching prompt.
func (c *chatApprovals) find(userID int64, agentID, platform, chatID string, match func(*chatPrompt) bool) *chatPrompt {
	c.mu.Lock()
	defer c.mu.Unlock()
	var first *chatPrompt
	for _, p := range c.prompts {
		if p.platform == platform && p.chatID == chatID && p.userID == userID && p.agentID == agentID && match(p) && (first == nil || p.order < first.order) {
			first = p
		}
	}
	return first
}

func (c *chatApprovals) HandleResponse(userID int64, agentID string, r messaging.InteractionResponse) bool {
	entry := c.find(userID, agentID, r.Platform, r.ChatID, func(p *chatPrompt) bool { return p.ref.MessageID == r.MessageID })
	if entry == nil || len(r.Choices) != 1 {
		return entry != nil
	}
	c.decide(entry, r.Choices[0], r.Actor, "")
	return true
}

func (c *chatApprovals) HandleInbound(userID int64, agentID, platform string, in *messaging.Inbound) bool {
	var entry *chatPrompt
	if in.ReplyToMessageID != "" {
		entry = c.find(userID, agentID, platform, in.ChatID, func(p *chatPrompt) bool { return p.ref.MessageID == in.ReplyToMessageID })
	}
	if entry == nil {
		entry = c.find(userID, agentID, platform, in.ChatID, func(*chatPrompt) bool { return true })
	}
	if entry == nil {
		return false
	}
	choice := entry.interaction.MatchReply(in.Content, entry.ref.Numbered)
	if len(choice) != 1 {
		return false
	}
	actor := messaging.Actor{Sender: in.Sender, SenderName: in.SenderName, SenderUsername: in.SenderUsername, IsGroup: in.IsGroup, Metadata: in.Metadata}
	actor.GroupID, actor.RoleIDs = in.GroupID, in.RoleIDs
	return c.decide(entry, choice[0], actor, in.Content)
}
