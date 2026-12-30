package agentsapi

import (
	"github.com/NeoLabs-Systems/neolabs-go/publicerr"

	"github.com/NeoLabs-Systems/neoagent/internal/jsonobj"
)

// redactRun hides a failed run's technical error (and result) from accounts
// that are not admins.
func redactRun(run *jsonobj.Object) {
	if e, _ := run.Get("error"); e == nil || e == "" {
		return
	}
	run.Set("error", publicerr.Generic)
	if run.Has("result") {
		run.Set("result", nil)
	}
}
