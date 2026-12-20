// Package mailbox is a mail account over IMAP and SMTP with an app password:
// signing in, reading and composing messages, delivering them, and the
// providers a person picks from. The Email & Calendar integration and the
// email messaging channel both use it.
package mailbox

import (
	"context"
	"crypto/tls"
	"errors"
	"fmt"
	"math"
	"net"
	"net/smtp"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/emersion/go-imap/v2"
	"github.com/emersion/go-imap/v2/imapclient"
)

// Server is an IMAP or SMTP endpoint; Secure is implicit TLS, otherwise
// STARTTLS is required.
type Server struct {
	Host   string `json:"host"`
	Port   int    `json:"port"`
	Secure bool   `json:"secure"`
}

// Account is a mail account as it is stored.
type Account struct {
	Email         string `json:"email"`
	Username      string `json:"username"`
	Password      string `json:"password"`
	IMAP          Server `json:"imap"`
	SMTP          Server `json:"smtp"`
	SavesSentMail bool   `json:"savesSentMail"`
}

var (
	imapPorts   = []int{143, 993}
	smtpPorts   = []int{25, 465, 587, 2525}
	hostPattern = regexp.MustCompile(`(?i)^[a-z0-9.-]{1,253}$`)
)

// ParseServer validates a server a person entered for a custom provider;
// kind is "imap" or "smtp".
func ParseServer(host string, port float64, kind string) (Server, error) {
	host = strings.ToLower(strings.TrimSpace(host))
	ports := smtpPorts
	if kind == "imap" {
		ports = imapPorts
	}
	label := strings.ToUpper(kind)
	if !hostPattern.MatchString(host) {
		return Server{}, fmt.Errorf("%s server must be a host name.", label)
	}
	if port != math.Trunc(port) || !slices.Contains(ports, int(port)) {
		names := make([]string, len(ports))
		for i, p := range ports {
			names[i] = strconv.Itoa(p)
		}
		return Server{}, fmt.Errorf("%s port must be one of %s.", label, strings.Join(names, ", "))
	}
	p := int(port)
	return Server{Host: host, Port: p, Secure: p == 993 || p == 465}, nil
}

// Dial opens connections to mail servers; tests replace it.
var Dial = func(ctx context.Context, s Server) (net.Conn, error) {
	d := &net.Dialer{Timeout: 15 * time.Second}
	addr := net.JoinHostPort(s.Host, strconv.Itoa(s.Port))
	if s.Secure {
		return (&tls.Dialer{NetDialer: d, Config: &tls.Config{ServerName: s.Host}}).DialContext(ctx, "tcp", addr)
	}
	return d.DialContext(ctx, "tcp", addr)
}

// InsecureForTests skips STARTTLS for plain test servers.
var InsecureForTests = false

// ErrRejected is a sign-in the server refused.
var ErrRejected = errors.New("The mail server rejected the email address or app password.")

func authFailed(err error) bool {
	var imapErr *imap.Error
	return errors.As(err, &imapErr) && (imapErr.Code == imap.ResponseCodeAuthenticationFailed || imapErr.Code == imap.ResponseCodeAuthorizationFailed ||
		imapErr.Type == imap.StatusResponseTypeNo)
}

// Open signs in to the account's IMAP server. The client is closed when ctx
// ends; the caller logs out.
func Open(ctx context.Context, a Account, opts *imapclient.Options) (*imapclient.Client, error) {
	conn, err := Dial(ctx, a.IMAP)
	if err != nil {
		return nil, err
	}
	if opts == nil {
		opts = &imapclient.Options{}
	}
	opts.TLSConfig = &tls.Config{ServerName: a.IMAP.Host}
	var c *imapclient.Client
	if a.IMAP.Secure || InsecureForTests {
		c = imapclient.New(conn, opts)
	} else if c, err = imapclient.NewStartTLS(conn, opts); err != nil {
		conn.Close()
		return nil, err
	}
	context.AfterFunc(ctx, func() { c.Close() })
	if err := c.Login(a.Username, a.Password).Wait(); err != nil {
		c.Close()
		if authFailed(err) {
			return nil, ErrRejected
		}
		return nil, err
	}
	return c, nil
}

