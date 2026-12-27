---
title: Agents, automation, and triggers
sidebar_label: Automation architecture
description: How agents, tasks, and runs share scope, and how the trigger registry schedules execution.
---

# Agents, automation, and triggers

**A task stores a prompt, its triggers and conditions, and a delivery target; when a trigger fires and the conditions hold, the task's agent runs like it would for a chat message.** The app and the user docs call tasks **Routines**; the API, database and tools keep the `task` name.

## Agents

| Concept | Implementation |
|---|---|
| Main agent | `internal/agentscope/agentscope.go` keeps one `main` agent per user |
| Agent scope | `agent_id` on settings, conversations, memory, runs, connections, MCP servers and tasks |
| Agent tasks | `internal/agent/agenttasks.go` runs durable work between agents; rows in `agent_delegations`, messages in `agent_task_messages` |
| Agent creation | `create_agent` enters through `internal/ai/handlers/agents.go`; gated by the `agent_creation` tool policy |
| Agent restrictions | `agents.tool_restrictions_json`, enforced in the Go policy gate |
| Subagents | The subagent handler starts a child run of the same agent; cancelled when the parent ends |

- **Delegation rule.** The source needs `can_delegate`; the target must allow `can_be_delegated_to`.
- **Target list.** An empty `delegate_targets_json` allows every eligible agent.
- **Task lifecycle.** `pending → working → (waiting →) completed | failed | cancelled`. The owner works in its own run (`trigger_source = 'agent_delegation'`); the asking run is never blocked.
- **Hearing back.** A still-running requester gets a steering note. Otherwise a parent task resumes, or a new run starts on the requester's surface from its resume envelope. `report_pending` makes each update arrive once.
- **Restart.** `Engine.ResumeAgentTasks` requeues `working` tasks and delivers pending reports at boot.
- **Bounds.** `internal/agent/agenttasks_store.go` and `internal/agent/agenttasks.go`: depth 2, 3 tasks per run, 20 open per account, 20 messages and 6 runs per task; 2 task runs at a time per account; no handing back to an agent already on the chain.
- **Trust.** Subagents share the parent run's trust record; an agent task shares it while the asking run is alive and otherwise starts untrusted.
- **Permissions.** A task carries its requesters' restrictions; a created agent gets its creator's restrictions plus any it asked for.

## Task record

Tasks live in `scheduled_tasks` and are managed by `tasks.Runtime` (`internal/tasks/runtime.go`).

| Column | Holds |
|---|---|
| `agent_id` | The agent that runs the task |
| `conditions_json` | The tree of conditions, or null |
| `last_skip_json` | When and why the conditions last held it back |
| `task_config` | `prompt`, notify target (`notifyPlatform`, `notifyTo`), `model`, `loopBudget` |

Its triggers are rows of `task_triggers`, up to 20 and in order; one without any is started by hand only.

| Column | Holds |
|---|---|
| `type`, `config` | Adapter type and its validated config; a schedule keeps its cron expression or time here |
| `fingerprint` | The trigger's own checkpoint: the last event handled, or what it has seen |
| `last_triggered_at` | When it last fired |

