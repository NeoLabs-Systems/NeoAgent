# Questions

When the agent needs something only the user can settle, it asks with `ask_user`: a small UI described in [A2UI](https://a2ui.org) v1.0. The app renders it; chats get it as buttons or a poll; a call speaks it. Whatever way the person answers becomes their next message, and the next run starts from it.

## The flow

1. **Ask.** The model calls `ask_user` with A2UI components and a data model. The server gives the surface its id and catalog, checks it, and stores it as the open question of its conversation or chat (`ui_surfaces`). A question still open there is passed over.
2. **End the turn.** A successful ask is the run's answer (`endsTurn` on the tool). The final delivery carries the surface: `run:complete` and the stored history get its `createSurface` message; a chat gets it as an interaction; a call hears the question.
3. **Answer.** Any of these closes the question and takes it down everywhere:
   - a tap in the app: the client sends the renderer's `action` and data model with `agent:run`; the server writes the answer from the surface itself;
   - a button press or poll vote in a chat: the answer goes into the inbound pipeline as the person's message;
   - a typed message in the chat: a typed option counts as picking it, anything else is the answer in their own words. The poll or buttons are deleted either way.
4. **Continue.** The answer arrives as a normal user message (with `metadata.a2ui`), so steering, history and memory work as for any message. `a2ui:resolved` tells the clients, and the stored question shows as answered after a reload.

## Code

| Package | Does |
|---|---|
| `internal/a2ui` | The protocol only. The published v1.0 schemas and basic catalog are embedded in `spec/v1_0/`; validation runs against them, and the catalog document says which components exist, which properties name children, and which are interactive (`Checkable`). A surface reduces to a `Form`: its text, inputs and buttons. |
| `internal/surfaces` | Open questions: storage, the asking guard, the surface as a chat interaction, and every answer path. |
| `internal/messaging` | `Interaction` and the optional `Interactor` capability adapters implement; approvals and questions both use it. |
| `internal/agent/ask.go` | Makes a surface the run's question; final delivery carries it. |
| `flutter_app/lib/features/a2ui` | Renders a surface with `a2ui_flutter` and the basic catalog. |

Upgrading A2UI means replacing the files in `internal/a2ui/spec/v1_0/` and bumping `a2ui_core`/`a2ui_flutter`. The tool description lists the catalog's components from the embedded file (`{{a2ui.catalog}}` in `definitions.json`).

## In chats

A surface that reduces to one choice (one choice input with one button, or a few buttons) becomes tappable options; anything else is sent as its text and answered by writing. Only the person the run answered (or the account holder) can answer in a group.

| Platform | One choice | Several choices | Taken down by |
|---|---|---|---|
| Telegram | Inline buttons | Native poll | Deleting it |
| WhatsApp | Poll | Poll; the selection counts once it has stayed unchanged for 15 seconds | Revoking it (WhatsApp shows "deleted") |
| Discord | Buttons | Select menu | Deleting it |
| Slack | Buttons | Multi-select menu | Deleting it |
| Others | Text with numbered options | Same, comma-separated | — |

Slack sends button presses to the app's interactivity request URL; set it to the same `/api/messaging/webhook/slack` address as the Events API, or presses go nowhere (typed answers still work).

A component a chat cannot ask, such as a hidden password field, makes `ask_user` fail outside the app, so the model asks another way.

## Asking less

The model is told to ask only when the answer changes what it does, and to fill each input in with its own choice (or mark the button it would press as `primary`) so the person can just confirm. `internal/surfaces/guard.go` then turns a question down, from stored answers only:

- **Same question again.** Answered in this conversation in the last 24 hours, and not cleared with `/new` since: the earlier answer goes back to the model.
- **Suggestions taken.** The person took the agent's suggestion the last 3 times it asked: the model decides with its suggestion and says what it chose. It can still ask in its reply when a wrong choice would be costly. One different answer resets this.

A declined question is guidance for the model, not a failure, so the run simply goes on.
