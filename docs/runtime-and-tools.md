---
title: Runtime and tool execution
sidebar_label: Runtime and tools
description: One Computer provider contract, the QEMU guest, control leases, ADB, and the pre-dispatch security hook.
---

# Runtime and tool execution

**Browser, desktop, shell and file tools run on one computer per user, and every tool call passes the security hook before it is dispatched.**

## Computer providers

`RuntimeManager` (`services/runtime/manager.js`) resolves one provider per user and routes every computer tool to it.

| Provider | Backend | Runs on |
|---|---|---|
| `cloud`, `TERMINAL_ENV=qemu` | `LocalVmExecutionBackend` + `QemuVMManager` | Per-user Debian VM |
| `cloud`, `TERMINAL_ENV=docker` | `LocalVmExecutionBackend` + `DockerVMManager` | Container `neoagent-guest-<user>`, home volume `neoagent-home-<user>` |
| `cloud`, `TERMINAL_ENV=host` | `LocalComputerBackend` + `HostCompanionRegistrar` | The server's own OS session |
| `local` | `LocalComputerBackend` + `DesktopCompanionRegistry` | A signed-in desktop app |
| `sandbox` | `SandboxBackend` | A cloud sandbox of the user's NeoRouter; shell and files only |

- **One factory.** `services/runtime/backend_factory.js` turns `TERMINAL_ENV` into a backend for both the server and the CLI.
- **Selection.** The user's choice is stored as `computer_provider` in `user_settings`; a run can target `cloud`, `sandbox` or `local` with `deviceTarget`.
- **No silent fallback.** A missing provider returns an error; switching is refused while an agent or Teach Mode holds control.
- **Browser.** The browser runs inside the computer; the host browser controller is disabled.

## Cloud computer on QEMU

