package email

import (
	"context"
	"encoding/json"
	"fmt"
	"mime"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"github.com/NeoLabs-Systems/neoagent/internal/mailbox"
	"github.com/NeoLabs-Systems/neoagent/internal/messaging"
	"github.com/emersion/go-imap/v2"
	"github.com/emersion/go-imap/v2/imapclient"
)

const (
	// idleFor is how long one IDLE lasts; servers drop it after 30 minutes.
	idleFor = 20 * time.Minute
	// pollEvery is how often a server without IDLE is asked for new mail.
	pollEvery = time.Minute
	// maxBatch bounds the mail answered at once, such as after a long outage.
	maxBatch      = 20
	maxMediaBytes = 20 << 20
	retryMin      = 5 * time.Second
	retryMax      = 5 * time.Minute
)

// cursor is where reading left off, kept across restarts so mail that came
// while the server was down is still answered.
type cursor struct {
	Validity uint32 `json:"uidValidity"`
	Last     uint32 `json:"lastUid"`
}

func (p *Platform) cursorPath() string {
	if p.cfg.AuthDir == "" {
		return ""
	}
	return filepath.Join(p.cfg.AuthDir, "email-cursor.json")
}

func (p *Platform) loadCursor() (cursor, bool) {
	var c cursor
	path := p.cursorPath()
	if path == "" {
		return c, false
	}
	raw, err := os.ReadFile(path)
	if err != nil || json.Unmarshal(raw, &c) != nil || c.Validity == 0 {
		return cursor{}, false
	}
	return c, true
}

func (p *Platform) saveCursor(c cursor) {
	path := p.cursorPath()
	if path == "" {
		return
	}
	raw, _ := json.Marshal(c)
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err == nil {
		_ = os.WriteFile(path, raw, 0o600)
	}
}

// receive reads new mail until ctx ends, reconnecting after failures.
func (p *Platform) receive(ctx context.Context) {
	wait := retryMin
	for ctx.Err() == nil {
		connected, err := p.session(ctx)
		if ctx.Err() != nil {
			return
		}
		if connected {
			wait = retryMin
		}
		p.log.Warn("email: receiving stopped, retrying", "error", err, "in", wait)
		p.setStatus(messaging.StatusReconnecting)
		p.ev.Error(messaging.ErrorInfo{Message: err.Error(), WillReconnect: true})
		select {
		case <-ctx.Done():
			return
		case <-time.After(wait):
		}
		wait = min(wait*2, retryMax)
	}
}

// session is one IMAP connection: it answers what came in, then waits for
// more with IDLE, or by asking again a minute later.
func (p *Platform) session(ctx context.Context) (connected bool, err error) {
	ctx, cancel := context.WithCancel(ctx)
	defer cancel()
	arrived := make(chan struct{}, 1)
	c, err := mailbox.Open(ctx, p.account, &imapclient.Options{UnilateralDataHandler: &imapclient.UnilateralDataHandler{
		Mailbox: func(data *imapclient.UnilateralDataMailbox) {
			if data.NumMessages != nil {
				select {
				case arrived <- struct{}{}:
				default:
				}
			}
		},
	}})
	if err != nil {
		return false, err
	}
	defer c.Close()
	selected, err := c.Select("INBOX", nil).Wait()
	if err != nil {
		return false, err
	}
	cur, ok := p.loadCursor()
	if !ok || cur.Validity != selected.UIDValidity {
		// A new mailbox, or one the server renumbered: start from now.
		var last uint32
		if selected.UIDNext > 0 {
			last = uint32(selected.UIDNext) - 1
		}
		cur = cursor{Validity: selected.UIDValidity, Last: last}
		p.saveCursor(cur)
	}
	p.setStatus(messaging.StatusConnected)
	connected = true
	idle := c.Caps().Has(imap.CapIdle)
	for {
		var backlog bool
		if cur, backlog, err = p.readNew(ctx, c, cur); err != nil {
			return connected, err
		}
		if backlog {
			// Resume from the newly saved cursor without waiting for fresh
			// mail: there are already more messages in the inbox.
			continue
		}
		if !idle {
			select {
			case <-ctx.Done():
				return connected, ctx.Err()
			case <-time.After(pollEvery):
			}
			continue
		}
		cmd, err := c.Idle()
		if err != nil {
			return connected, err
		}
		select {
		case <-ctx.Done():
		case <-arrived:
		case <-time.After(idleFor):
		}
		if err := cmd.Close(); err != nil {
			return connected, err
		}
		if err := cmd.Wait(); err != nil {
			return connected, err
		}
		if ctx.Err() != nil {
			return connected, ctx.Err()
		}
	}
}

