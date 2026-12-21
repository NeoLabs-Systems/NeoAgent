package wiring

import (
	"context"
	"strconv"

	"github.com/NeoLabs-Systems/neoagent/internal/agent"
	"github.com/NeoLabs-Systems/neoagent/internal/ai/handlers"
	"github.com/NeoLabs-Systems/neoagent/internal/runtime"
)

// jobComputers are the user's computers as the engine's background job
// watcher sees them.
type jobComputers struct{ m *runtime.Manager }

func (c jobComputers) Target(userID int64, deviceTarget string) string {
	t, err := c.m.ResolveTarget(userKey(userID), deviceTarget)
	if err != nil {
		return deviceTarget
	}
	return t.String()
}

func (c jobComputers) State(userID int64, deviceTarget string) string {
	return c.m.ComputerState(userKey(userID), deviceTarget)
}

func (c jobComputers) Process(ctx context.Context, userID int64, deviceTarget string, req map[string]any) (map[string]any, error) {
	return guestMap(c.m.Process(ctx, userKey(userID), deviceTarget, req))
}

// keepJobComputersAwake keeps a cloud computer that runs a background job on
// through idle time.
func keepJobComputersAwake(m *runtime.Manager, e *agent.Engine) {
	m.SetKeepAwake(func(key string) bool {
		userID, err := strconv.ParseInt(key, 10, 64)
		return err == nil && e.KeepsComputerAwake(userID, runtime.ProviderCloud)
	})
}

// BackgroundJobStarted implements handlers.BackgroundJobs.
func (h handlerEngine) BackgroundJobStarted(ctx context.Context, run *handlers.Run, processID, command string) {
	if e := h.link.get(); e != nil {
		e.RecordBackgroundJob(ctx, run.RunID, run.DeviceTarget, processID, command)
	}
}
