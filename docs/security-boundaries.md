---
title: Security and permissions
sidebar_label: Security and permissions
description: What NeoAgent is allowed to do, where each capability runs, and the limits to know before connecting accounts.
---

# Security and permissions

**Server-side checks decide what the agent may do; model instructions are not a security boundary.**

NeoAgent reads web pages, email, messages, files, integration and MCP results, and any of it can carry prompt injection.

## 🛂 Tool permissions {#tool-permissions}

Set them under **Settings › Permissions**. Built-in tools outside these categories (reading files, browsing, memory, tasks, messaging) run without a prompt, subject to [run trust](#run-trust).

| Category | Tools | Default |
| --- | --- | --- |
| Shell Commands | `execute_command`, `execute_code`, `process_manage` typing into a process | Ask me |
| File Writes | `write_file`, `edit_file`, `replace_file_range` | Ask me |
| Android Control | `android_shell`, `android_install_apk`, `android_open_intent`, `android_open_app` | Ask me |
| Desktop Control | `desktop_click`, `desktop_type`, `desktop_press_key`, `desktop_drag`, `desktop_launch_app`, `desktop_observe` | Ask me |
| Browser Scripting | `browser_evaluate` | Ask me |
| Credential Use | `credential_fill_browser`, `credential_http_request`, `credential_fill_android`, any command given `credentials` | Ask me |
| Network Write Requests | `http_request` with any method except GET, HEAD or OPTIONS | Ask me |
| Call User | `call_user` | Ask me |
| Chat Moderation | `discord_admin` deleting messages, channels or roles, changing members’ roles, timeouts, kicks and bans | Ask me |
| Skill Changes | `create_skill`, `update_skill`, `delete_skill` | Block |
| External & MCP Tools | Integration tools, MCP tools and any other tool not built into NeoAgent. Until you choose a setting here, tools that only read a connected account run without asking, unless the run has already read something from elsewhere, such as a web page | Ask me |

| Setting | Effect |
| --- | --- |
| Block | The tool never runs |
| Ask me | The run pauses until you decide |
| Allow | The tool runs without asking until you change it |

When a run pauses, the prompt states why and offers four answers:

- **Deny.** The call is blocked and the model is told not to retry.
- **Allow once.** This call only.
- **Allow session.** This tool for the rest of the run.
- **Always allow.** Saves an allow rule for this agent: the command and its subcommand (`git push *`), the file's folder (`src/*`), or the whole tool. You can edit the pattern, or make it hold for every agent, before saving.
- **30-second timeout.** An unanswered prompt blocks the call.

### Approval mode

Each agent has its own mode, switched from the chat header or **Settings › Permissions**.

| Mode | Behaviour |
| --- | --- |
| Manual (default) | The category settings above apply |
| Smart | The agent's fast model (**Settings › Models › Fast model**) runs the calls it is sure are routine and asks you about the rest. It never settles who-is-asking checks, agent restrictions or protected files. Needs a fast model |
| Off | No category prompts and no Block; manager limits, who-is-asking checks, deny rules and protected files remain |

- **Rules.** Allow and deny rules narrow a tool to a shell command or a file path (`*` matches anything). A deny rule wins over everything but manager limits. A chained shell command (`a && b`, `a | b`) is allowed only when every part is, and never when it substitutes another command (`$(…)`).
- **Protected files.** Writing `.env` files, keys (`*.pem`, `id_ed25519`), `~/.ssh`, `~/.aws`, `.git/config` and other credential files, or naming one in a shell command, always asks, in every mode. "Always allow" on such a call lasts only the run.
- **Denial limit.** After three gated calls in a row are refused, the run stops asking and has to ask you how to proceed.
- **Server override.** `NEOAGENT_TOOL_SECURITY_MODE` (`manual`, `smart` or `off`) forces one mode for every agent; `neoagent exec --allow-all-tools` sets `off`.
- **Managers win.** A category a [manager](agents-and-users.md) switched off stays off in every mode.

## 🧭 Run trust {#run-trust}

Server code tracks who each run acts for and what it has read, so a persuaded model cannot argue past these checks.

### Who is asking

| Run started from | Acts for |
| --- | --- |
| The app (group rooms included), CLI, an editor over ACP, voice, wearable, your own tasks, your WhatsApp self-chat, a DM from an approved sender | You |
| A group chat, or a DM let in by an **Anyone** policy | Someone else |
| A GitHub mention thread | The public, limited to a fixed tool list |

- **Runs for someone else** may reply in their chat, search the web and use media sent with the message; anything else asks.
- **Approved people in a group.** A message from a person you approved by name (not by role) skips that question, so your own requests in a group follow your security mode. The run still uses channel memory and the group persona.
- **Slash commands** such as `/memory` and `/tasks` answer only senders who act for you.
- **Channel memory.** Runs for someone else use memory scoped to that chat and never see your core memory.

### What it has read

A run becomes **tainted** once it reads outside content (any tool result except the agent's own bookkeeping, an event-triggered task's payload, a task another agent sent over A2A, news of a background command or of work another agent did, or a group-room turn that reads another agent's reply), and then asks you before it:

| Call | Why |
| --- | --- |
| Messages or emails a recipient you did not name | Injected text could pick where data goes |
| Sends a write request (`POST`, `PUT`, …) to a host you did not name | Same, for webhooks and APIs |
| Puts a credential-shaped string or a server secret in an outbound argument | Credential exfiltration |
| Creates or edits a task, core memory or skill, or adds an MCP server | The injection would outlive the run |

- **Replies stay quiet.** Answers to the originating chat, and notifications to a task's configured target, do not ask.
- **Events stay events.** The text of an event, a command or another agent stays in the conversation, but later runs never count it as something you named.
- **Marked memories.** Memories saved by a tainted run are tagged external-source and cannot silently replace established facts.
- **Shared trust.** Subagents and delegated agents share their parent's trust record.
- **Allow all** skips taint checks but never the who-is-asking checks.

### Content handling

- **Fenced data.** Messages, channel history, voice transcripts and event payloads are wrapped as data; the fence cannot be closed from inside.
- **Invisible characters.** Unicode tag characters, supplementary variation selectors and bidi overrides are stripped from tool arguments and results.
- **No auto-loaded images.** Images in agent replies show as a link chip that opens only on tap.

## 🖥️ Where tools run

| Capability | Runs on |
| --- | --- |
| Browser, desktop, shell, workspace files | Your [cloud computer](devices.md), or **This device** in the desktop app |
| Android | A per-user Android emulator on the NeoAgent server, driven over ADB |
| Integrations | The NeoAgent server, with the stored account credentials |
| Credential broker | The NeoAgent server; secret values never reach the model |

### Cloud computer backends {#cloud-computer-backends}

| `TERMINAL_ENV` | Isolation |
| --- | --- |
| `qemu` (default) | Per-user micro-VM. The guest user has full sudo inside the VM only. |
| `docker` | Per-user container with resource limits and dropped capabilities. Shares the host kernel. |
| `host` | **None.** Every account's agent runs as the server's OS user. Shell and workspace files only. |

- **Guest token.** Each VM or container gets a random token; its guest agent rejects requests without it.
- **Network reach.** Guests can still reach the NeoAgent host over the network (`10.0.2.2` or `host.docker.internal`).
- **Shared web pages.** A page the agent [shares](devices.md#shared-web-pages) is relayed through the guest agent from the port it names, and only while that computer runs. It is served on the server's origin with a `sandbox` content security policy without `allow-same-origin`, so it runs in an opaque origin: it cannot read NeoAgent's cookies, storage or API, and the API refuses its `null` origin. Visitors' cookies and authorization headers never reach the guest, and the guest cannot set cookies, clear site data or set HSTS on the server's origin.

### This device

- **Outbound only.** The desktop app opens an authenticated connection to the server; no listener runs on your machine.
- **Four grants.** Screen, Mouse & keyboard, Workspace files and Commands & apps, each approved separately.
- **Grant options.** **Allow once**, **Always allow** or **Not now**; revoke any grant from the device panel.
- **Workspace files** stay inside the `NeoAgent Workspace` folder. **Commands & apps** reaches anything your OS user can.

## 🔐 Accounts and credentials

- **Read Only accounts.** Set an integration account's access mode to **Read Only** and its write tools are blocked server-side.
- **Credential broker.** Password-manager items fill browser logins, authenticate HTTPS requests, reach a command's environment or are typed into an Android app without the model seeing the values.
- **Bound targets.** Fills need an HTTPS origin saved on the item; requests must match the bound origin, path and method; env bindings reach only the computers they name; Android fills need a bound app in the foreground.
- **Redacted responses.** The broker strips auth headers and redacts the secret from responses. Values given to a computer are scrubbed from the rest of the run's tool results. Every use is audited.
- **Messaging access.** **Who can message** on each channel accepts **Approved only**, **Anyone** or **No one**.
- **Server-side secrets.** OAuth tokens and integration credentials stay on the server, bound to one user and agent.
- **Password prompts.** Changing the email or password, and the 2FA settings, ask for the current password (and a code when 2FA is on). Wrong answers count per account, whatever address they come from: from the 5th in 15 minutes each next try waits longer, the 10th locks these prompts until the oldest leaves the window (`429 LOGIN_LOCKED` with `Retry-After`). Sign-in is counted apart and stays open.

## ⚠️ Known limits

- **Built-in read-only tools run freely** in runs that act for you.
- **Outbound reads are not filtered by destination.** Only credential-shaped data in them is checked.
- **Shell output is not checked** for credentials, except values an env binding gave the run.
- **An env binding trusts the command.** A program that transforms the value (reverses it, sends it elsewhere) gets past redaction; bind only what the computer may hold.
- **An approved DM sender** acts for you, with your memory and tools.
- **Signed-in browser sessions** on the cloud computer are available to the agent.
- **Run trust limits where data goes.** It cannot stop a model being misled inside a task you approved.
- **Multi-user is not a hostile-tenant boundary.** Do not host mutually hostile tenants on one server.

## 🧰 Deployment checklist

- **Dedicated OS account.** Run NeoAgent as an unprivileged user.
- **HTTPS** for any remote access.
- **Keep approvals on** for shell, file writes, desktop and Android until a workflow is understood.
- **Keep integrations Read Only** unless writes are required.
- **Avoid Allow all** for open-ended runs that browse the web or read messages.
- **Avoid `TERMINAL_ENV=host`** unless every account could be trusted with a shell on the server.
- **Back up secrets and data** securely, and test account recovery.

Implementation details are in [Runtime and tool execution](runtime-and-tools.md); report vulnerabilities through [SECURITY.md](https://github.com/NeoLabs-Systems/NeoAgent/blob/main/SECURITY.md).
