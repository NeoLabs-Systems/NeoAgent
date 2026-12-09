package email

import (
	"context"
	"errors"
	"fmt"
	"math"
	"sort"
	"strings"
	"time"

	"github.com/NeoLabs-Systems/neoagent/internal/ai/dyn"
	"github.com/NeoLabs-Systems/neoagent/internal/integrations"
	"github.com/NeoLabs-Systems/neoagent/internal/mailbox"
	"github.com/NeoLabs-Systems/neoagent/internal/memory/jsx"
	"github.com/emersion/go-imap/v2"
	"github.com/emersion/go-imap/v2/imapclient"
	_ "github.com/emersion/go-message/charset" // decodes non-UTF-8 mail
)

const maxBodyChars = 20000

// account is what a mail connection stores: the mail account and where its
// calendars and contacts live.
type account struct {
	mailbox.Account
	CalDAV  *location `json:"caldav"`
	CardDAV *location `json:"carddav"`
}

type location struct {
	Origin string `json:"origin"`
	Home   string `json:"home"`
}

func folderName(v any) string {
	if f := text(v); f != "" {
		return f
	}
	return "INBOX"
}

func selectFolder(c *imapclient.Client, folder any) error {
	_, err := c.Select(folderName(folder), nil).Wait()
	return err
}

func formatAddresses(list []imap.Address) string {
	var parts []string
	for _, a := range list {
		addr := a.Addr()
		switch {
		case a.Name != "" && addr != "":
			parts = append(parts, a.Name+" <"+addr+">")
		case addr != "":
			parts = append(parts, addr)
		}
	}
	return strings.Join(parts, ", ")
}

func searchCriteria(args map[string]any) (*imap.SearchCriteria, error) {
	c := &imap.SearchCriteria{}
	for _, k := range []struct{ arg, header string }{{"from", "From"}, {"to", "To"}, {"subject", "Subject"}} {
		if v := text(args[k.arg]); v != "" {
			c.Header = append(c.Header, imap.SearchCriteriaHeaderField{Key: k.header, Value: v})
		}
	}
	if v := text(args["query"]); v != "" {
		c.Text = append(c.Text, v)
	}
	if args["unread_only"] == true {
		c.NotFlag = append(c.NotFlag, imap.FlagSeen)
	}
	for _, k := range []string{"since", "before"} {
		v := text(args[k])
		if v == "" {
			continue
		}
		ms, ok := jsx.ParseDate(v, time.Local)
		if !ok {
			return nil, fmt.Errorf("%s must be an ISO date.", k)
		}
		t := time.UnixMilli(ms)
		if k == "since" {
			c.Since = t
		} else {
			c.Before = t
		}
	}
	return c, nil
}

func hasFlag(flags []imap.Flag, f imap.Flag) bool {
	for _, x := range flags {
		if strings.EqualFold(string(x), string(f)) {
			return true
		}
	}
	return false
}

func isoMillis(t time.Time) any {
	if t.IsZero() {
		return nil
	}
	return t.UTC().Format("2006-01-02T15:04:05.000Z")
}

func summarize(m *imapclient.FetchMessageBuffer) dyn.Ordered {
	from, to, subject := "", "", ""
	if m.Envelope != nil {
		from, to, subject = formatAddresses(m.Envelope.From), formatAddresses(m.Envelope.To), m.Envelope.Subject
	}
	return dyn.Ordered{
		{Key: "uid", Value: uint32(m.UID)}, {Key: "from", Value: from}, {Key: "to", Value: to}, {Key: "subject", Value: subject},
		{Key: "date", Value: isoMillis(m.InternalDate)}, {Key: "unread", Value: !hasFlag(m.Flags, imap.FlagSeen)},
		{Key: "flagged", Value: hasFlag(m.Flags, imap.FlagFlagged)},
	}
}

func uidArg(v any) (imap.UID, bool) {
	n, ok := integrations.JSNumber(v)
	if !ok || n <= 0 || n != math.Trunc(n) || n > math.MaxUint32 {
		return 0, false
	}
	return imap.UID(n), true
}

