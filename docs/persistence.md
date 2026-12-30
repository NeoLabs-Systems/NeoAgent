---
title: Persistence and migrations
sidebar_label: Persistence
description: How the Go server opens its databases, verifies an existing schema and applies migrations.
---

# Persistence and migrations

The Go server stores application records in `neoagent.db` and HTTP sessions in a separate `sessions.db`. Files such as artifacts and workspaces are not stored in either database. Back up the whole installation data, not just a database file.

## Database

The server opens both databases in the configured data directory in `cmd/neoagent/serve.go`. It passes the main database handle to the application services and the session database handle to the session store. Use the shared database handle in new services rather than opening the same file again.

## What it stores

| Domain | Main tables |
|---|---|
| Accounts | `users`, `user_settings`, `user_sessions`, `user_two_factor`, `user_webauthn_credentials`, `user_auth_providers` |
| Agents | `agents`, `agent_settings`, `agent_delegations` |
| Conversations | `conversations`, `conversation_messages`, `conversation_history`, `messages` |
| Runs | `agent_runs`, `agent_steps`, `agent_run_events`, `agent_run_thinking`, `agent_model_usage`, `agent_run_controls`, `agent_run_checkpoints`, `agent_outbox`, `agent_delivery_attempts` |
| Files | `artifacts`, `workspace_files` |
| Tasks | `scheduled_tasks`, `task_webhook_secrets`, `task_webhook_deliveries` |
| Connections | `integration_connections`, `integration_oauth_states`, `platform_connections`, `messaging_inbound_jobs`, `mcp_servers` |
| Memory | `memories`, `memory_facts`, `memory_relations`, `memory_entities`, `core_memory`, ingestion and retrieval tables |
| Skills | `skills`, `agent_skill_versions`, `skill_learning_candidates` |
| Security | `tool_policies`, `pending_approvals`, `tool_approval_log`, `approval_session_grants`, `credential_bindings`, `credential_usage_audit`, `access_audit_log` |
| Devices and health | `desktop_companion_devices`, `geofences`, `health_metric_samples`, `health_sync_runs` |

A `conversations` row is one conversation of an agent, on one platform. The app's chats are the rows with platform `web` and their own `id` as `platform_chat_id`; what is said in them is in `conversation_history`. Messages of a messenger are in `messages`, by platform and chat. `title_set` marks a name the first message does not replace, and `read_history_id` is the last message the user has seen. Deleting a chat deletes its row, transcript and questions; its runs keep their log.

`artifacts` are files the server keeps, with the agent, run and computer they are from; rows of the same `series` are shown as one. `workspace_files` only says which files agents changed in a workspace: the computer has the file, and the row goes when the file does.

The embedded baseline and the Go migration steps are the sources of truth for current tables, indexes and full-text search structures.

## Schema changes

On startup, `internal/schema/schema.go` runs `Ensure`:

1. **Empty database:** apply the embedded `internal/schema/baseline.sql` in a transaction. The baseline represents the last supported Node-era layout; `internal/schema/USER_VERSION` is its version, not the newest Go schema version.
2. **Existing database:** `Verify` checks that the stored version is at least the baseline and compares the required tables and columns against a reference built in memory. A missing table or column is reported; the Go server does not rebuild a populated database from scratch.
3. **Compatible database:** apply the remaining ordered migrations in `Steps()` through `dbx.Migrate`. Append new Go migrations there; do not alter a previously released step or bypass it with feature-level DDL.

If an older installation is refused, **keep the original database and a separate backup**. Follow the upgrade path named by the error. Do not delete the file, change `PRAGMA user_version` by hand, or paste the baseline over existing data.

The OpenClaw/Hermes importer (`neoagent migrate`, `internal/agentimport`) imports another agent's data. It is not the SQLite schema migration tool.

## Startup recovery

After opening the database, the agent runtime separately recovers orphaned runs and handles eligible resumptions. Run recovery is not a schema migration. See `internal/agent/resume.go` and [Agent run lifecycle](agent-run-lifecycle.md#pause-stop-and-restart).

## Runtime paths

`internal/config/config.go` resolves installation paths through `runtimecfg.Resolve`. The default home and common locations are shown below; use the configured paths on your installation.

```text
NEOAGENT_HOME (~/.neoagent)
├── .env                    NEOAGENT_ENV_FILE
├── backups/                manual and pre-update backups
├── app/                    signed runtime versions and current.json
├── computer-runtime/       QEMU (downloaded on the first cloud computer start) and the computer profile
├── data/                   NEOAGENT_DATA_DIR
│   ├── neoagent.db, sessions.db
│   ├── logs/, artifacts/
│   ├── computers/          QEMU images and per-user disks
│   └── runtime-containers/ Docker backend state
└── agent-data/             NEOAGENT_AGENT_DATA_DIR
    ├── skills/, workspaces/
    ├── messaging-auth/, integrations/
    └── users/              daily logs and agent-managed API keys
```

## Backups

- **Command.** `neoagent backup` pauses a running service, snapshots SQLite files, copies the configured settings and data, and handles supported computer disks separately. Normal data copying excludes `computers/` and `teach-sessions/`; do not assume that an excluded recording or an external volume was saved. See `internal/manager/backup.go`.
- **One unit.** Back up the database and `agent-data/` together; restoring only one leaves skills, workspaces and files out of sync.
- **Docker volumes.** Per-user `neoagent-home-<user>` volumes of the Docker backend are not part of `neoagent backup`.
- **Sensitive.** Backups contain credentials, session secrets and personal data.

See [Operations](operations.md) for backup and recovery procedures.
