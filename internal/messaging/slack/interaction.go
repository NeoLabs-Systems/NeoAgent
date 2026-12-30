package slack

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/url"
	"strings"

	slackapi "github.com/slack-go/slack"

	"github.com/NeoLabs-Systems/neoagent/internal/messaging"
)

// Block Kit's limits: elements in an actions block, options in a menu.
const (
	maxButtons     = 25
	maxMenuOptions = 100
)

const (
	optionAction = "opt:"
	menuAction   = "opts"
)

var _ messaging.Interactor = (*Platform)(nil)

func mrkdwn(in messaging.Interaction) string {
	var lines []string
	if in.Title != "" {
		lines = append(lines, "*"+in.Title+"*")
	}
	for _, b := range in.Body {
		switch b.Kind {
		case messaging.BlockCode:
			lines = append(lines, "```"+b.Text+"```")
		case messaging.BlockQuote:
			lines = append(lines, "> "+b.Text)
		case messaging.BlockNote:
			lines = append(lines, "_"+b.Text+"_")
		default:
			lines = append(lines, b.Text)
		}
	}
	return strings.Join(lines, "\n")
}

func plain(text string) *slackapi.TextBlockObject {
	return slackapi.NewTextBlockObject(slackapi.PlainTextType, text, true, false)
}

// SendInteraction posts the question with a button per option, or a
// multi-select menu when the person may pick several.
func (p *Platform) SendInteraction(ctx context.Context, chatID string, in messaging.Interaction) (messaging.InteractionRef, error) {
	if p.botToken == "" {
		return messaging.InteractionRef{}, errors.New("Slack bot token is required for outbound messages")
	}
	var elements []slackapi.BlockElement
	switch {
	case !in.Multi && len(in.Options) <= maxButtons:
		for _, o := range in.Options {
			elements = append(elements, slackapi.NewButtonBlockElement(optionAction+o.ID, o.ID, plain(o.Label)))
		}
	case len(in.Options) <= maxMenuOptions:
		options := make([]*slackapi.OptionBlockObject, len(in.Options))
		for i, o := range in.Options {
			options[i] = slackapi.NewOptionBlockObject(o.ID, plain(o.Label), nil)
		}
		elements = append(elements, slackapi.NewOptionsMultiSelectBlockElement(slackapi.MultiOptTypeStatic, nil, menuAction, options...))
	default:
		return messaging.SendAsText(ctx, p, chatID, in)
	}
	text := slackapi.NewSectionBlock(slackapi.NewTextBlockObject(slackapi.MarkdownType, mrkdwn(in), false, false), nil, nil)
	ts, err := p.post(ctx, chatID, slackapi.MsgOptionText(in.Text(), false),
		slackapi.MsgOptionBlocks(text, slackapi.NewActionBlock("", elements...)))
	return messaging.InteractionRef{MessageID: ts}, err
}

// DeleteInteraction removes the question's message.
func (p *Platform) DeleteInteraction(ctx context.Context, chatID string, ref messaging.InteractionRef) error {
	if p.botToken == "" || ref.MessageID == "" {
		return nil
	}
	channel, _ := messaging.SplitThread(chatID)
	_, _, err := p.api.DeleteMessageContext(ctx, channel, ref.MessageID)
	return err
}

// interactivityPayload is the JSON of an interactivity request, which Slack
// posts form-encoded as payload=....
func interactivityPayload(raw []byte) (map[string]any, bool) {
	form, err := url.ParseQuery(string(raw))
	if err != nil || form.Get("payload") == "" {
		return nil, false
	}
	var payload map[string]any
	if json.Unmarshal([]byte(form.Get("payload")), &payload) != nil {
		return nil, false
	}
	return payload, true
}

func (p *Platform) handleInteractivity(payload map[string]any) messaging.WebhookResult {
	ok := messaging.WebhookResult{Handled: true, Status: http.StatusOK, Body: "OK"}
	if payload["type"] != "block_actions" {
		return ok
	}
	user, _ := payload["user"].(map[string]any)
	channel, _ := payload["channel"].(map[string]any)
	container, _ := payload["container"].(map[string]any)
	actions, _ := payload["actions"].([]any)
	sender, channelID, ts := field(user, "id"), field(channel, "id"), field(container, "message_ts")
	if sender == "" || channelID == "" || ts == "" || len(actions) == 0 || sender == p.botID() {
		return ok
	}
	action, _ := actions[0].(map[string]any)
	var choices []string
	if id, isOption := strings.CutPrefix(field(action, "action_id"), optionAction); isOption {
		choices = []string{id}
	} else if field(action, "action_id") == menuAction {
		selected, _ := action["selected_options"].([]any)
		for _, s := range selected {
			if o, _ := s.(map[string]any); o != nil {
				choices = append(choices, field(o, "value"))
			}
		}
	}
	if len(choices) == 0 {
		return ok
	}
	// Direct-message channel ids start with D.
	isGroup := !strings.HasPrefix(channelID, "D")
	actor := messaging.Actor{Sender: sender, SenderName: field(user, "name"), SenderUsername: field(user, "username"), IsGroup: isGroup}
	if isGroup {
		actor.GroupID, actor.ChannelID = channelID, channelID
	}
	p.ev.InteractionResponse(messaging.InteractionResponse{Platform: "slack", ChatID: conversationID(channelID, field(container, "thread_ts"), ts),
		MessageID: ts, Choices: choices, Actor: actor})
	return ok
}
