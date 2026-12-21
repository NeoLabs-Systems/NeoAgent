---
title: Skills and MCP
sidebar_label: Skills and MCP
description: Teach the agent repeatable workflows with Markdown skills, and add external tools through MCP servers.
---

# Skills and MCP

**Skills teach the agent a workflow in Markdown; MCP servers add tools from outside NeoAgent.**

Manage both under **Tools**, which has the tabs **Integrations**, **Skills** and **MCP servers**.

## 📄 Skills

- **Format.** A `SKILL.md` file: frontmatter with a required `name`, then Markdown instructions.
- **No new powers.** A skill guides tools the agent already has; approvals still apply.
- **Per user.** Stored in `~/.neoagent/agent-data/skills/users/<userId>/<name>/SKILL.md`.
- **Loaded at once.** Skills added in the app load immediately. Files copied in by hand load at the next server start.
- **Controls.** Each skill has **Available to the agent**, **Edit instructions** and **Delete**. **Add › New skill** writes one from scratch.
- **No secrets.** Name the tools a skill needs; never paste credentials into it.

```markdown
---
name: weekly-invoice-check
description: Find unpaid invoices in the shared Drive folder and list them.
---
Search the "Invoices" Drive folder for files from the last 30 days...
```

### Skill packs and plugins

**Tools › Skills** is the hub for everything you install. One install path serves every source:

- **The catalog.** **Skill packs & plugins** lists the packages in NeoAgent's registry, with categories, a trust tier (**Official**, **Verified**, **Community**), star counts and sorting.
- **skills.sh.** Search the [skills.sh](https://skills.sh) library, or browse its leaderboards and topics.
- **A link.** **Add › Install from link** takes a GitHub, GitLab or Codeberg repository (or a folder inside one) or a skills.sh link.
- **A zip.** **Add › Upload skill library** takes a zip of skill folders.

**Checked before it installs.** NeoAgent downloads the package and scans every file first. The review sheet shows what the package adds (skills, MCP servers, a settings panel), which hosts its scripts talk to, and each finding with its file and line. A package that scans as high risk installs only after **Install anyway**.

**Updates.** Opening **Tools › Skills** asks git sources for new commits, at most once an hour per package. **Update all** applies pending updates; a package with **Update automatically** on updates by itself every six hours. An update that scans riskier than the installed version is held, marked **Update held** and waits for you to review it.

**Installed packages** fold into one card each: a switch for the whole package, its skills behind the arrow, and **Update now**, **Settings**, **View source** and **Delete** in the menu.

- **Limits.** Up to 32 MB per package.
- **Editable.** Installed skills can be changed or switched off one by one.

### Writing a plugin

A plugin is a skill pack with a `neoagent-plugin.json` at its root. Next to its skills (folders with a `SKILL.md`, anywhere in the repository), it can bring remote MCP servers, routines and a settings panel:

```json
{
  "name": "triage",
  "title": "Issue triage",
  "description": "Sorts new issues and drafts replies.",
  "mcp": [
    { "name": "Linear", "url": "https://mcp.linear.app/mcp", "transport": "streamable-http", "auth": "oauth" }
  ],
  "routines": [
    { "name": "Triage new issues", "triggerType": "github_issue_opened", "triggerConfig": { "repo": "acme/app" },
      "taskConfig": { "prompt": "Label the new issue and draft a reply.", "checks": [{ "type": "delivers" }] } }
  ],
  "settings": {
    "surface": { "version": "1.0", "createSurface": { "surfaceId": "settings", "catalogId": "…", "components": [] } },
    "defaults": { "team": "core" }
  }
}
```

- **MCP servers** must be `https://`. `auth` is `none`, `bearer` or `oauth`. They are added for the installing agent; reinstalling keeps sign-ins for servers whose URL did not change.
- **Routines** take the shape `POST /api/tasks` does (up to 50). They install switched off for the installing agent; a trigger that needs an account uses the agent's connected one, and a routine whose account is missing or whose name is taken is skipped and listed. Updating keeps the routines still in the manifest as the person left them; removing the plugin removes them. See [Share a setup](automation.md#share-a-setup).
- **Settings** is an [A2UI](questions.md) `createSurface` message using the basic catalog, checked when the package is inspected. The app renders it under **Settings**; the values the person saves reach the plugin's skills as a JSON block after their instructions.

To list a package or MCP app in the catalog, see `registry/README.md`.

:::note Old skill store removed
The earlier one-skill-at-a-time store is gone, and skills installed from it are removed when skills load. Skill libraries installed before the hub appear as packages.
:::

## 🧠 Auto-learned skills

The agent turns workflows it repeats into skills on its own.

- **On by default.** Per-agent setting `auto_skill_learning`. The app has no switch yet; send `{"auto_skill_learning": false}` to `PUT /api/settings`.
- **When it looks.** After substantial runs (a long request, or at least three completed tool steps), from chat or routines.
- **How it decides.** A model review ignores, observes, creates or updates. A workflow must be seen twice before a new skill is written.
- **Where they appear.** **Tools › Skills**, marked as learned.
- **Retirement.** After at least 5 uses with a success rate of 25% or less, a learned skill is disabled, not deleted.
- **Outside the permission gate.** Learning writes skills directly; **Skill Changes** governs only the agent's own skill tools.

## 🎓 Teach Mode

Show the agent a task once on the cloud computer and it writes a skill from the demonstration.

1. Open **Devices**, start the cloud computer and press **Teach**.
2. Answer **What should NeoAgent learn?**
3. Do the task on the desktop, then press **Finish**.

- **Cloud computer only.** Not available on **This device**.
- **Private by default.** Typed text is stored as a placeholder; screenshots are skipped while a password field is visible.
- **Deleted afterwards.** The encrypted recording is wiped on finish, cancel, 30 idle minutes or restart.

Details of what is recorded: [Devices](devices.md#teach-mode).

## 🔌 MCP servers

The [Model Context Protocol](https://modelcontextprotocol.io/) connects NeoAgent to external tool servers.

- **Connect an app.** **Tools › MCP servers** lists remote MCP apps from the registry by category, with **Suggested for you** drawn from the categories you already use. **Connect** signs in with OAuth or asks for the app's API token. Apps an official integration already covers are left out while that integration is available.
- **Connect custom MCP.** **Add › Add MCP server** takes a server URL, an `mcp.json` (Claude, Cursor, VS Code or Zed format) or a `claude mcp add` command. NeoAgent shows what it found before connecting. `npx mcp-remote <url>` bridges connect to their URL; other local commands are listed as unsupported. **Set up manually** opens the full form.
- **Remote only.** HTTP(S) servers over Streamable HTTP or SSE. Local stdio servers are not supported.
- **Authentication.** No auth, Bearer token, or OAuth with dynamic client registration or your own client ID. The OAuth callback is `PUBLIC_URL/api/mcp/oauth/callback`.
- **Tool switches.** A running server's detail sheet lists its tools, each with a switch. A tool switched off is gone from the agent's next turn; the server stays connected.
- **Status.** Each server shows Running, Error or Stopped, its tool count, and **Start**/**Stop**. Failed servers reconnect on their own.
- **Approval.** MCP tools fall under **External & MCP Tools**, which asks first by default.
- **From chat.** The agent can add a server with `mcp_add_server`; a [tainted run](security-boundaries.md#run-trust) asks you first.

## 🧭 Which extension to use

1. **An official integration** for supported account services.
2. **A maintained MCP server** when a system offers one.
3. **A skill** when existing tools can do the work and written steps make it reliable.
4. **Browser or shell automation** only when no structured interface exists.

Structured tools are easier to restrict, audit and keep stable than UI automation.
