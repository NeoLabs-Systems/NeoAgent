package workspace

import (
	"cmp"
	"fmt"
	"path"
	"regexp"
	"time"
)

// inbox is where files people send are put, and inboxName how long the names
// of them get at most.
const (
	inbox     = "inbox"
	inboxName = 120
)

var unsafeName = regexp.MustCompile(`[^\w.\- ]+`)

// Receive puts a file someone sent into the user's workspace on this server,
// where file tools open it, and answers with its path there.
func (m *Manager) Receive(userKey, name string, content []byte) (string, error) {
	name = unsafeName.ReplaceAllString(name, "_")
	name = cmp.Or(name[max(0, len(name)-inboxName):], "attachment")
	dir, err := m.Root(userKey)
	if err != nil {
		return "", err
	}
	root, err := m.open(userKey)
	if err != nil {
		return "", err
	}
	defer root.Close()
	if err := root.MkdirAll(inbox, 0o700); err != nil {
		return "", confined(err, "path")
	}
	target := path.Join(inbox, fmt.Sprintf("%d_%s", time.Now().UnixMilli(), name))
	return target, confined(writeAtomic(root, dir, target, content), "path")
}