func fetchRaw(c *imapclient.Client, uidValue any) ([]byte, error) {
	uid, ok := uidArg(uidValue)
	if !ok {
		return nil, fmt.Errorf("Message %s was not found.", integrations.Str(uidValue))
	}
	msgs, err := c.Fetch(imap.UIDSetNum(uid), &imap.FetchOptions{UID: true, BodySection: []*imap.FetchItemBodySection{{Peek: true}}}).Collect()
	if err != nil {
		return nil, err
	}
	if len(msgs) == 0 || len(msgs[0].BodySection) == 0 || len(msgs[0].BodySection[0].Bytes) == 0 {
		return nil, fmt.Errorf("Message %s was not found.", integrations.Str(uidValue))
	}
	return msgs[0].BodySection[0].Bytes, nil
}

func sliceUTF16(s string, n int) (string, bool) {
	units := 0
	for i, r := range s {
		w := 1
		if r > 0xFFFF {
			w = 2
		}
		if units+w > n {
			return s[:i], true
		}
		units += w
	}
	return s, false
}

func sendMail(ctx context.Context, a account, args map[string]any) (any, error) {
	to, err := integrations.RequireText(args["to"], "to")
	if err != nil {
		return nil, err
	}
	body, err := integrations.RequireText(args["body"], "body")
	if err != nil {
		return nil, err
	}
	cc, bcc, subject := text(args["cc"]), text(args["bcc"]), text(args["subject"])
	return mailbox.WithIMAP(ctx, a.Account, func(c *imapclient.Client) (any, error) {
		inReplyTo := ""
		var refs []string
		if dyn.Truthy(args["reply_to_uid"]) {
			if err := selectFolder(c, args["reply_folder"]); err != nil {
				return nil, err
			}
			raw, err := fetchRaw(c, args["reply_to_uid"])
			if err != nil {
				return nil, err
			}
			original, err := mailbox.Parse(raw)
			if err != nil {
				return nil, err
			}
			inReplyTo, refs = original.Thread()
			if subject == "" {
				subject = mailbox.ReplySubject(original.Subject)
			}
		}
		raw, messageID, err := mailbox.Compose(mailbox.Draft{From: a.Email, To: to, Cc: cc, Subject: subject, Body: body, InReplyTo: inReplyTo, References: refs})
		if err != nil {
			return nil, err
		}
		if err := mailbox.SendSMTP(ctx, a.Account, a.Email, mailbox.Recipients(to, cc, bcc), raw); err != nil {
			return nil, err
		}
		mailbox.KeepSent(c, a.Account, raw)
		return dyn.Ordered{{Key: "sent", Value: true}, {Key: "messageId", Value: messageID}, {Key: "to", Value: to}, {Key: "subject", Value: subject}}, nil
	})
}

