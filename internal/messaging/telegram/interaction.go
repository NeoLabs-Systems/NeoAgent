package telegram

import (
	"context"
	"fmt"
	"strconv"
	"strings"
	"unicode/utf8"

	"github.com/NeoLabs-Systems/neoagent/internal/messaging"
	"github.com/go-telegram/bot"
	"github.com/go-telegram/bot/models"
)

// Telegram's limits on what a button and a poll carry.
const (
	callbackDataLimit = 64
	pollQuestionLimit = 300
	pollOptionLimit   = 100
	pollMinOptions    = 2
	pollMaxOptions    = 12
)

const optionData = "opt:"

// sentPoll is a multiple-choice poll in a chat.
type sentPoll struct {
	chatID  string
	ref     string
	options []string
}

var _ messaging.Interactor = (*Platform)(nil)

func interactionHTML(in messaging.Interaction) string {
	var lines []string
	if in.Title != "" {
		lines = append(lines, "<b>"+escapeHTML(in.Title)+"</b>", "")
	}
	for _, b := range in.Body {
		text := escapeHTML(b.Text)
		switch b.Kind {
		case messaging.BlockCode:
			text = "<pre>" + text + "</pre>"
		case messaging.BlockQuote, messaging.BlockNote:
			text = "<i>" + text + "</i>"
		}
		lines = append(lines, text)
	}
	return strings.TrimSpace(strings.Join(lines, "\n"))
}

// fitsPoll: a native poll holds a short question and 2 to 12 short options.
func fitsPoll(in messaging.Interaction) bool {
	if len(in.Options) < pollMinOptions || len(in.Options) > pollMaxOptions {
		return false
	}
	for _, o := range in.Options {
		if utf8.RuneCountInString(o.Label) > pollOptionLimit {
			return false
		}
	}
	return true
}

// SendInteraction asks with one inline button per option. Several answers
// are a native poll, whose question is the prompt when it fits and otherwise
// follows the prompt sent as its own message.
func (p *Platform) SendInteraction(ctx context.Context, chatID string, in messaging.Interaction) (messaging.InteractionRef, error) {
	b, err := p.connected()
	if err != nil {
		return messaging.InteractionRef{}, err
	}
	if in.Multi && fitsPoll(in) {
		return p.sendPoll(ctx, b, chatID, in)
	}
	for _, o := range in.Options {
		if len(optionData+o.ID) > callbackDataLimit {
			return messaging.InteractionRef{}, fmt.Errorf("option id %q does not fit Telegram callback data", o.ID)
		}
	}
	// One per row, so longer labels in any language stay whole.
	rows := make([][]models.InlineKeyboardButton, len(in.Options))
	for i, o := range in.Options {
		rows[i] = []models.InlineKeyboardButton{{Text: o.Label, CallbackData: optionData + o.ID}}
	}
	chat, topic := address(chatID)
	sent, err := b.SendMessage(ctx, &bot.SendMessageParams{
		ChatID: chat, MessageThreadID: topic, Text: interactionHTML(in), ParseMode: models.ParseModeHTML,
		ReplyMarkup: &models.InlineKeyboardMarkup{InlineKeyboard: rows},
	})
	if err != nil {
		return messaging.InteractionRef{}, err
	}
	return messaging.InteractionRef{MessageID: strconv.Itoa(sent.ID)}, nil
}

