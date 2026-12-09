# Registry

`index.json` is the catalog behind the MCP app list and the Skills & Plugins
hub. It ships inside the binary, and running servers also read the copy on
`main` (cached for six hours), so an entry merged here reaches every instance
without a release.

## MCP apps (`mcp`)

Remote servers only: NeoAgent does not run local MCP processes.

| field | |
|---|---|
| `id`, `name`, `description` | shown in the app |
| `category` | `engineering`, `productivity`, `design`, `finance`, `growth` or `data` |
| `url` | the server's https endpoint |
| `transport` | `streamable-http` or `sse` |
| `auth` | `oauth` (one-click sign-in), `bearer` (the user pastes a token) or `none` |
| `authHint` | what token to create, for `bearer` |
| `docs` | the provider's MCP page |
| `integration` | id of an official integration that already covers the service; the app shows that instead |

## Packages (`packages`)

| field | |
|---|---|
| `kind` | `skills` (folders with a `SKILL.md`) or `plugin` (a repo with `neoagent-plugin.json`) |
| `category` | `automation`, `memory`, `models`, `platform`, `tools`, `voice` or `web` |
| `tier` | `official` (NeoLabs), `verified` (reviewed into this index) or `community` |
| `source` | an https GitHub, GitLab or Codeberg URL, optionally `/tree/<ref>/<path>`; or `builtin:<id>` for a library in `internal/skills/libraries` |
| `stars`, `createdAt`, `updatedAt` | filled by `go run ./registry/refresh`, never by hand |

Every install is scanned before it lands, whatever its tier. See
[docs/skills.md](../docs/skills.md) for the plugin manifest.
