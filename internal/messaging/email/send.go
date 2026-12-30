package email

import (
	"context"
	"mime"
	"os"
	"path/filepath"
	"strings"
	"unicode/utf8"

	"github.com/NeoLabs-Systems/neoagent/internal/mailbox"
	"github.com/NeoLabs-Systems/neoagent/internal/messaging"
	"github.com/emersion/go-imap/v2"
	"github.com/emersion/go-imap/v2/imapclient"
)

// maxSubject is the longest subject taken from a message's first line.
const maxSubject = 78

// SendMessage writes to an address in the thread its last mail started.
// Only someone allowed to message the agent can be written to; on the shared
// mailbox the route has already pinned the address to the person it serves.
func (p *Platform) SendMessage(ctx context.Context, to, content string, _ messaging.SendOptions) (messaging.SendResult, error) {
	return p.send(ctx, to, content, "")
}

// SendFile is SendMessage with the file attached to the mail.
func (p *Platform) SendFile(ctx context.Context, to, content, file string, _ messaging.SendOptions) (messaging.SendResult, error) {
	return p.send(ctx, to, content, file)
}

func (p *Platform) send(ctx context.Context, to, content, mediaPath string) (messaging.SendResult, error) {
	to = normalize(to)
	if !mailbox.ValidEmail(to) {
		return messaging.SendResult{Success: false, Error: "not an email address", Reason: "invalid_recipient"}, nil
	}
	original, known := p.thread(ctx, to)
	if !p.mayWrite(to, known) {
		return messaging.SendResult{Success: false, Reason: "recipient_not_allowed",
			Error: "The agent only writes to addresses allowed to message it. Add " + to + " under Who can message to write to it."}, nil
	}
	draft := mailbox.Draft{From: p.account.Email, To: to, Body: content, Name: p.agentName()}
	if known {
		draft.InReplyTo, draft.References = original.Thread()
		draft.Subject = mailbox.ReplySubject(original.Subject)
	} else {
		draft.Subject = subjectOf(content)
	}
	if mediaPath != "" {
		file, err := os.ReadFile(mediaPath)
		if err != nil {
			return messaging.SendResult{}, err
		}
		kind := mime.TypeByExtension(filepath.Ext(mediaPath))
		if kind == "" {
			kind = "application/octet-stream"
		}
		draft.Attachments = []mailbox.Attachment{{Filename: filepath.Base(mediaPath), ContentType: kind, Content: file}}
	}
	raw, messageID, err := mailbox.Compose(draft)
	if err != nil {
		return messaging.SendResult{}, err
	}
	if err := mailbox.SendSMTP(ctx, p.account, p.account.Email, []string{to}, raw); err != nil {
		return messaging.SendResult{}, err
	}
	if !p.account.SavesSentMail {
		_, _ = mailbox.WithIMAP(ctx, p.account, func(c *imapclient.Client) (struct{}, error) {
			mailbox.KeepSent(c, p.account, raw)
			return struct{}{}, nil
		})
	}
	// The next message continues this thread.
	sent := mailbox.Message{Subject: draft.Subject, MessageID: messageID, References: draft.References}
	p.mu.Lock()
	p.threads[to] = sent
	p.mu.Unlock()
	return messaging.SendResult{Success: true, MessageID: messageID}, nil
}

// mayWrite is the recipient lock. An address on the allowlist may always be
// written to; one that wrote first may be answered while the policy still
// admits it. Even with "anyone" allowed in, the agent cannot write to a
// stranger. On the shared mailbox the route has already pinned the address.
func (p *Platform) mayWrite(to string, wroteFirst bool) bool {
	if p.guard.Gated() {
		return true
	}
	policy := p.guard.Policy()
	if policy.DirectPolicy == "disabled" {
		return false
	}
	for _, rule := range policy.DirectRules {
		if rule.Scope == "email" && strings.EqualFold(rule.Value, to) {
			return true
		}
	}
	return wroteFirst && p.guard.Evaluate(messaging.AccessContext{Platform: name, SenderID: to, ChatID: to, IsDirect: true}).Allowed
}

// thread is the last message exchanged with an address: remembered, or after
// a restart the newest mail from it in the inbox.
func (p *Platform) thread(ctx context.Context, address string) (mailbox.Message, bool) {
	p.mu.Lock()
	m, ok := p.threads[address]
	p.mu.Unlock()
	if ok {
		return m, true
	}
	m, err := mailbox.WithIMAP(ctx, p.account, func(c *imapclient.Client) (mailbox.Message, error) {
		if _, err := c.Select("INBOX", &imap.SelectOptions{ReadOnly: true}).Wait(); err != nil {
			return mailbox.Message{}, err
		}
		found, err := c.UIDSearch(&imap.SearchCriteria{Header: []imap.SearchCriteriaHeaderField{{Key: "From", Value: address}}}, nil).Wait()
		if err != nil {
			return mailbox.Message{}, err
		}
		uids := found.AllUIDs()
		if len(uids) == 0 {
			return mailbox.Message{}, nil
		}
		msgs, err := c.Fetch(imap.UIDSetNum(uids[len(uids)-1]), &imap.FetchOptions{BodySection: []*imap.FetchItemBodySection{{Specifier: imap.PartSpecifierHeader, Peek: true}}}).Collect()
		if err != nil || len(msgs) == 0 || len(msgs[0].BodySection) == 0 {
			return mailbox.Message{}, err
		}
		return mailbox.Parse(msgs[0].BodySection[0].Bytes)
	})
	// The search matches the whole From header, display name included, and
	// a From the server did not vouch for may be forged: only the address's
	// own verified mail opens a thread to it.
	if err != nil || m.MessageID == "" || m.FromAddress != address || !p.account.SenderVerified(m) {
		return mailbox.Message{}, false
	}
	p.mu.Lock()
	p.threads[address] = m
	p.mu.Unlock()
	return m, true
}

// subjectOf is the subject of a message that starts a thread: its first
// line, without Markdown marks, cut at a word.
func subjectOf(content string) string {
	line, _, _ := strings.Cut(strings.TrimSpace(content), "\n")
	line = strings.TrimSpace(strings.Trim(line, "#*_` "))
	if utf8.RuneCountInString(line) <= maxSubject {
		return line
	}
	cut := string([]rune(line)[:maxSubject])
	if i := strings.LastIndex(cut, " "); i > maxSubject/2 {
		cut = cut[:i]
	}
	return cut + "…"
}

func (p *Platform) agentName() string {
	if p.deps.AgentName == nil {
		return ""
	}
	return p.deps.AgentName(p.cfg.UserID, p.cfg.AgentID)
}
