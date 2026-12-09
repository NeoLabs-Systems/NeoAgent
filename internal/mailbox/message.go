package mailbox

import (
	"bytes"
	"crypto/rand"
	"encoding/hex"
	"io"
	netmail "net/mail"
	"regexp"
	"slices"
	"strings"
	"time"

	"github.com/emersion/go-message"
	_ "github.com/emersion/go-message/charset" // decodes non-UTF-8 mail
	"github.com/emersion/go-message/mail"
)

// Message is the readable part of a message.
type Message struct {
	From, To, Cc, Subject string
	// FromAddress is the sender's bare address, lower-cased.
	FromAddress string
	// MessageID and References are in angle brackets.
	MessageID   string
	References  []string
	Date        time.Time
	Body        string
	Attachments []Attachment
	// Automatic marks mail no person wrote: auto-replies, bounces, lists.
	Automatic bool
	// authResults is the topmost Authentication-Results header: the
	// receiving server's own, when that server adds one.
	authResults string
}

// Attachment is a file a message carries.
type Attachment struct {
	Filename, ContentType string
	Content               []byte
}

func addressText(h mail.Header, key string) string {
	list, err := h.AddressList(key)
	if err != nil || len(list) == 0 {
		raw, _ := h.Text(key)
		return raw
	}
	parts := make([]string, len(list))
	for i, a := range list {
		if a.Name != "" {
			parts[i] = displayName(a.Name) + " <" + a.Address + ">"
		} else {
			parts[i] = a.Address
		}
	}
	return strings.Join(parts, ", ")
}