| Part | Detail |
|---|---|
| QEMU | Downloaded on the first start when missing; see [Runtime packaging](runtime-packaging.md#computer-runtime-on-demand). While a failed download of QEMU or the image is under 10 minutes old, agents are offered only the workspace file tools and told why, unless another computer of the user's runs commands |
| Base image | Digest-verified Debian 13 cloud image in `data/computers/images/` |
| System disk | `system.qcow2` overlay on the base image; kept as `system.previous.qcow2` when the image revision changes |
| Data disk | Sparse `data.qcow2` mounted at `/home/neo`; the agent works in `/home/neo/workspace` |
| Guest agent | `server/guest_agent.js` on port 8421, authenticated with the per-instance `guest-token` |
| Display and control | VNC and QMP on UNIX sockets in the instance directory, or loopback ports |
| Boot | UEFI on first boot, then checksum-verified direct kernel boot from the cached `vmlinuz` and `initrd.img` |
| Startup target | Ready desktop within 10 seconds with hardware acceleration |
| Acceleration | KVM, HVF or WHPX; TCG compatibility mode allows one computer at a time |

- **Instances.** Per-user disks live in `data/computers/instances/<user>/`.
- **Capacity.** Concurrent computers are limited by host memory after the reserve and by logical CPUs minus one.
- **Storage.** A start is refused (`COMPUTER_STORAGE_CAPACITY`) when free space minus the reserve cannot cover unwritten sparse disks.
- **Settings.** The `NEOAGENT_COMPUTER_*` limits are listed in [Configuration](configuration.md).
- **Shared web pages.** `server/services/web_shares/proxy.js` serves `/<username>/<slug>/…` ahead of the other middleware. It never boots a computer: it finds the running guest with `runningGuestForUser`, relays through the guest agent's `/proxy/<port>` route, filters headers, adds the sandbox policy and puts the user-made notice into HTML documents. Shares are stored in `web_shares`; `share_web_page` is offered only while `web_sharing_enabled` is on. WebSocket upgrades are not relayed.

## Cloud sandbox from NeoRouter

A NeoRouter connection with the **Sandboxes** role gives its user one more computer. The person's own connection comes before the server's.

- **Life.** The first command makes the sandbox. NeoRouter deletes it, files included, when it has been idle (30 minutes are asked for), has reached its longest life, or is stopped in Devices. The next command makes a new one; after a sandbox that ended by itself, its result also says that the old files are gone.
- **Limits.** Commands, background processes and files; no screen, browser or Teach Mode.
- **Existing connections.** Switch the role on under **Manage** at the NeoRouter connection. In NeoRouter, the key must be allowed to use sandboxes.
- **Switched off.** Sandboxes are an extension of NeoRouter. While they are off there, not allowed for the key, or missing in an older version, Devices says which, and agents are not offered the sandbox unless it is their default computer; commands then fail with that reason.

## Default guest runtimes

Provisioned QEMU and Docker guest images guarantee the following runtimes on `PATH` with no extra setup:

| Runtime | Verification command |
|---|---|
| `python3` | `python3 -V` |
| `python` | `python -V` (symlinked to `python3` via `python-is-python3`) |
| `pip` | `pip -V` (installed alongside `pip3`) |
| `node` | `node -v` |
| `git` | `git --version` |
| `curl` | `curl --version` |
| `jq` | `jq --version` |

When a guest computer boots, a startup preflight check validates every runtime in this list before the first task runs and fails loudly (`RUNTIME_PREFLIGHT_FAILED`) with the binary name and exit code if any runtime is missing or unusable.

## Control leases

One owner at a time drives a computer's input.

| Owner | Acquired by | Effect |
|---|---|---|
| `agent` | Computer tools during a run | Viewers watch without input |
| `user` | `POST /api/computer/control/acquire` | Pauses the run holding the lease first |
| `teach` | `POST /api/computer/teach/start` | Records a Teach Mode session; cloud only |

- **Expiry.** A lease lasts 35 minutes from its last acquire.
- **Display sessions.** Viewer tokens last 5 minutes and are revoked when control changes or the computer stops.
- **Idle shutdown.** A computer stops after `NEOAGENT_VM_IDLE_TIMEOUT_MS` (10 minutes) idle; a cloud control lease or a running background job keeps it awake; disks are kept.

## Local computer

The macOS, Windows and Linux desktop apps can act as the computer.

1. The app connects outbound to `/api/computer/local/ws` with its signed-in session.
2. The server sends commands from `services/desktop/protocol.js`: capture, observe, click, type, launch apps, file operations, shell commands.
3. The app checks its own permission for each command before running it.

| Permission | Covers |
|---|---|
| `screen` | Screenshots and streaming |
| `input` | Mouse and keyboard |
| `files` | List, read, write and search inside the workspace folder (`NeoAgent Workspace` by default) |
| `shell` | Commands and app launches as the signed-in OS user |

- **Grants.** Each permission can be allowed once, allowed always, denied or revoked in the app.
- **Teach Mode.** Requires the cloud computer (`TEACH_MODE_CLOUD_REQUIRED`); its recorder depends on the guest's accessibility and browser collectors.
- **Window closed.** The app answers commands while hidden in the tray and, with a login entry, from login on; see [Clients and devices](clients-and-devices.md#local-computer).

## Android

- **Controller.** `services/android/controller.js`, one instance per user, driven through ADB on the server host.
- **SDK.** Command-line tools download into `NEOAGENT_HOME/android-sdk`; emulators live in `NEOAGENT_HOME/android/avd`.
- **Separate.** Android tools never touch the computer provider; routes are under `/api/android`.

## Tool sources

| Source | Defined in |
|---|---|
| Built-in tools | `services/ai/tools/definitions/` for schemas and metadata, `tools/handlers/` for code, larger handlers in `services/ai/integrated_tools/` |
| Integration tools | Providers in `services/integrations/`, exposed only for connected apps |
| Skills | `SkillRunner` (`services/ai/toolRunner.js`), loaded from `agent-data/skills` |
| MCP tools | `services/mcp/client.js`; remote `http(s)` servers only |

## Coding tools

The tools a run codes with work through the workspace service and `executeCliCommand`, so they behave the same in a guest VM, on a desktop companion, and in host mode. Their output is bounded, and the shell stays the escape hatch.

| Tool | Does | Notes |
|---|---|---|
| `repo_overview` | Root, branch, dirty files, layout, languages, manifests, docs, test command | `services/workspace/repo_inspect.js` |
| `search_files` | Text or regex search, grouped by file, with context lines and globs | `rg` when installed, otherwise `grep`; `services/workspace/code_search.js` |
| `read_file`, `read_files` | Lines or ranges of files | A whole-file read stops after 400 lines and says where |
| `edit_file` | Exact-text edits to one file | All or nothing; a failed match reports the nearby lines; `services/workspace/text_edits.js` |
| `repo_diff` | Changed files and a bounded diff | By default the run's own changes, read from its checkpoints; `services/workspace/repo_diff.js` |
| `run_tests` | Runs the tests, returns counts and only the failures | The full log is an artifact; asks for approval as `shell` does; `services/workspace/run_tests.js` |
| `execute_command` with `background` | Starts a server, watcher or long build and returns at once with a process id. The engine watches it (`background_jobs`): when it ends by itself, the run that started it gets a note with the exit code and the end of its output, or, once that run is over, a new run starts where it answered its user. A job the agent stopped ends quietly; one whose computer went away is reported as cut off, also across restarts | The computer keeps up to 8 running and 24 in all, with the newest 256 KiB of each one's output |
| `process_manage` | Lists background processes, reads their new output (optionally waiting for it), types a line into one, or stops one and what it started | Typing a line asks for approval as `shell` does |
| `execute_code` | Runs a Python script whose `tools.<name>(...)` calls run the agent's own tools | Each call goes through the same gate, approvals and step record as a direct one; a refused call raises `ToolError`. Reads called from threads run in parallel. The time limit leaves out the tool calls and approvals the script waits for, up to 20 minutes in all. Only what the script prints comes back; one that breaks off also lists the calls that already changed something |

- **Containment.** The read tools run without approval, so their scripts check the physical path and refuse anything outside the workspace. `run_tests` is approved as `shell` is, and `repo_diff` follows the repositories the run itself changed, so those two may leave it.
- **Project check.** A repository can declare what "done" means for it: an executable `.neoagent/check` that exits with 0 when everything is fine. A run that changed the repository runs it before it ends (`internal/ai/projectcheck.go`), as a `run_tests` call with the same approvals. A failure goes back to the model, and the check runs again once the repository has changed since; when nothing changed, the answer goes out as the model wrote it. Without the file nothing runs. A run that asks the user something, or that ends at one of its limits, is not checked.
- **No state change.** `repo_overview` and `repo_diff` leave the tree, index, and branch alone. `repo_diff` reads the working tree through a throwaway index, which writes only unreachable objects, as a checkpoint does.
- **Test results.** `parseTestOutput` (`services/ai/test_output.js`) returns null when a run counts nothing, so "no tests found" never reads as a clean pass. Cancelled tests count as failed, and chained runs add up.
- **Writes.** `WorkspaceManager` writes through a temporary file and a rename, keeping the file's mode and following symlinks.

## Dispatch path

`runToolCall()` in `services/ai/runtime/tool_turn.js`:

1. **Scrub and type.** Invisible characters are removed from the arguments, so approvals show what will run, and near misses of the tool's declared types are fixed (`"5.0"` for an integer, `"true"`, a JSON string for an array, an enum value in the wrong case) in `tools/coerce_args.js`. Anything else is left for the tool to reject.
2. **Record.** An `agent_steps` row and `run:tool_start` event are written.
3. **Policy gate.** A call missing an argument its schema requires is answered with what is missing, and nothing runs; it never counts toward a repeat or a rest. `before_tool_call` runs the security hooks, and the decision goes on the run ledger. Nothing a tool returned can raise what a later call may do.
4. **Repeat check.** A read repeated with nothing changed is suppressed, and an exact call that already failed twice is blocked. A remote tool (`latencyClass: 'remote'`: search, HTTP, messaging, integrations, MCP) that fails three times in a row with the same error rests for a minute, or as long as the service's `retry-after` asks. Tools on the agent's own computer never rest: their failures depend on what they were asked. A re-read after an edit runs normally. The model is always told why a call was held back. A script in `execute_code` may repeat calls, since it never saw the earlier results; a resting tool rests for it too.
5. **Tracking.** File and shell changes are snapshotted with Git before and after, so `repo_diff` shows what the run changed. This needs Python 3 and Git on the computer; without them the change still runs.
6. **Execute.** The tool runs with the run's user, agent, computer target and abort signal. A tool that reads a file the agent made (a message attachment, an upload, an image to analyse) names that argument in its metadata (`fileArgs`): the file is first fetched from the agent's computer through `/workspace/files/download`, kept as an owned artifact, and the tool gets the artifact's path. The shell starts in the workspace unless a `cwd` is given.
7. **Compact.** `compactToolResult()` trims large results before they reach the model: 12,000 characters by default, 24,000 for files and 16,000 for commands and the browser. A stored setting below that is ignored, since a smaller budget is paid back in turns. What is cut is saved; `read_artifact` reads it by line range or finds lines with `query`.
8. **Finish.** The step, `run:tool_end` and the run's trust record are updated.

## Images in tool results

A tool result is text. A tool whose definition names an image in its result (`imageResult`) also shows it to the model: the browser, Android and desktop screenshot and observe tools. The screenshot that comes with a click or a page load is not shown.

| Topic | Behaviour (`internal/ai/toolimages.go`) |
|---|---|
| Delivery | After all results of a round, one turn carries the images. It is labelled as tool output and untrusted, and is never read as something the user said |
| Which models | All but those the provider states read no images (OpenRouter, Ollama and NeoRouter state it). Where nothing is stated the images are sent; a model that turns the request down is asked again without them for the rest of the run |
| Models without image input | Get a note that points to `analyze_image`, which stays for targeted questions about a file |
| Limits | 4 images a round, 3.75 MB and 8000 pixels a side each; only files the user owns. Above 6 in the transcript the older ones are dropped, down to 3 |
| Storage | Image bytes are read for the request only. Prompt captures keep a placeholder |

## Security hooks

`services/security/tool_security_hook.js` registers three `before_tool_call` hooks; a hook that throws blocks the call.

| Priority | Hook | Blocks when |
|---|---|---|
| 1 | `tool-delegation-check` | The account's manager removed the tool's category |
| 5 | `tool-policy-check` | The category policy is `deny` |
| 10 | `tool-approval-gate` | Approval is needed and the owner denies it or does not answer in time: 30 seconds in the app, 5 minutes when it is also asked in a chat |

| Setting | Values | Stored in |
|---|---|---|
| Category policy | `allow`, `deny`, `require_approval` | `tool_policies` |
| Approval mode | `manual`, `smart`, `off` | `approval_mode` agent setting, or `NEOAGENT_TOOL_SECURITY_MODE` for the process |
| Allow / deny rule | tool, optional command or path pattern, one agent or all | `approval_rules` |

The approval gate also asks when `services/security/trust_policy.js` flags a call:

- **Audience review.** Someone other than the owner is steering the run; applies even in `off` mode.
- **Taint review.** The run read outside content, and the call would reach a new recipient or host, persist an instruction, or send a credential.

- **Delivery.** Approvals arrive as `tool:approval_required` and resolve as `tool:approval_resolved`. A run that came from a chat also asks there, and a routine asks in the owner's private chat; the first answer from either place decides. With no app connected and no chat to ask in, the call is blocked at once.
- **Result.** A blocked call returns a structured reason to the model instead of an error.

### Approving from a chat

`internal/wiring/chat_approvals.go` puts the approval up in the chat the run came from, or for a routine in the owner's, as a chat interaction, the same kind the agent's [questions](questions.md) use, and removes it once answered or expired, where the platform allows deleting.

| Platform | How it asks | How it is answered |
|---|---|---|
| WhatsApp | Poll, deleted for everyone afterwards | Vote |
| Discord | Buttons, deleted afterwards | Press |
| Telegram | Inline buttons, deleted afterwards | Tap |
| Slack | Buttons (interactivity request URL set to the messaging webhook), deleted afterwards | Press |
| Teams, Google Chat, Matrix, Signal, LINE, Mattermost, iMessage, IRC | Text with numbered options | Reply with the number, an option's word in the app's language, or `allow`, `always`, `deny` |

Typed answers also work where the approval has buttons or a poll, by word (numbers only count where they were shown). They are consumed only while an approval is open in that chat and only from someone who may decide; otherwise the message reaches the agent as usual.

**Who may decide.** Only someone who speaks for the owner: an allowlisted DM sender, the account's self chat, the linked person on a shared account, or a person listed by name under group senders. Other group members, anyone admitted by an open policy, and per-group member rules can talk to the agent but not approve, so nobody can approve what the audience review held for them. Other people's answers are ignored silently.

**Where a routine asks.** In the private chat it reports to; if it reports to a group, to someone else or only to the app, in the private chat the owner last wrote from. The person writing there has to speak for the owner under the access policy as it is now. The request names the routine.

**Where it does not ask.** Public threads (GitHub), runs started in the app, a DM from an unvetted sender, and a group with nobody listed by name. Those stay app-only, so a request is not shown to people who could not answer it. A group sees only what is being asked; a DM also sees the reason and a short detail with credentials hidden.

**Wording.** `services/security/approval_copy.js` writes each approval once, in the owner's language, for the app and chats alike. An approval that times out is deleted and a short note says it was skipped.

## Credential broker

- **Sources.** Password managers, each a `credentials.Source` beside its integration. A source lists and reads vault entries as one normalized item; a listing may leave fields out (`partial`), and `/items/{ref}` reads them.

| Source | Connects with | Needs on the server |
|---|---|---|
| Bitwarden | Email and master password, through its CLI | `bw` |
| 1Password | Service account token, or a Connect server URL and token | `op` for service accounts; nothing for Connect |
| KeePass | Uploaded `.kdbx`, master password and/or key file, kept sealed | Nothing |
| HashiCorp Vault / OpenBao | Server URL, token, KV v2 mount, optional namespace | Nothing |

- **Adding one.** Settings-based managers are `vaultkit` providers: a `Backend` with its setup fields, `Check`, `Items` and `Item`, listed in `wiring/integrations_batch1.go`. vaultkit stores the settings sealed on the connection, never returns secrets to the app, and serves setup, snapshot and source.
- **Server addresses.** 1Password Connect and Vault URLs must be public HTTPS hosts, reached without following redirects. On a self-hosted instance whose vault runs on the local network, set `NEOAGENT_HTTP_ALLOW_PRIVATE=true`: private and loopback addresses and plain http are then allowed, link-local (cloud metadata) never.
- **KeePass.** The uploaded database is sealed on the connection (up to 32 MB, saved through `PUT /api/integrations/<source>/settings`). Its key-derivation settings are checked before any key is derived (Argon2 up to 512 MiB and 8192 MiB×iterations, AES-KDF up to 100M rounds), at most two databases open at once, and opened entries stay in memory for five minutes. Website logins saved in NeoAgent under Tools › Logins (`saved_logins`, sealed, one origin each) fill like browser bindings. Without a `binding_id`, the fill uses the one credential saved for the page.
- **Usages.** A binding (`credential_bindings`) ties one item to one usage, which owns its policy:

| Usage | Tool | Bound to |
|---|---|---|
| `browser` | `credential_fill_browser`, then `credential_submit_browser` or `credential_cancel_browser` | HTTPS origins saved on the item |
| `http` | `credential_http_request` | One origin, path prefix and methods |
| `env` | `execute_command` with `credentials: [binding ids]` | Named variables; optionally only some computers (`cloud`, `sandbox`, `local`, `local:<id>`) |
| `android` | `credential_fill_android` | App packages; typed only while one is in the foreground |

- **Secrecy.** The model handles opaque IDs and results, never the secret; each use is logged in `credential_usage_audit`. Values handed to a computer (`env`, `android`) are remembered for the run, and every later tool result and error of that run is scrubbed of them in all common encodings.
- **Routes.** `/api/credentials/bindings`, `/api/credentials/sources/{source}/items[/{ref}]` and `/api/credentials/logins`; each source's setup page also uses `/api/integrations/<source>/items` and `/bindings`.

:::warning No destination-level egress filtering
- **Any host.** Outbound traffic from the cloud computer is not filtered by destination.
- **Private hosts.** `http_request` refuses private, loopback and reserved addresses.
- **Taint review.** The approval gate asks before a tainted run sends data somewhere new.
- **Deployment.** See [Security](security-boundaries.md).
:::
