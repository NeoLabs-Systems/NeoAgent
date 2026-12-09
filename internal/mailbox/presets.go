package mailbox

import (
	"errors"
	"regexp"
	"strconv"
	"strings"
)

// Preset is a mail provider a person picks instead of entering servers.
type Preset struct {
	ID, Label, Icon     string
	IMAP, SMTP          Server
	SavesSentMail       bool
	CalDAVURL           string
	CardDAVURL          string
	PasswordURL         string
	Help                string
	Custom, Unsupported bool
	AlternativeProvider string
	// Stampers are the domains of the servers that check incoming mail and
	// add its Authentication-Results header.
	Stampers []string
}

// Presets are the mail providers offered, ending with one to enter by hand.
var Presets = []Preset{
	{ID: "gmail", Label: "Gmail", Icon: "google",
		IMAP: Server{"imap.gmail.com", 993, true}, SMTP: Server{"smtp.gmail.com", 465, true}, SavesSentMail: true,
		Stampers:    []string{"google.com"},
		PasswordURL: "https://myaccount.google.com/apppasswords",
		Help:        "Turn on 2-Step Verification for your Google account, then create an app password named NeoAgent. For Google Calendar, add a Calendar link with its secret iCal address."},
	{ID: "icloud", Label: "iCloud", Icon: "apple",
		IMAP: Server{"imap.mail.me.com", 993, true}, SMTP: Server{"smtp.mail.me.com", 587, false},
		Stampers:  []string{"icloud.com", "apple.com", "me.com"},
		CalDAVURL: "https://caldav.icloud.com", CardDAVURL: "https://contacts.icloud.com",
		PasswordURL: "https://account.apple.com/account/manage",
		Help:        "Under Sign-In and Security, choose App-Specific Passwords and create one named NeoAgent. Use your Apple Account email address."},
	{ID: "fastmail", Label: "Fastmail", Icon: "mail",
		IMAP: Server{"imap.fastmail.com", 993, true}, SMTP: Server{"smtp.fastmail.com", 465, true},
		Stampers:  []string{"messagingengine.com", "fastmail.com"},
		CalDAVURL: "https://caldav.fastmail.com", CardDAVURL: "https://carddav.fastmail.com",
		PasswordURL: "https://www.fastmail.help/hc/en-us/articles/360058752854-App-passwords",
		Help:        "Create an app password with access to mail, calendars and contacts."},
	{ID: "yahoo", Label: "Yahoo Mail", Icon: "mail",
		IMAP: Server{"imap.mail.yahoo.com", 993, true}, SMTP: Server{"smtp.mail.yahoo.com", 465, true},
		Stampers:    []string{"yahoo.com"},
		PasswordURL: "https://login.yahoo.com/account/security",
		Help:        "Under Account Security, choose Generate app password and name it NeoAgent."},
	{ID: "outlook", Label: "Outlook / Microsoft 365", Icon: "microsoft", Unsupported: true, AlternativeProvider: "microsoft_365",
		Help: "Microsoft no longer accepts app passwords for mail. Connect it through the Microsoft 365 integration instead, or add your Outlook calendar as a Calendar link."},
	{ID: "custom", Label: "Other provider", Icon: "mail", Custom: true,
		Help: "Enter the IMAP and SMTP servers from your provider. Calendar and contacts are optional and need CalDAV or CardDAV URLs."},
}

// stampers are the domains whose servers stamp the account's incoming mail:
// its provider's, or for a server entered by hand the domain it is in.
func (a Account) stampers() []string {
	for _, p := range Presets {
		if p.IMAP.Host != "" && strings.EqualFold(p.IMAP.Host, a.IMAP.Host) {
			return p.Stampers
		}
	}
	if _, parent, ok := strings.Cut(strings.ToLower(a.IMAP.Host), "."); ok && strings.Contains(parent, ".") {
		return []string{parent}
	}
	return []string{strings.ToLower(a.IMAP.Host)}
}

// FindPreset is the preset with id, or nil.
func FindPreset(id string) *Preset {
	id = strings.TrimSpace(id)
	for i := range Presets {
		if Presets[i].ID == id {
			return &Presets[i]
		}
	}
	return nil
}

// Setup is what a person enters to connect an account.
type Setup struct {
	Preset, Email, Username, Password string
	// The servers of a custom provider.
	IMAPHost, SMTPHost string
	IMAPPort, SMTPPort float64
}

var (
	emailPattern = regexp.MustCompile(`^[^\s@]+@[^\s@]+\.[^\s@]+$`)
	whitespace   = regexp.MustCompile(`\s+`)
)

// ValidEmail reports whether s reads as an email address.
func ValidEmail(s string) bool { return emailPattern.MatchString(s) }

// FormSetup reads the account form every setup screen sends: preset, email,
// username, password, and for a custom provider imap and smtp as
// {host, port}.
func FormSetup(form map[string]any) Setup {
	str := func(v any) string { t, _ := v.(string); return strings.TrimSpace(t) }
	server := func(key string) (string, float64) {
		m, _ := form[key].(map[string]any)
		switch port := m["port"].(type) {
		case float64:
			return str(m["host"]), port
		case string:
			n, _ := strconv.ParseFloat(strings.TrimSpace(port), 64)
			return str(m["host"]), n
		}
		return str(m["host"]), 0
	}
	s := Setup{Preset: str(form["preset"]), Email: str(form["email"]), Username: str(form["username"]), Password: str(form["password"])}
	s.IMAPHost, s.IMAPPort = server("imap")
	s.SMTPHost, s.SMTPPort = server("smtp")
	return s
}

// Form is a setup as FormSetup reads it, to store and read back.
func (s Setup) Form() map[string]any {
	return map[string]any{"preset": s.Preset, "email": s.Email, "username": s.Username, "password": s.Password,
		"imap": map[string]any{"host": s.IMAPHost, "port": s.IMAPPort}, "smtp": map[string]any{"host": s.SMTPHost, "port": s.SMTPPort}}
}

// Resolve turns what a person entered into an account, without signing in.
func Resolve(s Setup) (Account, *Preset, error) {
	pr := FindPreset(s.Preset)
	if pr == nil {
		return Account{}, nil, errors.New("Choose your mail provider.")
	}
	if pr.Unsupported {
		return Account{}, pr, errors.New(pr.Help)
	}
	email := strings.ToLower(strings.TrimSpace(s.Email))
	if !ValidEmail(email) {
		return Account{}, pr, errors.New("Enter a valid email address.")
	}
	if strings.TrimSpace(s.Password) == "" {
		return Account{}, pr, errors.New("App password is required.")
	}
	a := Account{Email: email, Username: strings.TrimSpace(s.Username), Password: strings.TrimSpace(s.Password), IMAP: pr.IMAP, SMTP: pr.SMTP, SavesSentMail: pr.SavesSentMail}
	if a.Username == "" {
		a.Username = email
	}
	if pr.Custom {
		var err error
		if a.IMAP, err = ParseServer(s.IMAPHost, s.IMAPPort, "imap"); err != nil {
			return Account{}, pr, err
		}
		if a.SMTP, err = ParseServer(s.SMTPHost, s.SMTPPort, "smtp"); err != nil {
			return Account{}, pr, err
		}
	} else {
		// Providers display app passwords in groups; the spaces are not part of it.
		a.Password = whitespace.ReplaceAllString(s.Password, "")
	}
	return a, pr, nil
}
