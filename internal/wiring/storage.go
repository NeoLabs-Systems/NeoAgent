package wiring

import (
	"os"

	"github.com/NeoLabs-Systems/neoagent/internal/config"
	"github.com/NeoLabs-Systems/neoagent/internal/schema"
	"github.com/NeoLabs-Systems/neolabs-go/storekeep"
)

// storagePlan keeps the database and the backups folder from growing without
// bound. A full compaction waits until no run is working.
func (a *App) storagePlan() storekeep.Plan {
	p := storekeep.Plan{DB: a.db.W, Path: a.db.Path, Tables: schema.Retention(), Backups: config.BackupRotation(a.home),
		EnvPrefix: "NEOAGENT", Getenv: os.Getenv, Log: a.log}
	if a.engine != nil {
		p.Quiet = a.engine.Idle
	}
	return p
}
