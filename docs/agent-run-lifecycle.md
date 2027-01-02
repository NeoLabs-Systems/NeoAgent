---
title: Agent run lifecycle
sidebar_label: Agent run lifecycle
description: The five stages of a durable agent run, from context resolution to post-run memory consolidation.
---

# Agent run lifecycle

**Every chat message, task, messaging event, voice hand-off and delegation becomes one durable `agent_runs` row driven by the same loop.**

## Entry points

| Caller | Starts the run in | `triggerSource` |
|---|---|---|
| App chat | Socket.IO `agent:run` or `POST /api/agents` | `web` |
| Messaging | `services/messaging/automation.js` | `messaging` |
| Routines | `services/tasks/runtime.js` | `schedule`, `manual` or the trigger type |
| Live voice hand-off | `services/voice/live/task_bridge.js` | `voice_live` |
| `neoagent exec` | `services/agents/headless.js` | `cli` |
| Subagent, delegation | `spawnSubagent()`, `delegateToAgent()` | `agent`, `agent_delegation` |

- **One path.** All callers reach `DurableRunRuntime.run()` in `services/ai/runtime/run_orchestrator.js`.
- **Steering first.** A Socket.IO chat message sent while a run is active in the same chat joins that run instead of starting a new one. `options.conversationId` names the chat; without it the message goes to the chat the user last wrote or spoke in, or a new one. An event the agent asked to be [woken by](automation-architecture.md#execution-and-delivery) does the same.
- **`neoagent exec` on an isolated computer.** The guest workspace is set aside, the directory is copied in (without `node_modules`, `__pycache__` and `.neobench`), changes and deletions are copied back (`.git` is never written back), and the workspace is restored. A file changed on both sides stays as it is on the server, and the run's files are kept on the computer.

## 1. Accept

1. Resolve the agent (`resolveAgentId`) and its AI settings.
2. Apply server usage limits; an explicit BYOK model selection skips them.
3. Insert the `agent_runs` row with `runtime_state = accepted` and take the run lease.
4. Emit `run:start` and a `run.started` event.

A message from the app carries a `messageId` the app made. `agent:run` is acknowledged once the message is stored, or once the app was told why it was refused. After a lost connection the app sends again what was not acknowledged; an id that is already stored is acknowledged and starts nothing.

## 2. Assemble context

These steps run concurrently where possible:

| Input | Source |
|---|---|
| Model | `getProviderForUser()` in `provider_selector.js` and `model_router.js` (explicit choice or Auto) |
| System prompt | `buildSystemPrompt()`: agent identity, core memory, auto-maintained profile |
| Recalled memory | `buildMemoryRecall()`, see [Memory architecture](memory-architecture.md) |
| History | The last `chat_history_window` messages and, once the conversation is longer, its summary with what is still open |
| Runtime status | Connected integrations and capability health, omitted for public runs |
| Tools | Built-in, integration, skill and MCP tools |
| Trust record | `createRunTrust()`: audience and taint for the tool security hook |

- **Bounded tool set.** `selectInitialTools()` activates at most 24 tools: a fixed core plus defaults such as `web_search` and `execute_command`, the tools the last runs of the conversation used, and up to six the agent used in at least three of its last 100 runs from the same source, such as chats or another agent.
- **By meaning.** When the memory system has an embedding provider, up to three more tools closest to the request are added (`tool_retrieval.js`), in any language; the rest of their families only fills places the frequent tools leave free. It is not a model turn, and without a provider a run goes without it. The request is embedded once, for this and for memory recall; after five seconds both go by words instead.
- **Cacheable order.** What stays the same comes first. The current time and the recent-activity timeline follow the tool catalog, so providers can reuse everything before them for the next request.
- **Self-activation.** The model finds the rest with `search_tools` and turns them on with `activate_tools`.

## 3. Run the loop

`runAgentLoop()` in `runtime/agent_loop.js` repeats until the model answers without calling a tool.

1. **Controls.** Honor pending pause, stop or interrupt from `agent_run_controls`.
2. **Hook.** `on_loop_iteration` hooks may stop the run.
3. **Guards.** Check the runaway guards (table below).
4. **Steering.** Apply queued user follow-ups.
5. **Context pressure.** Compact older history with a summary when the window is nearly full.
6. **Model turn.** Request the next turn; on failure or a blank reply, switch to a fallback model.
7. **Tool turn.** Run each call through `before_tool_call`, the repetition guard and the tool, then compact the result.
8. **Task model.** After a tool turn, move to a pinned model for that kind of work (`coding`, `computer_use`, `android_use`, `research`) unless the run had an explicit model.

- **Ordering.** Contiguous read-only calls run in parallel; a state-changing call is a barrier.
- **Live text.** `run:stream` carries the whole text of the turn so far, so an app can join in the middle. Updates go out at most ten times a second, and less often the longer the text is, so an answer costs a device no more than 64 KB a second (`internal/ai/livetext.go`).
- **Follow-ups.** A message sent into a running chat is read at the next turn. A run ends only when none is waiting, and takes none after that; a later one starts its own run.
- **Progress.** Interactive chat runs post a model-written progress line when tool work finished since the last one, never on a timer alone. The narrator sees only that new work and its own previous line, and an empty answer means nothing to say. Each line waits twice as long as the one before (up to 16 times the first gap). Calls report on the line themselves, with gaps that also keep growing; schedules and subagents stay quiet.
- **Ending.** A turn whose only calls send a text reply to the chat a messaging run answers ends the run: that reply is the answer, and a status that is not the end goes through `send_interim_update`. A turn that only asks the user with `ask_user` ends it too: the question is the answer, and the person's reply starts the next run (see [Questions](questions.md)). With `reply_on_success` the model gives its reply in the same turn as its last actions; it is delivered, and the run ends, only if every one of them succeeded and success is all there is to know about them. Otherwise the reply is held back and the model goes on with the results. App, chat, voice and A2A runs have it.
- **Recipients.** `send_message` always names its chat. `to: "owner"` means the owner's own chat on that platform, and only a verified one: the chat a shared-bot link was made from, or the connection's own account where the platform can tell it is the owner's (WhatsApp in self-chat mode). Otherwise the call fails; the last chat someone wrote from is never used, since it may be a group or another person.
- **Waiting.** A shell command gets 3 minutes unless it asks for more. A model stream that sends nothing for 2 minutes, first chunk included, counts as failed, so the next model can take over.

| Runaway guard | Default | Setting |
|---|---|---|
| Tool turns with no new state or evidence | 8 | `max_consecutive_read_only_iterations` |
| Tool turns where every call failed | 5 | `max_consecutive_tool_failures` |
| Model turns | 5,000 (emergency ceiling) | per-call `maxIterations` |
| Identical call already failed twice | blocked | none |
| Deterministic read repeated with nothing changed | suppressed | none |

A guard's job is to end a spinning run; recovery tries to unstick it first. After two failing, repeating, or empty turns the next turn carries a note with the goal, the last actions, and the failures. That adds no model call, happens at most three times in a run, and a healthy run never pays for it. If a guard still fires, the run gets a wrap-up turn to report its status, and fails if the model writes nothing twice.

- **Reasoning.** Private reasoning returned with a tool call goes back to the model on its next turn, so it keeps its train of thought. It stays in memory for the run and is dropped when another model takes over. The readable text a provider returns with it is for the person who opens the run, see [Thinking](#thinking).
- **Task state.** A multi-step run keeps its goal, steps, and notes with `task_ledger`, next to what the harness itself recorded. That record and the files it changed go back in after every compaction.

## 4. Deliver

`commitDelivery()` in `runtime/delivery/delivery_worker.js` is the one commit point for everything a run shows a user: the final answer, `send_message`, interim updates, progress lines, and task results.

1. Reserve a slot in `agent_outbox`, unique per run, recipient, purpose, and slot. The same slot cannot be reserved twice.
2. Suppress the message if the same text already reached this recipient in this run, under any slot.
3. For a final answer, claim `final_delivery_id` on the run with a compare-and-swap; a second claim fails.
4. Transmit on the run's channel and record the attempt in `agent_delivery_attempts`.

A resumed run shares its slots with the run it continues, so a message sent before the restart is not sent again. A reservation left pending by a crash is settled as unknown and never retried.

| Channel | Transmit |
|---|---|
| `web` | Emit `run:complete` once |
| `messaging` | Send the answer unless `send_message` already delivered it |
| `voice_live` | Hand to the live call, or to the chat if the call has ended |

:::note Ambiguous delivery is not retried
A delivery whose outcome is unknown marks the run `failed` instead of sending twice.
:::

## 5. Learn

After delivery, these run in the background and never change the run's outcome:

- **Thread state.** `refreshConversationState()` updates the thread summary, open commitments and questions. The conversation's own later runs read them once it outgrows the history window, and other chats as recent threads.
- **Unfinished work.** A task ledger with steps not done or blockers is kept on the conversation (`conversations.task_ledger_json`), and the next run there starts from it. A routine's wake-ups share one conversation, so a plan spread over many runs stays one plan. The model clears it with `task_ledger` `finished`, or by finishing every step. Sub-agents and delegated runs neither read nor keep it.
- **Starting over.** `/new` (or `/clear`) empties the conversation of the chat it is sent in, and no other: its messages, summary, thread state and unfinished work. The conversation itself stays, so background commands, agent tasks and routines started before still report back to it.
- **Memory.** The same call extracts memory candidates; `consolidateMemoryCandidates()` stores them and invalidates the prompt cache.
- **Skills.** `skillLearningService.enqueueCompletedRun()` queues the run for skill learning.
- **Cleanup.** The lease is released, unfinished subagents are cancelled, and the workspace checkpoint is dropped if the run completed. A failed run keeps its checkpoint.

## Run tree

A sub-agent's run and a delegation to another agent store the run that started them in `agent_runs.parent_run_id`, and all their events carry `parentRunId`. The app shows such a run under its parent, with its status, current step, elapsed time and tokens (`run:usage`, sent after each model turn), in the chat's steps and in the parent's Runs page. Child runs never take over that chat; a delegated task also shows in the chat it has of its own. Stopping a sub-agent there (`POST /api/agents/{runId}/abort` on the child) marks it cancelled, and its parent carries on without it.

## Background work

A chat run that sent the user a progress update moves to the background (`internal/agent/background.go`): the chat is free, and the next message starts a run of its own beside it.

- **Events.** `run:background` tells the move; from then on every event of the run carries `background: true`, so an app that connects later knows it, too. A chat with nothing but background work has the state `background`.
- **In the app.** The run keeps its bubble in the chat, with its steps, elapsed time and **Stop**. A button under the message field lists the background work of all chats, and what finished lately.
- **Adding to it.** A message sent with `steerRunId` (`agent:run`) goes to that run. If it has finished meanwhile, the message is handled like any other.

## Run states

`runtime_state` follows `runtime/run_state_machine.js`; clients see the mapped `status`.

| `runtime_state` | `status` | Meaning |
|---|---|---|
| `accepted` | `running` | Row written, lease held |
| `executing` | `running` (`pausing`, `paused`, `resuming` while paused) | Loop active |
| `delivering` | `running` | Final answer claimed |
| `completed` | `completed` | Delivered |
| `cancelled` | `stopped` or `interrupted` | Stopped by the user, a hook or a shutdown |
| `failed` | `failed` | Error, failed or ambiguous delivery, or no wrap-up reply |

- **First writer wins.** Transitions use a version check, and a terminal state never changes again.
- **Settled together.** Closing a run also closes its running steps and delegations in one transaction.

## Pause, stop and restart

| Action | Effect |
|---|---|
| Pause (`POST /api/agents/:id/pause`) | Aborts the model call, kills tool processes, releases the computer, expires pending approvals, checkpoints |
| Resume (`POST /api/agents/:id/resume`) | Consumes the pause control and continues the parked loop |
| Stop (`POST /api/agents/:id/abort`) | Ends the run as `stopped` |
| User takes the computer | Pauses the agent that holds the control lease |
| Server restart | Marks open runs `interrupted`, then resumes eligible ones |

- **What resumes.** An interrupted run resumes however long the server was down, each once, as a new run told what the cut-off run already did and when it stopped. It is skipped when its conversation went on without it (a later run started there).
- **Chats.** `web` and `messaging` runs start again on the same surface.
- **Scheduled tasks.** A recurring or run-now task run goes back to the task runtime for the same occurrence: same execution instant, same delivery, and not skipped as a late start. A one-time task needs none of this, because it stays until a run of it finishes.
- **Not resumed.** Event-triggered routine runs (their payload is not kept), subagents, delegations, live voice calls and `neoagent exec`.

## Hooks

| Event | Registered by | Can |
|---|---|---|
| `before_tool_call` | `services/security/tool_security_hook.js` | Block a call; fails closed on error |
| `on_loop_iteration` | Nothing in core; open to `globalHooks.register()` | Stop the run before the next turn |

## Live voice

A live model talks while ordinary runs do the work, so a hand-off goes through the same orchestrator, tools, approvals and outbox as a chat message. Everything the owner hears is the live model's own wording: the server only tells it what happened, through the fragments in `prompts/voice/`. Those fragments show what must not be claimed but never what to say, because live models copy example wording.

- **Status.** While a task runs and nobody has spoken for 10, then 20, 40 and 60 seconds, the session asks the live model for one sentence on where things stand, from the run's latest step. This costs no extra run and works while a task sits inside one long tool. The owner speaking restarts the schedule, and an owner who stopped the speech is not talked back into. The client's typing sound fills the time in between.
- **Silence.** A reply the model owed but never gave (a tool result, a task's outcome) is asked for once more. What the owner was waiting for when the line dropped is asked for again on the new connection.
- **The floor.** `live/floor.js` holds everything until the line is free, so nothing cuts into the owner's sentence or the model's answer.

## What a run can do

Every tool call is checked at dispatch, not only when tools are offered to the model. A tool outside the run's catalog is refused, a read-only run cannot change anything, and a tool the run has not turned on yet is turned on and run. Sub-agents are read-only unless started with `write`, only one may write at a time while the parent waits. A sub-agent stops like any run, when done or when its turns stop making progress; turn, token and time budgets apply only when the parent sets them.

A resumed run does not repeat an external action that already succeeded, and it refuses to redo one that was in flight when the process died, because it may have happened.

## What came of a run

Run status says how the loop ended. `metrics.outcome.task_outcome` says what the run can show, from tool receipts alone: `answered`, `actions_done`, `verified` (a test command that exited cleanly reported passes after the last file change), `unverified`, `tests_failing`, `action_failed`, `rolled_back`. Changes nothing could track, including what a writing sub-agent did, count as changes, so they put earlier tests out of date. It does not read the model's text, so it cannot catch a false claim in an answer; the Runs tab shows both side by side. A tool call the model writes out as text never reaches the user.

## Telemetry

Every run writes a ledger of metadata events to `agent_run_events` and a summary to `agent_runs.metrics_json`. The Runs tab reads both, and `GET /api/agents/harness/report` aggregates them.

| Question | Event |
|---|---|
| What was the context made of? | `context.built`, `model.request` |
| Why did it have these tools? | `tools.selected` |
| Why was this memory loaded? | `memory.recall` |
| Where did the time go? | `model.response`, `tool.result`, `delivery.sent` |
| Why did a tool not run? | `tool.suppressed`, `permission.decision` |
| Did a message go out twice? | `delivery.reserved`, `delivery.sent`, `delivery.suppressed` |
| What happened when it got stuck? | `recovery.triggered`, `context.compacted`, `checkpoint.created` |

The Runs tab also spells out what looks wrong in a run, computed from the summary with no model involved (`runtime/events/run_diagnostics.js`): a message that may have arrived, a skipped call that ran anyway, a tool that was not on the first turn, repeated or failed calls, a run that is mostly model time, and tools filling the context.

Full prompts are kept apart in `agent_run_captures`, only for failed runs and runs someone asked to capture, without private reasoning.

### Thinking

The Runs tab shows what the model thought in front of the steps it led to, collapsed to two lines, and live while the run works. It is the text the provider returns: some send all of it, some only a summary, some nothing.

The text is taken off the model stream in `internal/agent/thinking.go` and goes to two places: `agent_run_thinking`, and the `run:thinking` socket event to the owner's apps. The agent loop never gets it from there, so what is saved adds nothing to a prompt, ledger event, log or answer. What a model gets back of its own reasoning during the run is the separate mechanism described under Reasoning above. Encrypted reasoning state is neither shown nor stored.

`GET /api/agents/{runId}/thinking` returns the thoughts of a run to its owner. When there are none, `status` says why:

| `status` | Meaning |
|---|---|
| `none` | The model returned no reasoning |
| `hidden` | It used reasoning tokens, but the provider does not share the text |
| `expired` | Removed by the retention period |
| `not_recorded` | The run is older than this feature |
| `off` | Saving was off when the run started |

Saving is on by default, per agent, because the run already keeps the inputs and results of its steps. **Settings > Behavior > Save the model's thinking** (`save_run_thinking`) turns it off for new runs: nothing is stored or sent live. One model call keeps at most 64 KiB and a run 1 MiB; what is cut is marked. The text is deleted with its run and its account.

| Kept | For how long |
|---|---|
| Ledger events | Metadata only: argument digests and counts, never argument or error text |
| Step inputs and results | While the run can resume, then seven days |
| Prompt captures | Seven days |
| Thinking | 30 days, see [storage upkeep](operations.md#storage-upkeep) |
| Conversations, task notes, artifacts, final answers, outbox | Their own retention, untouched by the above |

All of this stays on the server.