func (p *Platform) sendPoll(ctx context.Context, b *bot.Bot, chatID string, in messaging.Interaction) (messaging.InteractionRef, error) {
	chat, topic := address(chatID)
	question := in.Prompt()
	var ids []string
	if utf8.RuneCountInString(question) > pollQuestionLimit {
		sent, err := b.SendMessage(ctx, &bot.SendMessageParams{ChatID: chat, MessageThreadID: topic, Text: interactionHTML(in), ParseMode: models.ParseModeHTML})
		if err != nil {
			return messaging.InteractionRef{}, err
		}
		ids = append(ids, strconv.Itoa(sent.ID))
		question = in.Title
		if question == "" || utf8.RuneCountInString(question) > pollQuestionLimit {
			question = "…"
		}
	}
	options := make([]models.InputPollOption, len(in.Options))
	optionIDs := make([]string, len(in.Options))
	for i, o := range in.Options {
		options[i] = models.InputPollOption{Text: o.Label}
		optionIDs[i] = o.ID
	}
	anonymous := false
	sent, err := b.SendPoll(ctx, &bot.SendPollParams{ChatID: chat, MessageThreadID: topic, Question: question, Options: options,
		IsAnonymous: &anonymous, AllowsMultipleAnswers: true})
	if err != nil {
		return messaging.InteractionRef{}, err
	}
	ids = append(ids, strconv.Itoa(sent.ID))
	ref := strings.Join(ids, ",")
	if sent.Poll != nil {
		p.mu.Lock()
		p.polls[sent.Poll.ID] = sentPoll{chatID: chatID, ref: ref, options: optionIDs}
		p.mu.Unlock()
	}
	return messaging.InteractionRef{MessageID: ref}, nil
}

// DeleteInteraction removes the interaction's messages.
func (p *Platform) DeleteInteraction(ctx context.Context, chatID string, ref messaging.InteractionRef) error {
	b := p.client()
	if b == nil {
		return nil
	}
	p.mu.Lock()
	for id, poll := range p.polls {
		if poll.ref == ref.MessageID {
			delete(p.polls, id)
		}
	}
	p.mu.Unlock()
	chat, _ := address(chatID)
	for _, part := range strings.Split(ref.MessageID, ",") {
		id, err := strconv.Atoi(part)
		if err != nil {
			return fmt.Errorf("invalid Telegram message id %q", part)
		}
		if _, err := b.DeleteMessage(ctx, &bot.DeleteMessageParams{ChatID: chat, MessageID: id}); err != nil {
			return err
		}
	}
	return nil
}

func actorOf(u *models.User, private bool, chatID string) messaging.Actor {
	actor := messaging.Actor{Sender: strconv.FormatInt(u.ID, 10), SenderName: joinName(u), SenderUsername: u.Username, IsGroup: !private}
	if !private {
		actor.GroupID, _ = messaging.SplitThread(chatID)
	}
	return actor
}

func (p *Platform) handleButton(ctx context.Context, b *bot.Bot, q *models.CallbackQuery) {
	// Telegram shows a spinner on the button until this is answered.
	_, _ = b.AnswerCallbackQuery(ctx, &bot.AnswerCallbackQueryParams{CallbackQueryID: q.ID})
	id, ok := strings.CutPrefix(q.Data, optionData)
	if !ok || q.Message.Type != models.MaybeInaccessibleMessageTypeMessage || q.Message.Message == nil || q.From.IsBot {
		return
	}
	message := q.Message.Message
	private := message.Chat.Type == models.ChatTypePrivate
	chatID := conversationID(message)
	if private {
		chatID = dmPrefix + strconv.FormatInt(q.From.ID, 10)
	}
	p.ev.InteractionResponse(messaging.InteractionResponse{
		Platform: name, ChatID: chatID, MessageID: strconv.Itoa(message.ID), Choices: []string{id}, Actor: actorOf(&q.From, private, chatID),
	})
}

// handlePollAnswer is a vote on a poll: Telegram sends it once the voter
// confirms, and again empty when they take it back.
func (p *Platform) handlePollAnswer(a *models.PollAnswer) {
	if a.User == nil || a.User.IsBot || len(a.OptionIDs) == 0 {
		return
	}
	p.mu.Lock()
	poll, ok := p.polls[a.PollID]
	p.mu.Unlock()
	if !ok {
		return
	}
	choices := make([]string, 0, len(a.OptionIDs))
	for _, i := range a.OptionIDs {
		if i >= 0 && i < len(poll.options) {
			choices = append(choices, poll.options[i])
		}
	}
	private := strings.HasPrefix(poll.chatID, dmPrefix)
	p.ev.InteractionResponse(messaging.InteractionResponse{
		Platform: name, ChatID: poll.chatID, MessageID: poll.ref, Choices: choices, Actor: actorOf(a.User, private, poll.chatID),
	})
}
