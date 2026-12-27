# Your own NeoAgent integration

`integration.json` describes an API to NeoAgent: how to sign in, which requests
your agent can make and which ones a task can watch. This example talks to an
imaginary shop; change it to fit your API.

1. Edit `integration.json` and `secrets.json`.
2. Zip both. They may sit at the top of the zip or in one folder.
3. In NeoAgent, open **Tools › Add › Upload integration** and pick the zip.
4. Check what it will do, install it, then connect your account.

Upload a zip with the same `name` to update the integration.

Passwords and keys do not belong in `integration.json`. There are two places for
them, both stored encrypted on the server and never shown to your agent:

- `secrets.json`, for values that come with the integration. Use them as
  `{{secrets.client_secret}}`. Delete the file if you need none, and do not pass
  on a zip that still holds yours.
- A field of type `secret` in `integration.json`, for values that are typed when
  you connect an account.

Every setting is explained in the NeoAgent documentation under
"Custom integrations".
