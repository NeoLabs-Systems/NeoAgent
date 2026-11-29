# Analytics

NeoAgent reports anonymous, coarse product statistics to NeoAnalytics (`data.neo.eu.com`), the statistics service NeoLabs runs for its own apps. They tell us which features are used, how often agent runs succeed and which platforms NeoAgent runs on. There is no public dashboard; only the NeoLabs team sees the numbers.

Reporting is on by default and easy to turn off (see [Turning it off](#turning-it-off)).

## The complete list

[`neoanalytics.yaml`](../neoanalytics.yaml) in the repository root is the complete list of what NeoAgent can report: every event, every property and every value each property may take. The server drops anything that is not declared there before it leaves the machine, and NeoAnalytics rejects it again on arrival. Every value is a fixed word, a yes/no or a coarse range such as `10-25`. Never a prompt, a message, a task, a tool argument or result, a file name, an id, an email address, a phone number, a hostname or a model name someone typed.

## The installation id

Reports carry a random installation id, so NeoAnalytics can tell one server from another. It is generated on first start, stored in `telemetry.json` in the data directory, and not tied to any account, email address or IP address.

An admin can see the id, the last report that was sent and anything the manifest dropped:

```sh
curl -b cookies.txt https://agent.example.com/api/admin/telemetry
```

`POST /api/admin/telemetry` replaces the id with a new random one; NeoAnalytics then counts the server as a new installation. Both routes need an admin session.

## What is sent

The server sends counters every ten minutes and snapshots every hour, in one request to NeoAnalytics.

Every NeoLabs app reports the same built-in events:

- **Host**: operating system, CPU architecture, and coarse ranges for CPU cores, RAM, memory in use and the server process's memory. Never a hostname or an address.
- **Installation**: the first start and each update, with the version and release channel.
- **API requests**: requests to the API, counted by feature group (for example `memory`, `tasks`, `skills`; the list is `features` in `neoanalytics.yaml`), read or write, broad outcome (ok, client error, server error) and client (web, app or API). Paths, ids and request contents are never recorded.
- **Page views, load time, client errors and active minutes** of the landing page and the web app. Counts only: no URLs, error messages or texts.

NeoAgent adds its own events:

- **Agent runs**: one per finished run, by what started it (chat, messaging, voice, schedule, webhook, another agent, ...) and how it ended (completed, failed, stopped, interrupted), with a duration range.
- **Run failures**: why a run failed, as a fixed class (no model available, model error, timeout, usage limit reached, delivery failed, other). Never the error text.
- **Tool calls**: by the group of the tool in NeoAgent's built-in tool list (files, shell, browser, memory, ...) and whether it worked. Integration tools count as `integration`, MCP tools as `mcp`, everything else as `custom`.
- **Model calls**: by the built-in AI provider (OpenAI, Anthropic, Google, OpenRouter, NeoRouter, Ollama, ...; anything else is `custom`) and how the call ended. Never the model name.
- **Voice calls**: live voice calls opened, by app or wearable, built-in live provider, whether a person or the agent started them, and whether they connected.
- **Messaging runs**: runs that answered a chat message, by built-in platform (Telegram, WhatsApp, Discord, ...).
- **Setup size**: hourly ranges of the number of accounts, agents, enabled skills, memories, enabled scheduled tasks and enabled MCP servers.
- **Messaging connected**: hourly, how many messaging platforms are connected and whether Telegram, WhatsApp, Discord, Slack or another platform is among them.
- **Onboarding**: the first steps of an installation, each sent once: admin created, first working model call, first completed run, first schedule, first messaging connection, first voice call.

## Browsers only talk to your server

The landing page and the web app load a small script from your own server (`/_neolabs/telemetry.js`) and send their counts to your own server (`/_neolabs/telemetry`). The server checks them against the manifest and forwards them with its own report. Browsers never contact NeoAnalytics, so NeoLabs never sees a visitor's address. The script sets no cookies and stops entirely when the browser sends Do Not Track or Global Privacy Control. The mobile and desktop apps only mark their API requests as coming from the app.

## Turning it off

Set `ANALYTICS_ENABLED=false` in the server's `.env` and restart the server. With Docker Compose, set it in the Compose project's `.env` and recreate the container. The server then sends nothing, the browser script is no longer served or added to pages, and `GET /api/admin/telemetry` reports `"enabled": false`.
