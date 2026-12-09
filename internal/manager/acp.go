package manager

import (
	"context"
	"fmt"
	"os"

	"github.com/NeoLabs-Systems/neoagent/internal/acp"
	"github.com/NeoLabs-Systems/neoagent/internal/wiring"
)

// cmdACP lets an editor (Zed and others that speak the Agent Client
// Protocol) start NeoAgent as its agent: the protocol runs on stdin/stdout,
// and the editor asks its user wherever the app would ask for approval.
func (a *App) cmdACP(ctx context.Context, args []string) error {
	var agentSlug string
	for i := 0; i < len(args); i++ {
		switch {
		case args[i] == "--agent" && i+1 < len(args):
			agentSlug = args[i+1]
			i++
		default:
			return fmt.Errorf("Usage: neoagent acp [--agent A]")
		}
	}
	if a.boot == nil {
		return fmt.Errorf("neoagent acp is not available in this build")
	}
	return a.boot(ctx, true, func(ctx context.Context, app *wiring.App) error {
		return app.ServeACP(ctx, os.Stdin, os.Stdout, agentSlug, acp.Info{Name: "neoagent", Title: "NeoAgent", Version: version()})
	})
}
