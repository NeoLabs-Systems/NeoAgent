package mailbox

import (
	"fmt"
	"strings"

	"github.com/emersion/go-imap/v2"
	"github.com/emersion/go-imap/v2/imapclient"
)

// special are the folders a person names by role.
var special = map[string]imap.MailboxAttr{"trash": imap.MailboxAttrTrash, "archive": imap.MailboxAttrArchive, "junk": imap.MailboxAttrJunk, "sent": imap.MailboxAttrSent}

// IsRole reports whether name is a folder role SpecialFolder knows.
func IsRole(name string) bool {
	_, ok := special[strings.ToLower(name)]
	return ok
}

// SpecialUse is a folder's role attribute, `\Inbox` for the inbox, or nil.
func SpecialUse(m *imap.ListData) any {
	for _, attr := range m.Attrs {
		switch attr {
		case imap.MailboxAttrAll, imap.MailboxAttrArchive, imap.MailboxAttrDrafts, imap.MailboxAttrFlagged,
			imap.MailboxAttrJunk, imap.MailboxAttrSent, imap.MailboxAttrTrash:
			return string(attr)
		}
	}
	if strings.EqualFold(m.Mailbox, "INBOX") {
		return `\Inbox`
	}
	return nil
}

// specialNames find the special folders of servers without SPECIAL-USE, as
// imapflow does from the folder name (a short English and German list).
var specialNames = map[string]imap.MailboxAttr{
	"sent": imap.MailboxAttrSent, "sent items": imap.MailboxAttrSent, "sent messages": imap.MailboxAttrSent, "sent mail": imap.MailboxAttrSent,
	"gesendet": imap.MailboxAttrSent, "gesendete elemente": imap.MailboxAttrSent, "gesendete objekte": imap.MailboxAttrSent,
	"trash": imap.MailboxAttrTrash, "deleted": imap.MailboxAttrTrash, "deleted items": imap.MailboxAttrTrash, "deleted messages": imap.MailboxAttrTrash,
	"bin": imap.MailboxAttrTrash, "papierkorb": imap.MailboxAttrTrash, "gelöschte elemente": imap.MailboxAttrTrash, "gelöschte objekte": imap.MailboxAttrTrash,
	"junk": imap.MailboxAttrJunk, "spam": imap.MailboxAttrJunk, "junk e-mail": imap.MailboxAttrJunk, "junk email": imap.MailboxAttrJunk,
	"drafts": imap.MailboxAttrDrafts, "draft": imap.MailboxAttrDrafts, "entwürfe": imap.MailboxAttrDrafts,
	"archive": imap.MailboxAttrArchive, "archiv": imap.MailboxAttrArchive,
}

// LeafName is a folder's own name, without its parents.
func LeafName(m *imap.ListData) string {
	leaf := m.Mailbox
	if m.Delim != 0 {
		if i := strings.LastIndex(leaf, string(m.Delim)); i >= 0 {
			leaf = leaf[i+1:]
		}
	}
	return leaf
}

// ListFolders lists every folder; without any SPECIAL-USE attribute from the
// server the special folders are recognized by name.
func ListFolders(c *imapclient.Client) ([]*imap.ListData, error) {
	folders, err := c.List("", "*", &imap.ListOptions{ReturnSpecialUse: true}).Collect()
	if err != nil {
		return nil, err
	}
	for _, f := range folders {
		if s, _ := SpecialUse(f).(string); s != "" && s != `\Inbox` {
			return folders, nil
		}
	}
	taken := map[imap.MailboxAttr]bool{}
	for _, f := range folders {
		if attr, ok := specialNames[strings.ToLower(LeafName(f))]; ok && !taken[attr] {
			taken[attr] = true
			f.Attrs = append(f.Attrs, attr)
		}
	}
	return folders, nil
}

// SpecialFolder is the folder with a role: trash, archive, junk or sent.
func SpecialFolder(c *imapclient.Client, name string) (string, error) {
	folders, err := ListFolders(c)
	if err != nil {
		return "", err
	}
	for _, f := range folders {
		if SpecialUse(f) == string(special[name]) {
			return f.Mailbox, nil
		}
	}
	return "", fmt.Errorf("This mailbox has no %s folder.", name)
}
