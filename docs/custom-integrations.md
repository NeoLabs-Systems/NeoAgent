---
title: Custom integrations
sidebar_label: Custom integrations
description: Connect any HTTPS API with a small zip that describes how to sign in, what the agent can request and what a task can watch.
---

# Custom integrations

**A custom integration connects an API NeoAgent does not know: a zip with a JSON file describes how to sign in, which requests the agent can make and what a task can watch.**

- **No code, no computer.** The file only describes requests. The server makes them itself, so an hourly check costs one request: no virtual machine and no script, and no model until something new appears.
- **Tokens are handled for you.** NeoAgent signs in, keeps the token, renews it before it expires and signs in again when the API drops it early.
- **Yours alone.** Only the account that uploaded an integration sees it. Every agent of that account connects its own accounts to it.

## 🚀 Quick start

1. Open **Tools › Add › Upload integration** and choose **Download example**.
2. Edit `integration.json` in the zip to fit your API, and put keys that come with it in [`secrets.json`](#secrets).
3. Zip both again, with the files at the top or in one folder, and choose it in the same dialog.
4. Check which addresses it contacts and what it can do, then **Install**.
5. Enter your sign-in details. They are tried once before they are saved.

The agent now has the tools, and **Routines › Add Routine › Add trigger** lists its triggers under **Custom**.

- **Update.** Upload a zip with the same `name`. Connected accounts stay, unless the new version contacts a new address or needs another required field; then they have to sign in again.
- **Remove.** Open the integration and choose **Remove**. This disconnects its accounts for all your agents.

## 🧩 A complete example

This API hands out a token for a user name and password, and the token lasts an hour.

```json
{
  "manifestVersion": 1,
  "name": "acmeorders",
  "label": "Acme Orders",
  "description": "Reads orders from the Acme shop.",
  "baseUrl": "https://api.acme.example/v1",
  "fields": [
    { "id": "username", "label": "User name", "type": "text" },
    { "id": "password", "label": "Password", "type": "secret" }
  ],
  "auth": {
    "login": {
      "method": "POST",
      "path": "/login",
      "body": { "user": "{{fields.username}}", "password": "{{fields.password}}", "client": "{{secrets.client_secret}}" }
    },
    "token": "data.accessToken",
    "lifetimeMinutes": 60,
    "apply": { "headers": { "Authorization": "Bearer {{token}}" } }
  },
  "account": "{{fields.username}}",
  "tools": [
    {
      "name": "list_orders",
      "description": "List the shop's orders, newest first.",
      "parameters": {
        "type": "object",
        "properties": { "status": { "type": "string", "description": "Only orders with this status." } }
      },
      "request": { "path": "/orders", "query": { "status": "{{args.status}}" } },
      "result": "data"
    }
  ],
  "triggers": [
    {
      "id": "new_order",
      "label": "New order",
      "request": { "path": "/orders" },
      "items": "data",
      "itemId": "id",
      "intervalMinutes": 60
    }
  ]
}
```

The client secret comes with the integration, so it is in `secrets.json` beside it:

```json
{ "client_secret": "s3cr3t" }
```

## 📄 The manifest

Unknown members are refused, so a typo shows up as an error that names the place.

| Member | Required | Meaning |
| --- | --- | --- |
| `manifestVersion` | yes | Always `1` |
| `name` | yes | 2–24 lowercase letters and digits. Identifies the integration; the same name updates it |
| `label`, `description` | yes | Shown to you and to the agent |
| `version` | no | Shown when you upload it |
| `baseUrl` | yes | `https://` address that every `path` is added to |
| `allowedHosts` | no | Up to 8 more hosts that requests may name with `url` |
| `fields` | no | Up to 12 inputs of the connect form |
| `auth` | no | How requests are authenticated |
| `account` | no | Name of a connected account, from `text` fields; the label if left out |
| `test` | no | A request that proves a connection works, made when connecting and by **Test connection** |
| `tools` | one of the two | Up to 40 requests the agent can make |
| `triggers` | one of the two | Up to 20 requests a task can watch |

### Fields

Each has `id`, `label` and `type`: `text`, or `secret` for passwords and keys. `help`, `placeholder` and `optional` may be added.

### Secrets {#secrets}

Keep passwords and keys out of `integration.json`. There are two places for them:

| Place | For | Placeholder |
| --- | --- | --- |
| `secrets.json` in the zip | Values that come with the integration, such as a client secret or a fixed login | `{{secrets.x}}` |
| A field of type `secret` | Values each account types when connecting | `{{fields.x}}` |

- **`secrets.json`** is one object of names and texts, up to 20. Leave the file out if you need none. With a fixed login there, the connect form can have no fields at all.
- **Encrypted.** Both are unpacked in memory only and stored encrypted with the server's key (`NEOAGENT_DATA_ENCRYPTION_KEY`, or `SESSION_SECRET`). They are never shown again, not even to you.
- **Not hidden from the operator.** The server has to send the real values to the API, so someone who holds both its database and its key can decrypt them.
- **Every zip is complete.** An update needs `secrets.json` again; what it leaves out is gone.
- **Mind the zip itself.** The file on your computer is not encrypted. Do not pass it on with your secrets in it.

### Requests

| Member | Meaning |
| --- | --- |
| `method` | `GET` (default), `POST`, `PUT`, `PATCH` or `DELETE` |
| `path` or `url` | A path after `baseUrl`, or a full address on `baseUrl`'s host or one of `allowedHosts` |
| `query`, `headers` | Names and values |
| `body` | Any JSON |
| `bodyType` | `json` (default) or `form` |

Every value can hold placeholders:

| Placeholder | Value | Where |
| --- | --- | --- |
| `{{fields.x}}` | An input of the connect form | Everywhere; in `account`, `text` fields only |
| `{{secrets.x}}` | A value of `secrets.json` | Everywhere except `account` |
| `{{args.x}}` | A parameter | Tools and triggers |
| `{{auth.x}}` | A value that `auth.keep` took from the sign-in answer | Everywhere except `account` and `auth.login` |
| `{{token}}` | The current token | Tools, triggers, `test`, `auth.apply`, `auth.refresh` |
| `{{refreshToken}}` | The refresh token | `auth.refresh` |
| `{{now}}`, `{{today}}` | Time (`2026-01-31T09:00:00Z`) and date, in UTC | Requests |

- **Optional parameters.** A header, query or body entry whose only placeholder has no value is left out.
- **Types are kept.** In a JSON body, a string that is just one placeholder becomes the value itself, such as a number or a list.
- **Hosts are fixed.** A placeholder can never change the host of a request.

### Signing in

| Member of `auth` | Meaning |
| --- | --- |
| `apply` | `headers` and `query` added to every request |
| `login` | The request that returns a token |
| `token` | Where the token is in the answer, such as `data.accessToken` |
| `lifetimeMinutes` | How long a token lasts |
| `expiresIn` | Where the answer gives the lifetime in seconds; wins over `lifetimeMinutes` |
| `refresh` | The request that renews a token; without it NeoAgent signs in again |
| `refreshToken` | Where the refresh token is in the answers |
| `keep` | More values to take from the answers, such as `{ "shop": "user.shopId" }`, for use as `{{auth.shop}}` |

- **API key.** No `login` needed: `"auth": { "apply": { "headers": { "X-Api-Key": "{{fields.key}}" } } }`.
- **Renewal.** A token is renewed shortly before it expires, when a request needs it. If the API answers `401` earlier, NeoAgent renews it and repeats the request once.
- **Kept values are for ids.** Unlike tokens and `secret` fields, they are not removed from answers the agent sees.
- **Paths** separate members with dots; a number picks an entry of a list, such as `items.0.id`.

### Tools

`name`, `description` and `request`, plus:

- **`parameters`.** A JSON schema of type `object`. The descriptions tell the agent what to pass.
- **`result`.** The part of the answer the agent gets. Without it, the whole answer.
- **`access`.** `read` or `write`. A `GET` counts as `read`, everything else as `write`. Mark a `POST` that only searches as `read` to allow it on **Read Only** accounts; the agent still asks before using it.

### Triggers

`id`, `label` and `request`, plus:

| Member | Meaning |
| --- | --- |
| `description`, `parameters` | As for tools. Parameters become fields in the task editor; `title` names a field and `enum` makes it a menu |
| `items` | Where the list is in the answer; the whole answer if left out |
| `itemId` | Where an item's id is; without it an item is known by its content |
| `timestamp` | Where an item's time is, passed on to the run |
| `single` | `true` when the answer is about one thing but comes as a list with one entry |
| `intervalMinutes` | Suggested time between checks, 5 to 1440 (60) |

- **What is new.** NeoAgent remembers the items it has seen, so their order does not matter. All new items of one check go to a single run, the first 25 with their data.
- **The first check takes stock.** Items that already exist do not start a run.
- **A single value.** When `items` leads to one object or value instead of a list, or `single` is set, the task runs whenever it changes.
- **Leave out what always changes.** Without `itemId`, a counter or a time inside an item makes it look new every time.

### Conditions {#conditions}

Conditions are not part of the zip. Whoever creates a task sets them in the task editor, for any trigger of any custom integration: "run when the count is below 20".

- **Value to watch.** Where the value is in what the trigger finds, such as `stats.0.count`. The search button lists the current values to pick from.
- **Above, below, equals, contains.** Tests of that value; without a value to watch, of everything the trigger finds.

What a condition does depends on the trigger:

- **A single value.** The task runs once when the value starts to meet the condition, and again only after it stopped meeting it. If it already does when you create the task, that does not count. A value to watch without a condition runs the task on every change of that value alone.
- **A list.** Only items that meet the condition count, each one once. An item that meets it later is new then.

The same trigger can also be a condition of a routine that something else starts, such as "every morning, but only while the count is below 20"; see [conditions of a routine](automation.md#conditions).

## 🔒 What an integration can reach

- **Only its hosts.** Requests go to `baseUrl` and `allowedHosts`, over HTTPS. Redirects are not followed.
- **Nothing inside.** Private, loopback and link-local addresses are refused, also after DNS resolution. An API in your own network needs a public HTTPS address.
- **No server data.** Placeholders come from the closed list above. There is none for the server's settings, files, other integrations or other people.
- **Secrets stay hidden.** The manifest, `secrets.json` and all sign-in details are stored encrypted. The agent never gets them, and they are removed from answers and errors should the API repeat them.
- **Approvals apply.** Its tools ask like those of every other integration; see [security boundaries](security-boundaries.md).
- **Trust the author.** Whoever wrote the file decides where your sign-in details go. The upload dialog lists every address before anything is installed.

Limits: a zip of 1 MB with up to 32 files, 20 integrations per account, 1 MB per answer, 20 seconds per request.

## 🛠️ For admins

**Admin › Integrations › Custom integrations** switches the feature for the whole server at once. It is on by default and saved as `NEOAGENT_CUSTOM_INTEGRATIONS_ENABLED`. While it is off, nobody can upload an integration, and the installed ones offer no tools and start no tasks. They come back when you switch it on again.

### Share with everyone {#share}

Everyone can upload integrations for themselves. As an admin you can also share one: open it in **Tools** and turn on **Share with everyone**. It then appears in everyone's tools like any other integration.

- **Own accounts.** Each person connects their own. Nobody sees your account, the manifest or the values in `secrets.json`; requests made with their accounts do use those secrets.
- **Admins are in charge.** Any admin can update, remove or stop sharing it, whoever uploaded it. Uploading a new version updates it for everyone; if it contacts new addresses, everyone has to sign in again.
- **Stop sharing.** The accounts of other people are disconnected. The integration stays with the account that uploaded it.
- **Same name.** An integration a person uploaded themselves takes the place of a shared one with the same `name`, for them only.

## 🩺 Troubleshooting

| Message | What to do |
| --- | --- |
| *did not accept these sign-in details* | Check them, and that `auth.login` sends what the API expects |
| *answered the sign-in without a token* | `auth.token` does not match the answer. The message lists the names the answer does have; use the one that holds the token |
| *answered without "…", which the integration expects* | `result` or `items` does not match the answer |
| *answered with a redirect* | Use the address it redirects to, and add its host to `allowedHosts` |
| *Reconnect needed* | The API refused the stored details, or an update needs new ones: connect again |
