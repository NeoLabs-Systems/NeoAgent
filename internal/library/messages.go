package library

import (
	"cmp"
	"context"
	"fmt"

	"github.com/NeoLabs-Systems/neolabs-go/dbx"
)

// Messages are the links, tables and charts in what agents wrote. They are
// read out of the messages when asked for, so they are right even after a
// message was removed.
type Messages struct {
	DB *dbx.DB
	// name and rows tell the two places apart where messages are.
	name, rows string
}

// Transcript are the messages of the app's chats, routines and rooms.
func Transcript(db *dbx.DB) Messages {
	return Messages{DB: db, name: "chat", rows: `SELECT m.id, m.content, m.created_at, COALESCE(m.agent_id, ''), COALESCE(m.agent_run_id, ''), COALESCE(c.id, ''), ` + chatTitle("c") + `
		FROM conversation_history m LEFT JOIN conversations c ON c.id = m.conversation_id`}
}

// Messengers are the messages sent on messengers.
func Messengers(db *dbx.DB) Messages {
	return Messages{DB: db, name: "messenger", rows: `SELECT m.id, m.content, m.created_at, COALESCE(m.agent_id, ''), COALESCE(m.run_id, ''), COALESCE(c.id, ''), ` + chatTitle("c") + `
		FROM messages m LEFT JOIN conversations c ON c.user_id = m.user_id AND c.agent_id = m.agent_id AND c.platform = m.platform AND c.platform_chat_id = m.platform_chat_id`}
}

// Which messages are worth reading; what is really in them is found by reading.
const (
	mayLink = `m.content LIKE '%://%'`
	mayShow = `(m.content LIKE '%|%--%' OR m.content LIKE '%mermaid%')`
)

// messagesAtOnce is how many messages are read at a time.
const messagesAtOnce = 100

// Items implements Source.
func (s Messages) Items(ctx context.Context, q Query) ([]Item, error) {
	if q.Kind == Image || q.Device != "" {
		return nil, nil
	}
	items := []Item{}
	at, before := toSQL(q.After.At), int64(1)<<62
	for {
		read, err := s.page(ctx, q, at, before)
		if err != nil {
			return nil, err
		}
		for _, m := range read {
			for i, item := range m.items() {
				// The first in a message is listed first.
				item.Key = fmt.Sprintf("%s:%012d.%03d", s.name, m.id, 999-i)
				if (q.Kind == "" || q.Kind == item.Kind) && q.After.precedes(item) && matches(q.Text, item.Title, item.URL, item.Text, m.chatTitle) {
					items = append(items, item)
				}
			}
			at, before = m.at, m.id
		}
		if len(items) >= q.Limit || len(read) < messagesAtOnce {
			return items, nil
		}
	}
}

type message struct {
	id                                             int64
	content, at, agentID, runID, chatID, chatTitle string
}

func (s Messages) page(ctx context.Context, q Query, at string, before int64) ([]message, error) {
	var c conditions
	c.add("m.user_id = ? AND m.role = 'assistant'", q.UserID)
	switch q.Kind {
	case Link:
		c.add(mayLink)
	case Document:
		c.add(mayShow)
	default:
		c.add("(" + mayLink + " OR " + mayShow + ")")
	}
	c.is("m.agent_id", q.AgentID)
	c.is("c.id", q.ChatID)
	c.contains(q.Text, "m.content", "c.title")
	c.add("(m.created_at, m.id) < (?, ?)", at, before)
	rows, err := s.DB.R.QueryContext(ctx, s.rows+c.where()+`ORDER BY m.created_at DESC, m.id DESC LIMIT ?`, append(c.args, messagesAtOnce)...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	read := make([]message, 0, messagesAtOnce)
	for rows.Next() {
		var m message
		if err := rows.Scan(&m.id, &m.content, &m.at, &m.agentID, &m.runID, &m.chatID, &m.chatTitle); err != nil {
			return nil, err
		}
		read = append(read, m)
	}
	return read, rows.Err()
}

// items are what is in a message, each with where it came from.
func (m message) items() []Item {
	found := contents(m.content)
	found = found[:min(len(found), 999)] // as many as Item.Key can tell apart
	for i := range found {
		item := &found[i]
		if item.ID == "" {
			item.ID = fmt.Sprintf("%s:%s:%d:%d", item.Type, m.chatID, m.id, i)
		}
		item.At, item.AgentID, item.RunID, item.Chat = fromSQL(m.at), m.agentID, m.runID, chat(m.chatID, m.chatTitle)
		item.Title = cmp.Or(item.Title, m.chatTitle, item.Name)
	}
	return found
}
