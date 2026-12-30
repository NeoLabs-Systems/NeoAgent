package messaging

import (
	"context"
	"errors"
	"fmt"
)

// MediaResolver maps the attachment a user or agent named (an owned artifact
// id or URL, or a workspace path) to the real host file a platform may read,
// refusing anything else.
type MediaResolver func(ctx context.Context, userID int64, reference string) (string, error)

// fileRouter is a platform standing in for another one: it sends files only
// when that one can.
type fileRouter interface{ files() FileSender }

// fileSender is how a platform sends files, nil when it cannot.
func fileSender(p Platform) FileSender {
	if r, ok := p.(fileRouter); ok {
		return r.files()
	}
	f, _ := p.(FileSender)
	return f
}

func noFilesError(platform string) error {
	return fmt.Errorf("%s cannot send files, so nothing was sent. Send the text without the attachment and tell the user where the file is, or use a platform that takes files.", platform)
}

// attachment is a file ready to go out and the way its platform sends it.
type attachment struct {
	sender FileSender
	file   string
}

// attach is the one gate between a named attachment and a platform: every send
// passes it before anything goes out, so a platform that takes no files
// refuses the whole message and adapters only ever see the user's own files.
// It is nil when no attachment is named.
func (m *Manager) attach(ctx context.Context, p Platform, platform string, userID int64, reference string) (*attachment, error) {
	if reference == "" {
		return nil, nil
	}
	sender := fileSender(p)
	if sender == nil {
		return nil, noFilesError(platform)
	}
	if m.cfg.ResolveMedia == nil {
		return nil, errors.New("Message attachments are unavailable.")
	}
	file, err := m.cfg.ResolveMedia(ctx, userID, reference)
	if err != nil {
		return nil, err
	}
	return &attachment{sender: sender, file: file}, nil
}

// CheckAttachment reports why an attachment could not go out on the agent's
// platform, for a message that is held and sent later.
func (m *Manager) CheckAttachment(ctx context.Context, userID int64, agentID, platform, reference string) error {
	p, _ := m.agentPlatform(ctx, userID, agentID, platform)
	if p == nil {
		return fmt.Errorf("Platform %s not connected", platform)
	}
	_, err := m.attach(ctx, p, platform, userID, reference)
	return err
}