A save names its triggers as a list (`triggers`; an entry's `id` keeps its checkpoint) or as changes (`addTriggers`, `removeTriggers`). What a save leaves out stays. The single `triggerType` and `triggerConfig` of older clients stand for the first trigger.

## Blocks

Neither the app nor the agent knows any trigger itself. `Runtime.Blocks` (`internal/tasks/blocks.go`) lists what a routine can be put together from: every trigger with its settings, accounts and the values its events bring, and the kinds of conditions.

| Reader | How |
|---|---|
| App | `GET /api/tasks/blocks?lang=` builds the picker, the settings and the sentence (`flutter_app/lib/features/tasks/`) |
| Agent | The `list_task_blocks` tool, with a config hint instead of labels |

`POST /api/tasks/preview` and the agent's `test_task` check a routine without storing or running it: its next run and how each condition stands.

**To add a trigger**, register its adapter, describe it in `internal/tasks/blocks/blocks.json` and add its texts to every file in `blocks/texts/`; a test fails while one is missing. The app needs a change only for an icon it does not have yet. Triggers of custom integrations join by themselves.

## Conditions

`internal/tasks/conditions.go` stores conditions as a tree: a group `{ match: "all" | "any", items: [...] }` holds conditions `{ kind, not?, ... }` and further groups, three deep and 20 in all. Every kind is one entry in `conditionKinds`, as every trigger is one adapter.

| Kind | Reads |
|---|---|
| `time` | The clock in the owner's timezone |
| `event` | A path in the trigger's payload; neutral for triggers that do not bring it |
| `state` | A trigger with a `State` (`home_assistant_state_changed`, `web_watch`, `custom_integration`), read at that moment |
| `ai` | The small model, through `Config.Judge`; asked last, and only while the others leave the answer open |

- **Held back.** The event counts as handled, and `last_skip_json` says which conditions did not hold.
- **Unreadable.** A state that cannot be read holds the run back too; an event or a one-time run is tried again for 15 minutes.
- **No verdict from the model.** The condition goes into the run's prompt, so an outage does not swallow events.
- **Not asked.** **Run Now** and resumed or caught-up runs skip the conditions.

## Trigger adapters

`internal/tasks/adapters.go` defines each adapter’s type, label, configuration hint, validation and summary functions, and optional polling or event behavior. Core, event and polling adapters live in the same package.

| Group | Types | Fires by |
|---|---|---|
| Core | `schedule`, `manual`, `webhook` | Cron or one-time poller, Run button, signed HTTP |
| Email and chat | `gmail_message_received`, `outlook_email_received`, `slack_message_received`, `teams_message_received`, `whatsapp_personal_message_received` | Poll; WhatsApp also by event |
| Messaging platforms | `messaging_member_joined`, `messaging_member_left`, `messaging_reaction_added`, `messaging_platform_disconnected` | Event |
| Calendars | `google_calendar_event_starting`, `google_calendar_event_created`, `outlook_calendar_event_starting`, `nextcloud_calendar_event_starting` | Poll |
| Files and documents | `google_drive_file_added`, `google_sheets_row_added`, `onedrive_file_added`, `nextcloud_file_added`, `nextcloud_share_received`, `notion_database_item_added`, `notion_database_item_updated`, `trello_card_entered_list`, `figma_comment_added` | Poll |
| Developer | `github_issue_opened`, `github_pr_opened`, `github_workflow_run_failed`, `github_commit_pushed`, `mcp_server_disconnected` | Poll; MCP by event |
| Home, media, memory | `home_assistant_state_changed`, `spotify_track_changed`, `neorecall_memory_created`, `neorecall_daily_summary_created`, `neorecall_conversation_recorded` | Poll |
| World | `weather_event`, `world_news` | Poll |
| Web | `web_watch` | Poll through `tasks.Web` (the `http_request` requester), no account |
| Custom | `custom_integration` | Poll through the account's own integration; the checkpoint is the ids already seen, or with a condition on a single value whether it was met |
| Devices and tasks | `android_notification_received`, `geofence_event`, `health_metric_recorded`, `wearable_connection_changed`, `task_run_finished` | Event |

## Firing paths

| Path | Module | How |
|---|---|---|
| Recurring schedule | `internal/tasks/runtime.go` | One scheduled Go cron job per schedule trigger, in the user's timezone |
| One-time schedule | `internal/tasks/runtime.go` | Minute poller; the trigger is removed after it runs, and the task with it when it has no other |
| Finish on time | `internal/tasks/runtime.go` | `finishOnTime` tasks start early by their average run time (last 10 runs, at most 1 hour) |
| Polled trigger | `internal/tasks/poll.go` | Minute tick; the adapter polls its source and compares results with the stored checkpoint |
| Event trigger | `internal/tasks/events.go` | Listens on `runtime`, `messaging`, `mcp`, `wearable` and `whatsapp_personal` emitters |
| Device events | `internal/triggers/triggers.go` | `POST /api/triggers/notification` and `/api/triggers/geofence` publish runtime events |
| Webhook | `internal/taskwebhooks/taskwebhooks.go` | `POST /api/task-webhooks/:taskId/deliver` |

- **De-duplication.** `Runtime.fireTaskFromTrigger` ignores a fingerprint equal to the trigger's stored one and stores it after a successful run.
- **Event queue.** Events for one task wait for the previous run, so two at once both run.
- **Chains.** `task_run_finished` stops after a chain depth of 3.

## Webhook authentication

| Header | Value |
|---|---|
| `X-NeoAgent-Timestamp` | Milliseconds since epoch, within 5 minutes of server time |
| `X-NeoAgent-Request-Id` | Unique per delivery; a reused ID is rejected with `409` |
| `X-NeoAgent-Signature` | `sha256=` + hex HMAC-SHA256 of `<timestamp>.<raw body>` with the task secret |

- **Secret.** Stored encrypted in `task_webhook_secrets`; rotate with `POST /api/task-webhooks/:taskId/rotate`.
- **Limit.** Payloads above 256 KiB are refused.
- **Log.** Each delivery is recorded in `task_webhook_deliveries`.

## Execution and delivery

1. **Gate.** A task already running is skipped (`already_running_or_queued`); a recurring run starting over 90 seconds late is skipped (`stale_start_delay`), and so is one whose conditions do not hold (`conditions_not_met`, `condition_unreadable`).
2. **Prompt.** The task prompt is combined with the trigger payload, fenced as untrusted data.
3. **Run.** The agent runs in the task's own conversation with `triggerSource` set to the trigger type.
4. **Decide.** The final answer is the result. Exactly `[NO RESPONSE]` means nothing is sent; a `send_message` the run made already counts as the delivery.
5. **Deliver.** The runtime sends the final answer, or a staged message, to the notify target.
6. **Retry.** A failed run retries once with the error attached; rate-limit errors skip the run instead.
7. **Publish.** A `task_run_finished` event lets other tasks react.

- **Waking a conversation.** A routine the agent created with `wake_here` stops after the gate: `Runtime.wake` hands the event to `Engine.Wake` (`internal/agent/wakes.go`) instead of starting a run of its own. The event becomes a note in the run that created the routine, or in the run now at work in that conversation, or else starts a run there. `scheduled_tasks.wakes_json` holds where that is. A run it reaches counts as having read outside text. If the hand-over fails, a polled trigger fires again on the next poll.
- **Default target.** Without a configured target, the agent's last messaging chat (`last_platform`, `last_chat_id`) is used.
- **Delivery failure.** A failed send fails the task (`TASK_DELIVERY_FAILED`) without re-running the agent.

See [Automation](automation.md) for the user-facing guide.