// mailTool runs a mail tool; ok is false for other tools.
func mailTool(ctx context.Context, name string, args map[string]any, a account) (any, bool, error) {
	switch name {
	case "email_list_folders":
		out, err := mailbox.WithIMAP(ctx, a.Account, func(c *imapclient.Client) (any, error) {
			folders, err := mailbox.ListFolders(c)
			if err != nil {
				return nil, err
			}
			list := make([]dyn.Ordered, 0, len(folders))
			for _, f := range folders {
				list = append(list, dyn.Ordered{{Key: "path", Value: f.Mailbox}, {Key: "name", Value: mailbox.LeafName(f)}, {Key: "specialUse", Value: mailbox.SpecialUse(f)}})
			}
			return list, nil
		})
		return out, true, err
	case "email_search":
		n, ok := integrations.JSNumber(args["limit"])
		if !ok || n == 0 {
			n = 20
		}
		limit := int(math.Trunc(math.Max(1, math.Min(n, 50))))
		criteria, err := searchCriteria(args)
		if err != nil {
			return nil, true, err
		}
		out, err := mailbox.WithIMAP(ctx, a.Account, func(c *imapclient.Client) (any, error) {
			if err := selectFolder(c, args["folder"]); err != nil {
				return nil, err
			}
			data, err := c.UIDSearch(criteria, nil).Wait()
			if err != nil {
				return nil, err
			}
			uids := data.AllUIDs()
			sort.Slice(uids, func(i, j int) bool { return uids[i] < uids[j] })
			if len(uids) > limit {
				uids = uids[len(uids)-limit:]
			}
			if len(uids) == 0 {
				return []dyn.Ordered{}, nil
			}
			msgs, err := c.Fetch(imap.UIDSetNum(uids...), &imap.FetchOptions{UID: true, Envelope: true, Flags: true, InternalDate: true}).Collect()
			if err != nil {
				return nil, err
			}
			sort.Slice(msgs, func(i, j int) bool { return msgs[i].UID > msgs[j].UID })
			out := make([]dyn.Ordered, 0, len(msgs))
			for _, m := range msgs {
				out = append(out, summarize(m))
			}
			return out, nil
		})
		return out, true, err
	case "email_read":
		out, err := mailbox.WithIMAP(ctx, a.Account, func(c *imapclient.Client) (any, error) {
			if err := selectFolder(c, args["folder"]); err != nil {
				return nil, err
			}
			raw, err := fetchRaw(c, args["uid"])
			if err != nil {
				return nil, err
			}
			p, err := mailbox.Parse(raw)
			if err != nil {
				return nil, err
			}
			body, truncated := sliceUTF16(p.Body, maxBodyChars)
			uid, _ := integrations.JSNumber(args["uid"])
			attachments := make([]dyn.Ordered, len(p.Attachments))
			for i, at := range p.Attachments {
				attachments[i] = dyn.Ordered{{Key: "filename", Value: orNull(at.Filename)}, {Key: "contentType", Value: at.ContentType}, {Key: "size", Value: len(at.Content)}}
			}
			return dyn.Ordered{{Key: "uid", Value: uid}, {Key: "from", Value: p.From}, {Key: "to", Value: p.To}, {Key: "cc", Value: p.Cc},
				{Key: "subject", Value: p.Subject}, {Key: "date", Value: isoMillis(p.Date)}, {Key: "body", Value: body},
				{Key: "truncated", Value: truncated}, {Key: "attachments", Value: attachments}}, nil
		})
		return out, true, err
	case "email_send":
		out, err := sendMail(ctx, a, args)
		return out, true, err
	case "email_update":
		list, _ := args["uids"].([]any)
		var uids []imap.UID
		for _, v := range list {
			if uid, ok := uidArg(v); ok {
				uids = append(uids, uid)
			}
		}
		if len(uids) == 0 {
			return nil, true, errors.New("uids must list at least one message uid.")
		}
		set := imap.UIDSetNum(uids...)
		out, err := mailbox.WithIMAP(ctx, a.Account, func(c *imapclient.Client) (any, error) {
			if err := selectFolder(c, args["folder"]); err != nil {
				return nil, err
			}
			for _, f := range []struct {
				arg  string
				flag imap.Flag
			}{{"read", imap.FlagSeen}, {"flagged", imap.FlagFlagged}} {
				on, isBool := args[f.arg].(bool)
				if !isBool {
					continue
				}
				op := imap.StoreFlagsDel
				if on {
					op = imap.StoreFlagsAdd
				}
				if err := c.Store(set, &imap.StoreFlags{Op: op, Silent: true, Flags: []imap.Flag{f.flag}}, nil).Close(); err != nil {
					return nil, err
				}
			}
			var movedTo any
			if target := text(args["move_to"]); target != "" {
				dest := target
				if mailbox.IsRole(target) {
					found, err := mailbox.SpecialFolder(c, strings.ToLower(target))
					if err != nil {
						return nil, err
					}
					dest = found
				}
				if _, err := c.Move(set, dest).Wait(); err != nil {
					return nil, err
				}
				movedTo = dest
			}
			return dyn.Ordered{{Key: "updated", Value: len(uids)}, {Key: "movedTo", Value: movedTo}}, nil
		})
		return out, true, err
	}
	return nil, false, nil
}
