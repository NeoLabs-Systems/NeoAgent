package mailbox

import "testing"

func TestSenderVerified(t *testing.T) {
	for _, c := range []struct {
		results, from string
		want          bool
	}{
		{"mx.google.com; dkim=pass header.i=@example.com; spf=pass smtp.mailfrom=ada@example.com; dmarc=pass (p=NONE) header.from=example.com", "ada@example.com", true},
		{"mx; spf=pass smtp.mailfrom=bounce@mail.example.com", "ada@example.com", true},
		{"mx; dkim=pass header.d=other.test; spf=pass smtp.mailfrom=x@other.test", "ada@example.com", false},
		{"mx; dmarc=fail header.from=example.com; spf=softfail", "ada@example.com", false},
		{"mx; dmarc=pass", "ada@example.com", true},
		{"mx; none", "ada@example.com", false},
	} {
		if got := senderVerified(c.results, c.from); got != c.want {
			t.Errorf("senderVerified(%q) = %v", c.results, got)
		}
	}
}

func TestParseTrustsOnlyTheTopResult(t *testing.T) {
	raw := "Authentication-Results: mx.example.com; spf=fail smtp.mailfrom=evil.test\r\n" +
		"Authentication-Results: forged; dmarc=pass header.from=example.com\r\n" +
		"From: ada@example.com\r\nSubject: x\r\n\r\nbody\r\n"
	m, err := Parse([]byte(raw))
	if err != nil || (Account{IMAP: Server{Host: "imap.example.com"}}).SenderVerified(m) {
		t.Fatalf("%+v %v", m, err)
	}
}

// A result counts only when the account's own provider added it: on a
// server that adds none, the top header is the sender's.
func TestSenderVerifiedNeedsTheProvidersStamp(t *testing.T) {
	raw := func(authserv string) []byte {
		return []byte("Authentication-Results: " + authserv + "; dmarc=pass header.from=example.com\r\n" +
			"From: ada@example.com\r\nSubject: x\r\n\r\nbody\r\n")
	}
	gmail := Account{IMAP: Server{Host: "imap.gmail.com"}}
	custom := Account{IMAP: Server{Host: "imap.mail.example.org"}}
	for _, c := range []struct {
		account  Account
		authserv string
		want     bool
	}{
		{gmail, "mx.google.com", true},
		{gmail, "mx.evil.test", false},
		{custom, "mx.mail.example.org", true},
		{custom, "mail.example.org", true},
		{custom, "example.org", false},
	} {
		m, err := Parse(raw(c.authserv))
		if err != nil {
			t.Fatal(err)
		}
		if got := c.account.SenderVerified(m); got != c.want {
			t.Errorf("%s via %s = %v", c.account.IMAP.Host, c.authserv, got)
		}
	}
}