// WithIMAP signs in, runs work, and signs out.
func WithIMAP[T any](ctx context.Context, a Account, work func(*imapclient.Client) (T, error)) (T, error) {
	var zero T
	ctx, cancel := context.WithCancel(ctx)
	defer cancel()
	c, err := Open(ctx, a, nil)
	if err != nil {
		return zero, err
	}
	defer func() {
		if c.Logout().Wait() != nil {
			c.Close()
		}
	}()
	return work(c)
}

// Verify signs in once, so a wrong password fails at setup.
func Verify(ctx context.Context, a Account) error {
	_, err := WithIMAP(ctx, a, func(c *imapclient.Client) (struct{}, error) { return struct{}{}, c.Noop().Wait() })
	return err
}

// loginAuth is SMTP AUTH LOGIN for servers that do not offer PLAIN.
type loginAuth struct{ user, pass string }

func (a loginAuth) Start(*smtp.ServerInfo) (string, []byte, error) { return "LOGIN", nil, nil }

func (a loginAuth) Next(from []byte, more bool) ([]byte, error) {
	if !more {
		return nil, nil
	}
	if strings.Contains(strings.ToLower(string(from)), "user") {
		return []byte(a.user), nil
	}
	return []byte(a.pass), nil
}

// SendSMTP delivers a message; tests replace it.
var SendSMTP = func(ctx context.Context, a Account, from string, to []string, raw []byte) error {
	conn, err := Dial(ctx, a.SMTP)
	if err != nil {
		return err
	}
	stop := context.AfterFunc(ctx, func() { conn.Close() })
	defer stop()
	c, err := smtp.NewClient(conn, a.SMTP.Host)
	if err != nil {
		conn.Close()
		return err
	}
	defer c.Close()
	if !a.SMTP.Secure {
		if ok, _ := c.Extension("STARTTLS"); !ok {
			return errors.New("The mail server does not offer STARTTLS.")
		}
		if err := c.StartTLS(&tls.Config{ServerName: a.SMTP.Host}); err != nil {
			return err
		}
	}
	var auth smtp.Auth = smtp.PlainAuth("", a.Username, a.Password, a.SMTP.Host)
	if _, mechs := c.Extension("AUTH"); !strings.Contains(strings.ToUpper(mechs), "PLAIN") && strings.Contains(strings.ToUpper(mechs), "LOGIN") {
		auth = loginAuth{a.Username, a.Password}
	}
	if err := c.Auth(auth); err != nil {
		return err
	}
	if err := c.Mail(from); err != nil {
		return err
	}
	for _, r := range to {
		if err := c.Rcpt(r); err != nil {
			return err
		}
	}
	w, err := c.Data()
	if err != nil {
		return err
	}
	if _, err := w.Write(raw); err != nil {
		return err
	}
	if err := w.Close(); err != nil {
		return err
	}
	// Closing DATA successfully means the server already accepted the message.
	// A failed or slow QUIT is only a shutdown issue, not a reason to resend.
	if conn.SetDeadline(time.Now().Add(2*time.Second)) == nil {
		_ = c.Quit()
	}
	return nil
}

// KeepSent puts a copy of a sent message in the Sent folder: most servers
// keep none of mail sent over SMTP (Gmail does it itself).
func KeepSent(c *imapclient.Client, a Account, raw []byte) {
	if a.SavesSentMail {
		return
	}
	sent, err := SpecialFolder(c, "sent")
	if err != nil {
		return
	}
	cmd := c.Append(sent, int64(len(raw)), &imap.AppendOptions{Flags: []imap.Flag{imap.FlagSeen}})
	if _, err := cmd.Write(raw); err == nil && cmd.Close() == nil {
		_, _ = cmd.Wait()
	}
}