// readNew answers one batch after the cursor, oldest first. The boolean
// reports that more messages already wait in the inbox.
func (p *Platform) readNew(ctx context.Context, c *imapclient.Client, cur cursor) (cursor, bool, error) {
	var set imap.UIDSet
	set.AddRange(imap.UID(cur.Last+1), 0)
	found, err := c.UIDSearch(&imap.SearchCriteria{UID: []imap.UIDSet{set}}, nil).Wait()
	if err != nil {
		return cur, false, err
	}
	uids := found.AllUIDs()
	slices.Sort(uids)
	// "n:*" always matches the last message, even one already read.
	for len(uids) > 0 && uint32(uids[0]) <= cur.Last {
		uids = uids[1:]
	}
	backlog := len(uids) > maxBatch
	if backlog {
		uids = uids[:maxBatch]
	}
	for _, uid := range uids {
		if err := ctx.Err(); err != nil {
			return cur, false, err
		}
		msgs, err := c.Fetch(imap.UIDSetNum(uid), &imap.FetchOptions{UID: true, BodySection: []*imap.FetchItemBodySection{{Peek: true}}}).Collect()
		if err != nil {
			return cur, false, err
		}
		if len(msgs) == 1 && len(msgs[0].BodySection) > 0 {
			if p.deliver(ctx, msgs[0].BodySection[0].Bytes) {
				// Mail the agent took is read; mail it ignored is left as it was.
				_ = c.Store(imap.UIDSetNum(uid), &imap.StoreFlags{Op: imap.StoreFlagsAdd, Silent: true, Flags: []imap.Flag{imap.FlagSeen}}, nil).Close()
			}
		}
		cur.Last = uint32(uid)
		p.saveCursor(cur)
	}
	return cur, backlog, nil
}

// deliver hands a message to the agent if its sender may write to it, and
// reports whether it did.
func (p *Platform) deliver(ctx context.Context, raw []byte) bool {
	m, err := mailbox.Parse(raw)
	if err != nil || m.FromAddress == "" || m.Automatic || m.FromAddress == normalize(p.account.Email) {
		return false
	}
	// Anyone can put any address in From; only mail its domain sent counts.
	if !p.account.SenderVerified(m) {
		p.log.Warn("email: ignored a message whose sender the mail server could not verify", "from", messaging.MaskSenderID(m.FromAddress))
		return false
	}
	access := messaging.AccessContext{Platform: name, SenderID: m.FromAddress, ChatID: m.FromAddress, IsDirect: true,
		Text: m.Subject + "\n" + m.Body, MessageID: m.MessageID, SenderName: senderName(m)}
	if !p.guard.Check(access, messaging.BlockedOptions{SenderName: senderName(m), Meta: m.Subject}).Allowed {
		return false
	}
	p.mu.Lock()
	p.threads[m.FromAddress] = m
	p.mu.Unlock()
	in := messaging.Inbound{
		Platform: name, ChatID: m.FromAddress, MessageID: m.MessageID, Sender: m.FromAddress,
		SenderName: senderName(m), SenderUsername: m.FromAddress, Content: content(m),
		Timestamp: m.Date.UTC().Format("2006-01-02T15:04:05.000Z"),
		Metadata:  map[string]any{"subject": m.Subject},
	}
	if m.Date.IsZero() {
		in.Timestamp = time.Now().UTC().Format("2006-01-02T15:04:05.000Z")
	}
	p.attachMedia(ctx, m, &in)
	p.ev.Message(in)
	return true
}

func senderName(m mailbox.Message) string {
	if i := strings.Index(m.From, " <"); i > 0 {
		return strings.Trim(m.From[:i], `"`)
	}
	return m.FromAddress
}

// content is what the agent reads: the subject, the new text without the
// quoted thread below it, and the files that came with it.
func content(m mailbox.Message) string {
	var b strings.Builder
	if m.Subject != "" {
		b.WriteString("Subject: " + m.Subject + "\n\n")
	}
	b.WriteString(withoutQuote(m.Body))
	for _, at := range m.Attachments {
		name := at.Filename
		if name == "" {
			name = at.ContentType
		}
		fmt.Fprintf(&b, "\n[Attached: %s]", name)
	}
	return strings.TrimSpace(b.String())
}

// attachMedia keeps the first image or audio attachment for the agent.
func (p *Platform) attachMedia(ctx context.Context, m mailbox.Message, in *messaging.Inbound) {
	if p.deps.Media == nil || p.cfg.UserID == 0 {
		return
	}
	for _, at := range m.Attachments {
		kind, _, _ := strings.Cut(at.ContentType, "/")
		if (kind != "image" && kind != "audio") || len(at.Content) > maxMediaBytes {
			continue
		}
		ext := ""
		if exts, _ := mime.ExtensionsByType(at.ContentType); len(exts) > 0 {
			ext = strings.TrimPrefix(exts[0], ".")
		}
		if e := strings.TrimPrefix(filepath.Ext(at.Filename), "."); e != "" {
			ext = strings.ToLower(e)
		}
		path, err := p.deps.Media.SaveInboundMedia(ctx, p.cfg.UserID, InboundMedia{
			FilenameBase: fmt.Sprintf("%d_email", time.Now().UnixMilli()), Extension: ext,
			ContentType: at.ContentType, Content: at.Content, MessageID: m.MessageID,
		})
		if err != nil {
			in.MediaError = err.Error()
			return
		}
		in.MediaType, in.LocalMediaPath, in.MediaFileName = kind, path, at.Filename
		if kind == "audio" {
			in.VoiceNote = map[string]any{"source": "email_audio_file", "durationSec": nil}
		}
		return
	}
}
