package schema

import (
	"time"

	"github.com/NeoLabs-Systems/neolabs-go/storekeep"
)

const day = 24 * time.Hour

// Retention is how long the tables that only record what happened keep their
// rows. Chats, memories, routines, files and accounts are never on this list.
// An operator can change an age with NEOAGENT_KEEP_DAYS_<TABLE> (0 keeps all).
func Retention() []storekeep.Table {
	return []storekeep.Table{
		// The ledger of each run: what a run detail page and a resume read.
		{Table: "agent_run_events", Column: "created_at", Keep: 90 * day},
		// What the model thought is only of interest while a run is recent.
		{Table: "agent_run_thinking", Column: "created_at", Keep: 30 * day},
		{Table: "agent_runtime_checkpoints", Column: "created_at", Keep: 30 * day},
		// Tool steps of finished runs. A step with a screenshot stays, so no
		// file on disk loses its row.
		{Table: "agent_steps", Column: "completed_at", Where: "screenshot_path IS NULL", Keep: 180 * day},
		{Table: "health_sync_runs", Column: "created_at", Keep: 90 * day},
		{Table: "task_webhook_deliveries", Column: "created_at", Where: "completed_at IS NOT NULL", Keep: 90 * day},
		{Table: "device_sync_commands", Column: "created_at", Where: "completed_at IS NOT NULL", Keep: 30 * day},
		// Background commands that ended and were reported.
		{Table: "background_jobs", Column: "finished_at", Where: "status != 'running' AND reported_at IS NOT NULL", Keep: 30 * day},
		// Finished import jobs, except the newest of each source: its cursor is
		// where the next sync starts.
		{Table: "memory_ingestion_jobs", Column: "updated_at", Keep: 60 * day, Where: `completed_at IS NOT NULL AND EXISTS (
			SELECT 1 FROM memory_ingestion_jobs newer
			WHERE newer.user_id = memory_ingestion_jobs.user_id AND newer.agent_id IS memory_ingestion_jobs.agent_id
			  AND newer.source_type = memory_ingestion_jobs.source_type AND newer.provider_key IS memory_ingestion_jobs.provider_key
			  AND newer.connection_id IS memory_ingestion_jobs.connection_id AND newer.started_at > memory_ingestion_jobs.started_at)`},
	}
}