// displayName quotes a name that would not read as one, as mailparser does.
func displayName(name string) string {
	if strings.ContainsAny(name, `",;:<>@()[]\`) {
		return `"` + strings.NewReplacer(`\`, `\\`, `"`, `\"`).Replace(name) + `"`
	}
	return name
}

var tagPattern = regexp.MustCompile(`(?s)<style.*?</style>|<script.*?</script>|<[^>]+>`)

// Parse reads a raw message.
func Parse(raw []byte) (Message, error) {
	r, err := mail.CreateReader(bytes.NewReader(raw))
	if err != nil && r == nil {
		return Message{}, err
	}
	h := r.Header
	out := Message{From: addressText(h, "From"), To: addressText(h, "To"), Cc: addressText(h, "Cc")}
	if from, err := h.AddressList("From"); err == nil && len(from) > 0 {
		out.FromAddress = strings.ToLower(from[0].Address)
	}
	out.Subject, _ = h.Subject()
	out.MessageID, _ = h.MessageID()
	if out.MessageID != "" {
		out.MessageID = "<" + out.MessageID + ">"
	}
	if refs, err := h.MsgIDList("References"); err == nil {
		for _, ref := range refs {
			out.References = append(out.References, "<"+ref+">")
		}
	}
	auto := strings.ToLower(h.Get("Auto-Submitted"))
	precedence := strings.ToLower(h.Get("Precedence"))
	out.Automatic = (auto != "" && auto != "no") || precedence == "bulk" || precedence == "list" || precedence == "junk" ||
		h.Get("List-Id") != "" || h.Get("X-Autoreply") != "" || h.Get("X-Autorespond") != ""
	if results := h.Values("Authentication-Results"); len(results) > 0 {
		out.authResults = results[0]
	}
	out.Date, _ = h.Date()
	var plain, html string
	for {
		part, err := r.NextPart()
		if err == io.EOF {
			break
		}
		if err != nil {
			if message.IsUnknownCharset(err) || message.IsUnknownEncoding(err) {
				continue
			}
			break
		}
		body, _ := io.ReadAll(part.Body)
		switch ph := part.Header.(type) {
		case *mail.InlineHeader:
			ct, _, _ := ph.ContentType()
			switch {
			case ct == "text/plain" && plain == "":
				plain = string(body)
			case ct == "text/html" && html == "":
				html = string(body)
			}
		case *mail.AttachmentHeader:
			name, _ := ph.Filename()
			ct, _, _ := ph.ContentType()
			out.Attachments = append(out.Attachments, Attachment{Filename: name, ContentType: ct, Content: body})
		}
	}
	out.Body = plain
	if out.Body == "" && html != "" {
		out.Body = strings.TrimSpace(tagPattern.ReplaceAllString(html, ""))
	}
	return out, nil
}

// Draft is a plain-text message to compose.
type Draft struct {
	From, To, Cc, Subject, Body string
	// InReplyTo and References thread a reply.
	InReplyTo  string
	References []string
	// Name is the sender's display name.
	Name        string
	Attachments []Attachment
}

func randomID() string {
	b := make([]byte, 16)
	_, _ = rand.Read(b)
	return hex.EncodeToString(b)
}

// Compose writes the message and returns it with its Message-ID; Bcc stays
// out of the headers.
func Compose(d Draft) ([]byte, string, error) {
	var h mail.Header
	h.SetDate(time.Now())
	h.SetSubject(d.Subject)
	domain := "neoagent"
	if at := strings.LastIndex(d.From, "@"); at >= 0 {
		domain = d.From[at+1:]
	}
	msgID := randomID() + "@" + domain
	h.SetMessageID(msgID)
	from := d.From
	if d.Name != "" {
		from = (&netmail.Address{Name: d.Name, Address: d.From}).String()
	}
	for _, f := range []struct{ key, value string }{{"From", from}, {"To", d.To}, {"Cc", d.Cc}} {
		if f.value == "" {
			continue
		}
		if list, err := netmail.ParseAddressList(f.value); err == nil {
			addrs := make([]*mail.Address, len(list))
			for i, a := range list {
				addrs[i] = (*mail.Address)(a)
			}
			h.SetAddressList(f.key, addrs)
		} else {
			h.SetText(f.key, f.value)
		}
	}
	if d.InReplyTo != "" {
		h.Set("In-Reply-To", d.InReplyTo)
	}
	if len(d.References) > 0 {
		h.Set("References", strings.Join(d.References, " "))
	}
	var buf bytes.Buffer
	if err := writeBody(&buf, h, d); err != nil {
		return nil, "", err
	}
	return buf.Bytes(), "<" + msgID + ">", nil
}

func textHeader() mail.InlineHeader {
	var th mail.InlineHeader
	th.SetContentType("text/plain", map[string]string{"charset": "utf-8"})
	th.Set("Content-Transfer-Encoding", "quoted-printable")
	return th
}

// writeBody writes the text alone, or the text and the attachments.
func writeBody(buf *bytes.Buffer, h mail.Header, d Draft) error {
	if len(d.Attachments) == 0 {
		h.SetContentType("text/plain", map[string]string{"charset": "utf-8"})
		h.Set("Content-Transfer-Encoding", "quoted-printable")
		w, err := mail.CreateSingleInlineWriter(buf, h)
		if err != nil {
			return err
		}
		if _, err := io.WriteString(w, d.Body); err != nil {
			return err
		}
		return w.Close()
	}
	mw, err := mail.CreateWriter(buf, h)
	if err != nil {
		return err
	}
	tw, err := mw.CreateSingleInline(textHeader())
	if err != nil {
		return err
	}
	if _, err := io.WriteString(tw, d.Body); err != nil {
		return err
	}
	if err := tw.Close(); err != nil {
		return err
	}
	for _, at := range d.Attachments {
		var ah mail.AttachmentHeader
		ah.SetContentType(at.ContentType, nil)
		ah.SetFilename(at.Filename)
		aw, err := mw.CreateAttachment(ah)
		if err != nil {
			return err
		}
		if _, err := aw.Write(at.Content); err != nil {
			return err
		}
		if err := aw.Close(); err != nil {
			return err
		}
	}
	return mw.Close()
}

// Recipients are the bare addresses in address fields.
func Recipients(fields ...string) []string {
	var out []string
	for _, f := range fields {
		if f == "" {
			continue
		}
		if list, err := netmail.ParseAddressList(f); err == nil {
			for _, a := range list {
				out = append(out, a.Address)
			}
			continue
		}
		for _, part := range strings.Split(f, ",") {
			if p := strings.TrimSpace(part); p != "" {
				out = append(out, p)
			}
		}
	}
	return out
}

var reSubject = regexp.MustCompile(`(?i)^re:`)

// ReplySubject is the subject of a reply to subject.
func ReplySubject(subject string) string {
	if reSubject.MatchString(subject) {
		return subject
	}
	return "Re: " + subject
}

// Thread is what a reply to m carries to stay in its thread.
func (m Message) Thread() (inReplyTo string, references []string) {
	references = append([]string(nil), m.References...)
	if m.MessageID != "" {
		references = append(references, m.MessageID)
	}
	return m.MessageID, references
}

var authResult = regexp.MustCompile(`(?i)\b(dmarc|dkim|spf)=(\w+)([^;]*)`)
var authProperty = regexp.MustCompile(`(?i)\b(header\.from|header\.d|header\.i|smtp\.mailfrom)=([^\s;]+)`)

// SenderVerified reports that the account's mail server vouched that the
// sender's domain sent m (DMARC, or DKIM or SPF aligned with the From
// domain), so its From address is not forged. Only the topmost
// Authentication-Results header can be the server's own, and only when its
// authserv-id names the account's provider: a server that adds none leaves
// on top whatever the sender wrote.
func (a Account) SenderVerified(m Message) bool {
	id, _, _ := strings.Cut(m.authResults, ";")
	id = strings.TrimSpace(id)
	if i := strings.IndexAny(id, " \t("); i >= 0 {
		id = id[:i]
	}
	if m.FromAddress == "" || id == "" || !slices.ContainsFunc(a.stampers(), func(d string) bool { return within(id, d) }) {
		return false
	}
	return senderVerified(m.authResults, m.FromAddress)
}

// senderVerified reads an Authentication-Results header (RFC 8601): a
// passing DMARC check for the From domain, or a passing DKIM signature or
// SPF check whose domain aligns with it.
func senderVerified(results, from string) bool {
	_, domain, ok := strings.Cut(from, "@")
	if !ok {
		return false
	}
	for _, m := range authResult.FindAllStringSubmatch(results, -1) {
		method, verdict, props := strings.ToLower(m[1]), strings.ToLower(m[2]), m[3]
		if verdict != "pass" {
			continue
		}
		var checked []string
		for _, p := range authProperty.FindAllStringSubmatch(props, -1) {
			value := strings.ToLower(strings.Trim(p[2], `"`))
			if _, d, ok := strings.Cut(value, "@"); ok {
				value = d
			}
			checked = append(checked, value)
		}
		if method == "dmarc" && len(checked) == 0 {
			return true
		}
		for _, d := range checked {
			if aligned(d, domain) {
				return true
			}
		}
	}
	return false
}

// within reports that host is domain or a name inside it.
func within(host, domain string) bool {
	host, domain = strings.ToLower(host), strings.ToLower(domain)
	return host == domain || strings.HasSuffix(host, "."+domain)
}

// aligned is relaxed alignment: the same domain or one inside the other.
func aligned(a, b string) bool {
	a, b = strings.ToLower(a), strings.ToLower(b)
	return a == b || strings.HasSuffix(a, "."+b) || strings.HasSuffix(b, "."+a)
}
