---
title: Automation and triggers
sidebar_label: Automation
description: Run the agent unattended on schedules, account events, phone signals, other routines, and signed webhooks.
---

# Automation and triggers

**A routine runs the same agent, tools and permissions as chat, started by a trigger instead of a message.** It reads as one sentence: *when* one of these things happens, *but only while* these conditions hold, *then* the agent does what you wrote.

## 📝 Create a routine

1. Open **Routines** and press **Add Routine**.
2. Enter a name, or use **Get inspired** to fill in a starter routine.
3. Under **When one of these happens**, add the triggers. Any one of them starts the routine; without a trigger it only runs when you start it.
4. Under **But only while**, add [conditions](#conditions) if it should not run every time.
5. Under **Then your agent takes care of it**, describe **What should the agent do?** There are no fixed actions: the agent decides how.
6. Read the sentence below to see what you built. **Check now** shows the next run and how each condition stands, without running anything.
7. Choose **Result Delivery** and the **Assigned Agent**; the routine uses that agent's memory and accounts. Model overrides and loop controls are under **Advanced settings**.
8. Check **Enabled** before saving. Turn it off to keep the routine without running it automatically. Required-field and save errors appear inside the dialog so you can correct them without losing your input.

- **From chat.** Ask the agent for a reminder or a recurring check; it creates the routine with its `create_task` tool, from the same triggers and conditions as the editor, and can test, change and delete it later.
- **Starter ideas.** **Get inspired** fills in ready-made routines such as Morning briefing, Hourly inbox check and Weekly review, and web watches (page change, price drop, new feed posts, status page) that need only an address.
- **Wake me here.** Ask the agent to stay on something ("answer new posts in this forum") and it can create a routine that wakes it in this chat. A new event reaches the run still at work, or starts one here that knows the conversation. **Run Now** gives such a routine an ordinary run.
- **Run Now.** Any routine can be started by hand from its card, whatever its conditions say.

## ⚙️ How triggers fire

- **Code checks, the model runs.** Each trigger tests its condition in server code; a model run starts only when it fires.
- **Polling triggers** query the connected account every 1 to 15 minutes; World News every 30 by default; web watches every 15 and custom integrations every 60 unless set otherwise.
- **Edges, not levels.** A trigger with a condition (a Home Assistant state, a watched value above or below a limit) fires when the condition starts holding, and again only after it stopped holding.
- **Event triggers** (messaging, MCP, phone, wearable, other routines) fire as soon as the event arrives.
- **Baseline first.** Items that existed when the routine was created never fire.
- **No duplicates.** Every event carries a fingerprint, so the same email, row or reading fires once.
- **One run at a time.** A routine that is still running makes new events wait their turn.
- **Several triggers.** A routine has up to 20. Each remembers on its own what it has seen, so changing one does not affect the others.

## 🚦 Conditions {#conditions}

Conditions are checked when a trigger fires. If they do not hold, the routine does not run, the event is over, and the card says what held it back.

| Kind | Holds while | Costs a model call |
| --- | --- | --- |
| **Time and day** | It is a chosen time or weekday, in your timezone; a span may pass midnight | No |
| **State of something** | A Home Assistant entity, a web page or value, or a custom integration is as described at that moment | No |
| **What happened** | A value the trigger brought, such as an email's subject, contains, equals, or lies above or below something | No |
| **In your own words** | A model finds that what you wrote is true | Yes, a small one, only when the other conditions leave the answer open |

- **All or any.** Choose whether all conditions must hold or any one of them. A **group** joins some of them the other way, as in "A and (B or C)"; groups nest three deep, with up to 20 conditions in all.
- **Turn around** makes a condition hold while it does not apply.
- **Only its own trigger.** A condition on a value that only one trigger brings does not hold back the others. A schedule brings nothing, so such conditions are skipped there.
- **Not readable.** If a state cannot be read, the routine does not run. An event or a one-time run waits up to 15 minutes for it.
- **No model available.** A condition in your own words is then left to the run itself.

## 🗂️ Trigger types {#trigger-types}

The picker shows the triggers whose app is connected. The server lists them, so new ones, also those of custom integrations, appear by themselves.

| Group | Type ID | Fires when | Needs |
| --- | --- | --- | --- |
| **On demand and time** | `manual` | You press **Run Now** | Nothing |
| | `schedule` | A cron slot or a one-time date arrives | Nothing |
| | `webhook` | A signed request reaches the routine's [webhook URL](#webhooks) | Nothing (API only, not in the picker) |
| **Email** | `gmail_message_received` | A new Gmail message matches an optional search query or unread filter | Google Workspace |
| | `outlook_email_received` | A new Outlook email matches an optional folder, search or unread filter | Microsoft 365 |
| **Messaging** | `slack_message_received` | A message lands in a Slack channel, optionally from one sender | Slack integration |
| | `teams_message_received` | A message lands in a Teams chat, optionally from one sender | Microsoft 365 |
| | `whatsapp_personal_message_received` | A message arrives in a chosen personal WhatsApp chat | Personal WhatsApp integration |
| | `messaging_member_joined` | Someone joins a Discord server, Telegram or WhatsApp group, Slack channel or Matrix room | That messaging channel |
| | `messaging_member_left` | Someone leaves one of those spaces | That messaging channel |
| | `messaging_reaction_added` | An allowed person reacts in a private Discord, Telegram or WhatsApp chat | That messaging channel |
| | `messaging_platform_disconnected` | A channel stops and needs you, for example after a logout | Any messaging channel |
| **Calendar** | `google_calendar_event_starting` | A timed event is N minutes away (default 10; all-day events skipped) | Google Workspace |
| | `google_calendar_event_created` | A new event appears, optionally only invites organized by others | Google Workspace |
| | `outlook_calendar_event_starting` | A timed Outlook event is N minutes away | Microsoft 365 |
| | `nextcloud_calendar_event_starting` | An event in a chosen Nextcloud calendar is N minutes away | Nextcloud |
| **Files and documents** | `google_drive_file_added` | A file appears in a Drive folder, or anywhere in Drive | Google Workspace |
| | `google_sheets_row_added` | A row is added to a range such as `Sheet1!A:E` | Google Workspace |
| | `onedrive_file_added` | A file appears in a OneDrive folder | Microsoft 365 |
| | `nextcloud_file_added` | A file appears in a Nextcloud folder | Nextcloud |
| | `nextcloud_share_received` | Someone shares a file with you | Nextcloud |
| | `notion_database_item_added` | An item is added to a Notion database | Notion |
| | `notion_database_item_updated` | An item in a Notion database changes | Notion |
| | `trello_card_entered_list` | A card is created in or moved into a list | Trello |
| | `figma_comment_added` | Someone comments on a Figma file | Figma |
| **Developer** | `github_issue_opened` | An issue opens, filtered by author, assignee, labels or text | GitHub |
| | `github_pr_opened` | A pull request opens, filtered by author or text | GitHub |
| | `github_workflow_run_failed` | A GitHub Actions run fails, optionally for one workflow or branch | GitHub |
| | `github_commit_pushed` | A commit lands on a branch (the default branch if empty) | GitHub |
| | `mcp_server_disconnected` | One MCP server, or any, fails | An MCP server |
| **Home, media and memory** | `home_assistant_state_changed` | An entity changes, or starts matching a target state or numeric range | Home Assistant |
| | `spotify_track_changed` | A different track starts playing | Spotify |
| | `neorecall_memory_created` | NeoRecall saves a memory, filtered by type, topic or text | NeoRecall |
| | `neorecall_daily_summary_created` | NeoRecall finishes a daily summary | NeoRecall |
| | `neorecall_conversation_recorded` | NeoRecall records a conversation | NeoRecall |
| **Weather and news** | `weather_event` | The forecast shows rain or snow starting, strong wind, or a temperature threshold | Weather (Open-Meteo, no key) |
| | `world_news` | New headlines match your keywords or category; the run decides if they matter | World News (GNews API key) |
| **Web** | `web_watch` | A public page's text changes or starts containing a text, a JSON value changes, crosses a limit or equals a value, or an RSS/Atom feed has new items (one run for all of them) | Nothing; private addresses are refused |
| **Custom** | `custom_integration` | A trigger of a custom integration finds new items, or its value changes or starts to meet a [condition](custom-integrations.md#conditions) | [Custom integration](custom-integrations.md) |
| **Devices and places** | `android_notification_received` | A notification arrives on your phone, optionally from one app package | Android app, **Notification triggers** on |
| | `geofence_event` | Your phone enters or leaves a place (radius 50 m to 50 km, default 200 m) | Android app, **Location triggers** on |
| | `health_metric_recorded` | A phone health sync contains a matching metric, optionally above or below a value | Android app with Health Connect |
| | `wearable_connection_changed` | The wearable connects or disconnects | ESP32-S3 wearable |
| **Routines** | `task_run_finished` | Another routine finishes with any outcome, success or failure | Another routine |

:::note Chained routines
`task_run_finished` chains stop after three linked runs, so routines that trigger each other cannot loop forever.
:::

## ✅ Result checks {#result-checks}

Checks are tests in server code that every run must pass before its result is delivered. A run that fails one is retried once with the reason; if the retry fails too, the reason is reported like any failed run. Add them under **Advanced settings** in the routine editor, or ask the agent (`checks` on `create_task` and `update_task`).

| Check | Passes when |
| --- | --- |
| `delivers` | The run sends a result; staying silent with `[NO RESPONSE]` fails |
| `result_text` | What is sent contains a text (`contains`, case ignored) or matches `pattern`; with `absent`, it must not. A silent run passes, so pair it with `delivers` to forbid silence |
| `tool_succeeded` | The run called `tool` without an error at least `minCount` times, read from the run's own record |
| `url_ok` | After the run, `url` answers with `status` (any 2xx by default), optionally containing a text |

Every routine also has the built-in check that a run answered at all. A routine takes up to 8 checks.

## ⏰ Schedules

- **Presets.** Every 15 minutes, Every 30 minutes, Hourly, Daily, Weekdays, Weekly, Monthly, or Custom cron.
- **Once.** Choose **Once** and set **Run At**.
- **Cron.** Five fields, `minute hour day-of-month month day-of-week`. Seconds are not supported.
- **Your time zone.** Cron slots and dates without an offset use the account **Time zone** under **Settings › General**.
- **Finish at the scheduled time.** Starts early by the routine's measured average run time, so the result lands on time.
- **Missed slots are skipped.** A recurring run that cannot start within 90 seconds of its slot waits for the next one. A run no AI model could carry is the exception, described under **Failures reach you**.

| Expression | Runs |
| --- | --- |
| `0 9 * * *` | Every day at 09:00 |
| `0 9 * * 1-5` | Weekdays at 09:00 |
| `0 8 * * 1` | Mondays at 08:00 |
| `*/30 * * * *` | Every 30 minutes |

## 📬 Delivery

A run's final answer is what it delivers. When there is nothing worth sending, the agent answers exactly `[NO RESPONSE]` and nothing goes out.

- **One path.** The agent does not send the result itself; a `send_message` it does send counts as the delivery, and nothing is sent twice.
- **Destination.** **Result Delivery** sets the channel; **Use default channel** picks the chat you last used with this agent. The agent can set it too (`deliver_to` on `create_task` and `update_task`): this chat, a chat it can reach, or back to the default.
- **Quiet by default.** Built-in rules report only what changed and skip empty results. Your instructions override them.
- **Failures reach you.** After one automatic retry, a failed run sends a short notice in your app language; the run history has the reason.
- **Outages wait for a model.** When no AI model can run a routine (providers down, rate limited or out of quota), the run is held instead of failed. You get one notice for all routines that are waiting. A held run catches up 20 minutes, 1 hour and 3 hours later, until one attempt works, and stops once the next scheduled run would come first.
- **Delivery needs a channel.** Connect a [messaging channel](integrations.md#messaging-channels); a run can succeed while its delivery fails.

## ✍️ Write instructions that run alone

- **Self-contained.** The run sees no chat history. Name the account, chat, repository or folder.
- **Say when to stay quiet.** For example: "Do not send anything when no reply is needed."
- **Prefer structured tools.** Integrations and MCP are easier to restrict and debug than browser automation.

```text
Search unread Gmail received since the previous run. Summarize messages that
need a reply and send the summary to my Telegram chat. Do not send anything
when no reply is needed.
```

## 🔗 Webhooks {#webhooks}

The `webhook` trigger is API-only: create the routine by asking the agent, or with `POST /api/tasks`.

1. Get the signing secret while signed in: `POST /api/task-webhooks/<taskId>/rotate`. It is shown once.
2. Send each event to `POST /api/task-webhooks/<taskId>/deliver` with the headers below.
3. Check recent deliveries with `GET /api/task-webhooks/<taskId>/deliveries`.

| Header | Value |
| --- | --- |
| `X-NeoAgent-Timestamp` | Unix time in milliseconds, within 5 minutes of the server clock |
| `X-NeoAgent-Request-Id` | Unique per request; a reused ID is rejected |
| `X-NeoAgent-Signature` | `sha256=` plus the hex HMAC-SHA256 of `<timestamp>.<raw body>`, keyed with the secret |

```bash
TS=$(date +%s000)
BODY='{"event":"deploy_finished"}'
SIG=$(printf '%s.%s' "$TS" "$BODY" | openssl dgst -sha256 -hmac "$SECRET" -hex | sed 's/^.* //')
curl -X POST "$PUBLIC_URL/api/task-webhooks/$TASK_ID/deliver" \
  -H 'Content-Type: application/json' \
  -H "X-NeoAgent-Timestamp: $TS" \
  -H "X-NeoAgent-Request-Id: $(uuidgen)" \
  -H "X-NeoAgent-Signature: sha256=$SIG" \
  -d "$BODY"
```

- **Size limit.** Bodies up to 256 KiB.
- **Untrusted payload.** The body reaches the run as fenced data, never as instructions.

## 📊 Runs and pausing

- **Runs.** Every execution appears in **Runs** with its trigger, steps, tool calls, final response and errors.
- **Pause routine loop.** The switch under **Loop execution** skips the routine before it calls the model.
- **No run caps.** Routines have no daily run or token limit; pause or disable a routine to stop it.
- **API flag.** `loopPaused: true` in the routine config is the same switch; legacy `loopBudget.paused` still works.

## 🔒 Safety

- **Start read-only.** Connect integration accounts as **Read Only** until a routine must write.
- **Keep approvals on.** Leave shell, file write, Android and desktop categories on approval for unattended work.
- **Approvals reach you in your chat.** A routine asks in the app and in your private chat with the agent, and waits 5 minutes. Without such a chat it asks only in the app, for 30 seconds; an unanswered request blocks the call.
- **No secrets in instructions.** Use the [credential broker](security-boundaries.md) instead.
- **Restrict senders.** Messaging allowlists decide who can start runs.
- **Treat trigger content as untrusted.** Emails, pages, messages and webhook bodies can carry prompt injection.

## 📦 Share a setup {#share-a-setup}

**Tools › Add › Export my setup** saves a plugin zip with the current agent's routines and your own skills. Upload it on any NeoAgent with **Tools › Add › Upload skill library** to install it.

- **No accounts travel.** Routines leave their connected account, delivery chat and run history behind; private check-ins are not exported.
- **Accounts are found again.** A routine whose trigger needs an account uses the agent's first connected account of that app, or is listed as needing one.
- **Off until you look.** Imported routines arrive switched off; the review lists each one with what will happen to it.
- **One package.** The import is an ordinary hub package: removing it removes its routines and skills, and importing a newer export replaces it.
