---
title: Integrations and messaging
sidebar_label: Integrations
description: Connect accounts so the agent gets structured tools, and messaging channels so people can talk to it.
---

# Integrations and messaging

**Integrations give the agent tools for your accounts; messaging channels let people talk to it and receive task results.**

- **Two separate layers.** Connecting Slack as an integration does not set up Slack messaging, and the reverse.
- **One exception.** The GitHub messaging channel reuses the GitHub integration's **Mentions** app.

## 🔌 Integrations

Connect accounts under **Tools › Integrations**; each agent keeps its own connections.

| Provider | What the agent can use | Setup |
| --- | --- | --- |
| Google Workspace | Gmail, Calendar, Drive, Docs, Sheets | [OAuth app](#oauth-apps) |
| Microsoft 365 | Outlook, Calendar, OneDrive, Teams | [OAuth app](#oauth-apps) |
| GitHub | Repositories, issues, pull requests, files, branches, workflows; **Mentions** channel | [OAuth app](#oauth-apps) |
| GitLab.com | Read member projects and open issues; inspect individual issue details | [Read-only token](read-only-app-integrations.md) |
| Linear | Read teams, issues and issue details | [Read-only token](read-only-app-integrations.md) |
| Atlassian | Search Jira issues and Confluence pages; read issue and page details | [Read-only token](read-only-app-integrations.md) |
| Sentry | Read organizations, projects and unresolved issues | [Read-only token](read-only-app-integrations.md) |
| Datadog | Read monitors, dashboards and incidents | [Read-only token](read-only-app-integrations.md) |
| Cloudflare | Read accounts, zones, DNS records and Workers scripts | [Read-only token](read-only-app-integrations.md) |
| Vercel | Read projects, deployments and deployment details | [Read-only token](read-only-app-integrations.md) |
| Supabase | Read organizations, projects and Edge Functions | [Read-only token](read-only-app-integrations.md) |
| Airtable | Read permitted bases, table names and record pages | [Scoped personal access token](read-only-app-integrations.md) |
| Stripe | Read customers, subscriptions and invoices | [Read-only token](read-only-app-integrations.md) |
| HubSpot | Read contacts, companies and deals | [Read-only token](read-only-app-integrations.md) |
| Zendesk | Read tickets and search the help desk | [Read-only token](read-only-app-integrations.md) |
| Intercom | Read conversations and contacts | [Read-only token](read-only-app-integrations.md) |
| Notion | Pages, databases, blocks, search | [OAuth app](#oauth-apps) |
| Slack | Conversations, history, search, messages | [OAuth app](#oauth-apps) |
| Figma | Files, nodes, rendered images, comments | [OAuth app](#oauth-apps) |
| Spotify | Playback control, recently played, search | [OAuth app](#oauth-apps) |
| Email & Calendar | Mail over IMAP/SMTP; calendars and contacts over CalDAV/CardDAV; read-only calendars by iCal link | [App password or iCal link](#email-and-calendar) |
| Phone calendar & contacts | Every calendar and contact on your phone | [NeoAgent phone app](#phone-calendar-and-contacts) |
| NeoRecall | Read-only search, memories, daily summaries, conversations | Your NeoRecall URL, then NeoRecall sign-in |
| NeoCloud | Files, Markdown-to-PDF, e-signature requests with private signing links | Your NeoCloud URL, then NeoCloud sign-in |
| Nextcloud | Files, shares, Calendar, Contacts, other apps via OCS | Your Nextcloud URL, then Nextcloud sign-in |
| Home Assistant | Entity states and service calls | HTTPS URL and a Long-Lived Access Token |
| Tailscale | Peer inventory, granted HTTP operations and TCP checks | Choose Connect and sign in to Tailscale |
| Trello | Boards, lists, cards, comments, search | Trello API key and account token |
| Weather | Location search, current conditions, forecasts | One click (Open-Meteo, no key) |
| World News | Top headlines by keyword or category | GNews API key |
| Personal WhatsApp | Your own chats: history, profile, sending | Scan a QR code |
| Bitwarden | [Credential broker](security-boundaries.md); no tools of its own | Email, then master password once (never stored) |

- **Anything else.** Describe an API in a small zip and upload it as a [custom integration](custom-integrations.md).
- **Several accounts.** Most providers accept many accounts per agent. Home Assistant, World News, Trello and Bitwarden take one.
- **Approval.** Integration tools fall under **External & MCP Tools**, which asks first by default. [Reading a connected account](security-boundaries.md) does not ask unless you choose **Ask me** yourself.

### Read Only accounts

- **Set it per account.** **Access mode** offers **Read / Write** (default) and **Read Only**.
- **Enforced on the server.** Write tools of a Read Only account are blocked, whatever the model attempts.
- **Unknown means write.** A tool that does not declare itself read-only counts as a write.

### OAuth apps {#oauth-apps}

1. Open the provider in **Tools › Integrations** and choose **Configure**.
2. Follow the dialog: open the provider's developer console, register the callback URL it shows, and allow the listed scopes.
3. Paste the client ID and secret, save, then connect your accounts.

- **One app per account.** It is shared by all your agents; the client secret is stored encrypted and never shown again.
- **Or skip it.** For mail, calendar and contacts, [Email & Calendar](#email-and-calendar) and the [phone app](#phone-calendar-and-contacts) need no developer console; the Google and Microsoft dialogs offer them.
- **Global app.** When an admin sets a global app under **Admin › Integrations**, every account uses it and per-user setup is hidden. See [Configuration](configuration.md#integrations).

### Email & Calendar {#email-and-calendar}

The quickest way to connect a mailbox: no developer console.

1. Choose **Email & Calendar** and pick your provider: Gmail, iCloud, Fastmail, Yahoo, or any other IMAP server.
2. Create an app password with the link the dialog shows, then enter your address and that password.

- **What you get.** Mail for every provider; calendars and contacts too for iCloud, Fastmail and servers with CalDAV/CardDAV.
- **Calendar link (iCal).** Paste a calendar's iCal address (Google: *Secret address in iCal format*; Outlook: *Publish a calendar*; iCloud: *Public Calendar*) for a read-only calendar with repeating events expanded. Anyone with the address can read the calendar, so keep it private.
- **Gmail.** Mail with an app password; add Google Calendar as a calendar link, or use the Google Workspace integration or the phone app.
- **Outlook / Microsoft 365.** Microsoft no longer accepts app passwords for mail; use the Microsoft 365 integration, or add the calendar as a calendar link.
- **Checked on save.** NeoAgent signs in once before saving, so a wrong password shows up right away.

### Phone calendar & contacts {#phone-calendar-and-contacts}

The NeoAgent app on Android or iOS shares the calendars and contacts already on the phone, from every account it syncs (Google, Outlook, iCloud, Exchange).

1. On the phone, open **Tools › Integrations › Phone calendar & contacts**, or answer the question the app asks once after you sign in.
2. Choose calendar, contacts or both, and allow access.

- **What syncs.** Events from 30 days ago to 90 days ahead, and names, email addresses and phone numbers; stored encrypted on your server.
- **When.** Android syncs every 15 minutes and shortly after anything changes. iOS syncs while the app is open and when iOS allows a background refresh, so it can lag by hours.
- **Changes.** Events and contacts the agent adds are made by the phone, then sync on to their account. While the phone is offline they wait, and the agent says so.
- **Other devices.** The integration shows on desktop and web too, greyed out until a phone shares.

### NeoRecall

1. Choose **NeoRecall** and enter your NeoRecall server's base URL.
2. Sign in on NeoRecall's own page and approve the read-only access.

- **Seven read-only tools.** Search, memories, mini-memories, daily summaries, conversations and transcript evidence.
- **No mutation.** No audio, recording, memory changes or NeoRecall Ask.
- **Ready for daily questions.** Once connected, its search, daily-summary and conversation tools are active in every run.
- **Reachable callback.** Sign-in opens the URL you entered; NeoAgent's `PUBLIC_URL` must be reachable from your browser.

### NeoCloud

1. Choose **NeoCloud** and enter your NeoCloud server's URL; NeoAgent checks `/api/health` and `/api/version`.
2. Sign in on NeoCloud's own page and choose what NeoAgent may do: files read-only or read & write, and whether it may send signature requests.

- **Fifteen tools.** List, search, read, create, update, move and trash files; create folders; write Markdown as a PDF; request signatures, list and check requests, remind signers, renew a signer's link, cancel.
- **Only what you granted.** Tools whose access you didn't allow on NeoCloud aren't offered, and a read-only connection hides every write tool.
- **Contracts in one step.** Ask for a quick contract and NeoAgent writes it, saves it as a PDF with a signature block and gives you each signer's private link to pass on.
- **Nothing permanent.** Deleting moves files to NeoCloud's trash; updates keep version history. Encrypted vaults stay out of reach.
- **Reachable callback.** Sign-in opens the URL you entered; NeoAgent's `PUBLIC_URL` must be reachable from your browser.

### Nextcloud

1. Choose **Nextcloud** and enter your instance URL; NeoAgent checks its `status.php`.
2. Sign in through Nextcloud Login Flow v2 with password, SSO or 2FA; there is no app password to paste.

- **One login, three apps.** Files, Calendar and Contacts.
- **Other apps.** `nextcloud_ocs_request` reaches any API under `/ocs/v2.php/`.
- **Talk** is a messaging channel, set up under **Settings › Messaging**.

### Home Assistant

- **By name.** `home_assistant_control` lets Home Assistant find one device itself, among those exposed to **Assist** (**Settings › Voice assistants › Expose** in Home Assistant). Short names or aliases such as “kitchen light” make this work best; without a match the agent gets the most similar devices. Whole rooms and everything else go through entity states and service calls.
- **An unreachable device** counts as failed, so a confirmation never covers a device that did not switch.
- **HTTPS only**, on port 443 or 8123.
- **Private addresses are blocked.** Local, loopback and private-network addresses are refused, also after DNS resolution.

### Tailscale

Open **Tools › Integrations › Tailscale**, choose **Connect account**, and sign in
on Tailscale's own page. Return to NeoAgent after approving the new node; the
account appears automatically. No OAuth app registration, API key, server socket
path, or Tailscale installation on the NeoAgent server is needed. Use **Cancel**
to end an unfinished sign-in. Sign-in sessions expire after five minutes.

Open the connected account's menu and choose **Service access**. Add a peer,
port, HTTP/HTTPS scheme, exact path (including its query string), and permitted
methods. Save the list, then enable **Read/Write** for HTTP operations. Every
HTTP call, including GET, requires Read/Write because arbitrary services can
change state on GET. New connections start read-only with no service grants.
`tailscale_list_peers` reports available peers and grants; `tailscale_ping` only
checks granted ports. Services can still require their own application credentials.

This integration requires the existing per-user QEMU or Docker computer runtime;
host and local-companion execution are refused. It always uses the user's
isolated cloud computer, even when their interactive computer selection is Local.
Each agent connection owns its node state. Incoming Tailscale connections, SSH,
subnet routes, exit nodes and host DNS changes are disabled. Peer calls use an
exact node ID and an address from that node's current peer map; they do not use
host DNS, redirects, a shared host daemon, or a listening proxy.

There is at most one Tailscale client process per user VM. It runs while signing
in or executing an operation and stops afterwards, trading connection startup
latency for no idle client. The pinned daemon binary is installed once when the
guest runtime is built; no separate worker image or tool dependency is installed
per user or per call. Persistent keys are encrypted in NeoAgent's existing
database; temporary client state uses private files in the guest's memory-backed
filesystem. Existing guest runtimes must be updated to include the daemon and
guest endpoints before connecting.

Disconnect disables new calls and cancels active calls before removing stored
credentials. Remote logout is attempted; if the tailnet is unreachable, an unused
device entry may remain in Tailscale's admin console and can be removed there.

### Other agents (A2A) {#a2a}

**Tools › Remote agents** connects NeoAgent to agents built elsewhere over the [A2A protocol](https://a2a-protocol.org) (v1.0, JSON-RPC).

- **Hand work out.** **Connect agent** takes the agent's address or card URL, plus an API key if it asks for one. Your agents then see `a2a_list` and `a2a_call`; a call waits for the remote agent's answer and can continue its conversation with `context_id`. Turning an agent off hides it from the tools; **Disconnect** deletes its stored key.
- **Take work in.** **Reachable by other agents › Turn on** picks the agent that receives tasks and shows the key once. Give the other side the agent card URL (`/.well-known/agent-card.json`) and the key; it sends the key as a Bearer token. Each remote context is a conversation of its own, and its runs appear with the rest. **New key** replaces the key at once; **Turn off** revokes it.
- **Outside content.** A remote agent's message starts its run tainted (see [Run trust](security-boundaries.md#run-trust)), and the card is only served while some account has access turned on.

### Editors (ACP) {#acp}

`neoagent acp` makes NeoAgent the agent of an editor that speaks the [Agent Client Protocol](https://agentclientprotocol.com), such as Zed. The editor starts it and talks over stdin/stdout:

```json
"agent_servers": {
  "NeoAgent": { "command": "neoagent", "args": ["acp"] }
}
```

- **Sessions.** Each editor session is a conversation of its own that works in the editor's project folder; with an isolated computer runtime the folder is copied in for each prompt and back after it, as with `neoagent exec`.
- **Approvals.** A tool call that would ask in the app asks in the editor instead. **Always allow** saves the category's policy, as in the app.
- **Agent.** `--agent <slug>` picks an agent other than the default. Like `exec`, it runs on an install with exactly one account.

## 💬 Messaging channels {#messaging-channels}

Configure channels for the selected agent under **Settings › Messaging**. If your server offers a [shared Telegram, WhatsApp or email account](shared-messaging.md), you can link to it instead of setting up your own.

| Connection | Platforms |
| --- | --- |
| Linked account or bot, no public URL needed | WhatsApp (QR), Telegram (bot token), Email (app password), Discord (bot token), Matrix, IRC, Twitch, GitHub |
| Webhook, needs a reachable `PUBLIC_URL` | Slack, Google Chat, Microsoft Teams, LINE, Signal, iMessage, BlueBubbles, Mattermost |
| Generic webhook bridges | Feishu, Nextcloud Talk, Nostr, Synology Chat, Tlon, Zalo, Zalo Personal, WeChat, WebChat |

- **25 platforms.** No SMS or phone telephony channel.
- **Webhook path.** `POST PUBLIC_URL/api/messaging/webhook/<platform>`, checked against the channel's secret or signature.

### Sending files

The agent can attach a file from its workspace or an artifact over WhatsApp, Telegram, Discord and email. Images arrive as images and everything else as a file; Telegram takes an image over 10 MB or a very long one (such as a full-page screenshot) as a file, and sends a text that is too long for a caption as a second message. WhatsApp audio has no caption, so its text also follows as a second message. Every other channel is text only: it refuses the whole message, so the agent knows nothing arrived and can say where the file is instead. A routine whose attachment can no longer be sent still delivers its text.

### Threads and topics

A Slack thread and a Telegram forum topic are each a conversation of their own, like a Discord thread: own history, own queue, own `/new`. Everything the agent sends, including questions with buttons, stays in the thread or topic it was asked in.

- **Outside a thread** nothing changes. A message in the Slack channel itself, in Telegram's **General** topic or in a group without topics belongs to the channel or group. Answering a message in such a Telegram group does not open a new conversation.
- **Slack direct messages** follow the same rule: a thread in one is its own conversation.
- **Rules are the channel's.** Who can message, tagging and other settings of a channel or group hold in all its threads.
- **What the thread is about.** In a Slack thread the agent reads the opening message and the latest replies. The Slack app needs `channels:history` for that, plus `groups:history` for private channels and `im:history` for direct messages; without them it still answers, but only knows what was written to it.
- **Routines** created in a thread report there. Existing targets keep pointing at the channel or group.

### Who can message

Each channel has a **Who can message** dialog with two settings.

| Setting | Options |
| --- | --- |
| **Private chats** | **Approved only** (default), **Anyone**, **No one** |
| **Groups and channels** | **Approved only** (default), **Anyone**, **No one** |

- **Approved only** admits the people, chats, groups or roles you add.
- **Anyone** lets strangers start runs; those runs act for someone else and ask before touching your data. See [run trust](security-boundaries.md#run-trust).

### WhatsApp modes

Pick the mode before scanning the QR code, and switch later with **Chat mode** on the WhatsApp card.

| Mode | Behaviour |
| --- | --- |
| **Separate account** (default) | Links a number that belongs to the agent. Direct chats and groups, gated by **Who can message**. |
| **Personal self-chat** | Links your own number. Only your "Message yourself" chat reaches the agent; every other chat is ignored. |

**Calls.** On a separate account, every incoming WhatsApp call is rejected, because the agent cannot take one. If the caller is on the allowlist, the agent rings the NeoAgent app instead, on every device it is open on. If no app is connected, it rings one that reconnects within two minutes. Personal self-chat leaves calls alone, since they are calls to you.

### Email

The agent gets a mailbox of its own: people you allow write to it, and it answers in the same thread.

- **Connect** under **Settings › Messaging › Email** with a provider and an app password, the same sign-in as [Email & Calendar](#email-and-calendar). Use an address only the agent uses: it answers new mail that arrives there.
- **Who can message** takes email addresses. **Anyone** lets any sender start a run.
- **Forged senders are ignored.** Mail counts only when the receiving mail server verified that the sender's domain sent it (DMARC, or DKIM or SPF matching the From address). Auto-replies, bounces and mailing lists are skipped.
- **The agent cannot pick recipients.** It writes only to addresses on the allowlist, and answers someone who wrote first only while **Who can message** still admits them. Even with **Anyone**, it never writes to a stranger.
- **Threads.** Replies keep the subject and thread headers of the last mail, so they land in the same conversation. The quoted history and signature are cut before the agent reads a reply; image and audio attachments reach it like on other channels.
- **Receiving.** IMAP IDLE where the server supports it, otherwise a check every minute. Mail that came while the server was down is answered when it is back; mail from before the channel was connected is not.

### Discord servers

With Discord connected, the agent can manage the servers its bot is in through `discord_admin`: list channels, roles, members and pins, create or edit channels and roles, pin messages, and moderate. Deleting messages, channels or roles, changing a member's roles, and timeouts, kicks and bans ask you first (**Chat Moderation** under **Settings › Permissions**). Discord still decides what the bot may do: give its role the permissions you want it to use. The reason the agent gives goes into the server's audit log.

### GitHub mentions

Approved people @mention the agent's GitHub account on an issue or pull request, and the agent replies in that thread.

- **Connect** through the GitHub integration's **Mentions** app. Use a dedicated bot account, signed in on github.com first.
- **Who can message.** Add watched repositories plus the people or roles (`OWNER`, `MEMBER`, `COLLABORATOR`) who may ask.
- **Mention only.** A watched repository alone admits no one, and **Anyone** is not offered.
- **Restricted runs.** No memory of yours, no other integrations, no shell; replies only in the same thread.
- **Per-repository memory.** Each repository gets its own memory, and requests stay inside that repository.
- **Safe branches.** Commits go only to a `neoagent/*` branch or the pull request's own branch, never the default branch.
- **Polling.** Each agent checks every 30 seconds with its own connection, so no webhook or `PUBLIC_URL` is needed.

## 🩺 Troubleshooting

- **OAuth fails.** Check `PUBLIC_URL`, the callback URL, client credentials and provider scopes.
- **Callback rejected.** The callback URL comes from `PUBLIC_URL`; set it to the address your browser uses.
- **Messages ignored.** Check **Who can message**, then the run list under **Runs** and the server logs.
- **Webhook channel silent.** Confirm `PUBLIC_URL` is reachable from the platform and the shared secret matches.
