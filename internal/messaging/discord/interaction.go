package discord

import (
	"context"
	"strings"

	"github.com/bwmarrin/discordgo"

	"github.com/NeoLabs-Systems/neoagent/internal/messaging"
)

// Discord's limits on message components.
const (
	buttonsPerRow   = 5
	maxRows         = 5
	maxSelectValues = 25
	labelLimit      = 80
	customIDLimit   = 100
)

const (
	optionPrefix = "opt:"
	selectID     = "opts"
)

var _ messaging.Interactor = (*Platform)(nil)

func interactionContent(in messaging.Interaction) string {
	var lines []string
	if in.Title != "" {
		lines = append(lines, "**"+in.Title+"**")
	}
	for _, b := range in.Body {
		switch b.Kind {
		case messaging.BlockCode:
			lines = append(lines, "```\n"+strings.ReplaceAll(b.Text, "`", "ˋ")+"\n```")
		case messaging.BlockQuote:
			lines = append(lines, "> "+b.Text)
		case messaging.BlockNote:
			lines = append(lines, "-# "+b.Text)
		default:
			lines = append(lines, b.Text)
		}
	}
	return strings.Join(lines, "\n")
}

func clip(s string, n int) string {
	if r := []rune(s); len(r) > n {
		return string(r[:n-1]) + "…"
	}
	return s
}

// components are one button per option, or a select menu when the person
// may pick several or there are more options than buttons fit.
func components(in messaging.Interaction) ([]discordgo.MessageComponent, bool) {
	for _, o := range in.Options {
		if len(optionPrefix+o.ID) > customIDLimit {
			return nil, false
		}
	}
	if !in.Multi && len(in.Options) <= buttonsPerRow*maxRows {
		var rows []discordgo.MessageComponent
		var row discordgo.ActionsRow
		for _, o := range in.Options {
			b := discordgo.Button{Label: clip(o.Label, labelLimit), Style: discordgo.SecondaryButton, CustomID: optionPrefix + o.ID}
			if o.Emoji != "" {
				b.Emoji = &discordgo.ComponentEmoji{Name: o.Emoji}
			}
			row.Components = append(row.Components, b)
			if len(row.Components) == buttonsPerRow {
				rows, row = append(rows, row), discordgo.ActionsRow{}
			}
		}
		if len(row.Components) > 0 {
			rows = append(rows, row)
		}
		return rows, true
	}
	if len(in.Options) > maxSelectValues {
		return nil, false
	}
	menu := discordgo.SelectMenu{CustomID: selectID, MaxValues: 1}
	if in.Multi {
		menu.MaxValues = len(in.Options)
	}
	for _, o := range in.Options {
		opt := discordgo.SelectMenuOption{Label: clip(o.Label, labelLimit), Value: o.ID}
		if o.Emoji != "" {
			opt.Emoji = &discordgo.ComponentEmoji{Name: o.Emoji}
		}
		menu.Options = append(menu.Options, opt)
	}
	return []discordgo.MessageComponent{discordgo.ActionsRow{Components: []discordgo.MessageComponent{menu}}}, true
}

// SendInteraction posts the question with buttons or a select menu; what
// components cannot hold goes as text.
func (p *Platform) SendInteraction(ctx context.Context, chatID string, in messaging.Interaction) (messaging.InteractionRef, error) {
	rows, ok := components(in)
	if !ok {
		return messaging.SendAsText(ctx, p, chatID, in)
	}
	s, err := p.connected()
	if err != nil {
		return messaging.InteractionRef{}, err
	}
	channelID, err := p.textChannelID(s, chatID)
	if err != nil {
		return messaging.InteractionRef{}, err
	}
	sent, err := s.ChannelMessageSendComplex(channelID, &discordgo.MessageSend{
		Content:         interactionContent(in),
		Components:      rows,
		AllowedMentions: &discordgo.MessageAllowedMentions{Parse: []discordgo.AllowedMentionType{}},
	})
	if err != nil {
		return messaging.InteractionRef{}, err
	}
	return messaging.InteractionRef{MessageID: sent.ID}, nil
}

// DeleteInteraction removes the question's message.
func (p *Platform) DeleteInteraction(_ context.Context, chatID string, ref messaging.InteractionRef) error {
	p.mu.Lock()
	s := p.session
	p.mu.Unlock()
	if s == nil {
		return nil
	}
	channelID, err := p.textChannelID(s, chatID)
	if err != nil {
		return err
	}
	return s.ChannelMessageDelete(channelID, ref.MessageID)
}

// onComponent is a press on one of the bot's buttons or a pick in its select
// menu.
func (p *Platform) onComponent(s *discordgo.Session, i *discordgo.InteractionCreate) {
	if i.Type != discordgo.InteractionMessageComponent || i.Message == nil {
		return
	}
	// Discord shows the press as failed until it is acknowledged.
	_ = s.InteractionRespond(i.Interaction, &discordgo.InteractionResponse{Type: discordgo.InteractionResponseDeferredMessageUpdate})
	data := i.MessageComponentData()
	var choices []string
	if id, ok := strings.CutPrefix(data.CustomID, optionPrefix); ok {
		choices = []string{id}
	} else if data.CustomID == selectID {
		choices = data.Values
	}
	user := i.User
	if i.Member != nil && i.Member.User != nil {
		user = i.Member.User
	}
	if len(choices) == 0 || user == nil || user.Bot {
		return
	}
	isDM := i.GuildID == ""
	chatID := i.ChannelID
	actor := messaging.Actor{Sender: user.ID, SenderName: first(user.GlobalName, user.Username, user.ID), IsGroup: !isDM}
	if isDM {
		chatID = dmPrefix + user.ID
	} else {
		actor.GroupID, actor.ChannelID, actor.GuildID = i.ChannelID, i.ChannelID, i.GuildID
		actor.RoleIDs = roleIDs(i.Member)
	}
	p.ev.InteractionResponse(messaging.InteractionResponse{
		Platform: name, ChatID: chatID, MessageID: i.Message.ID, Choices: choices, Actor: actor,
	})
}
