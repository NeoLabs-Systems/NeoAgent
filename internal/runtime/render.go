package runtime

import (
	"context"
	"encoding/base64"
	"errors"
	"fmt"
	"net/http"
	"os"
	"time"

	"github.com/NeoLabs-Systems/neoagent/internal/runtime/chromium"
	"github.com/NeoLabs-Systems/neoagent/internal/runtime/guestproto"
)

// ErrNoRenderer means that no computer of the user can draw pages: only cloud
// computers have a browser that belongs to the agent.
var ErrNoRenderer = errors.New("there is no cloud computer to draw it on")

// Render draws a page off screen in the user's cloud computer, whichever
// computer the agent works on. With TERMINAL_ENV=host that is this server.
func (m *Manager) Render(ctx context.Context, key string, req guestproto.RenderRequest) (*guestproto.Rendering, error) {
	switch {
	case m.o.Host != nil:
		return chromium.Render(ctx, chromium.Find(os.Getenv), req)
	case m.backend == nil:
		return nil, ErrNoRenderer
	}
	answer, err := m.backend.RequestGuest(ctx, key, http.MethodPost, guestproto.RenderPath, req, RequestOptions{Timeout: time.Minute, MaxResponseBytes: 96 << 20})
	if err != nil {
		var refused *GuestError
		if errors.As(err, &refused) && refused.Status == http.StatusNotFound {
			return nil, fmt.Errorf("%w: the one there still runs an older version of NeoAgent and can draw after a restart", ErrNoRenderer)
		}
		return nil, err
	}
	content, err := base64.StdEncoding.DecodeString(answer.String("content"))
	if err != nil || len(content) == 0 {
		return nil, errors.New("the computer sent no picture")
	}
	return &guestproto.Rendering{Content: content, Page: answer.String("page")}, nil
}
