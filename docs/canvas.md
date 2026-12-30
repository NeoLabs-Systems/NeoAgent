---
title: Canvas
sidebar_label: Canvas
description: How agents build designs and 3D parts beside the chat, and how to add another kind of canvas.
---

# Canvas

**A canvas is a workspace beside the chat: the agent writes its sources, the server builds and measures the result, and the user watches, turns sliders and saves files.**

## Kinds

| Kind | For | Sources | Saves as |
|---|---|---|---|
| `cad` | Real objects with exact measurements, from a bracket to a machine that moves | `model.js` | STL, 3MF, GLB, PNG, parts list as CSV |
| `design` | Anything flat: posters, screens, slides, click-through prototypes | HTML artboards, CSS, SVG, `controls.json` | PNG, PDF, one HTML file |

3D parts are computed in the server itself, with the [Manifold](https://github.com/elalish/manifold) geometry kernel; nothing has to be installed, and there is no STEP export. Pictures of a design, and its PNG and PDF, are drawn by the browser of the user's [cloud computer](runtime-and-tools.md). Without one the design still shows live in the app.

## Using it

- **Open.** Ask for something to look at or hold. The canvas opens beside the chat as soon as the agent starts; on a narrow window it gets a screen of its own. The Windows and Linux apps open it in the browser.
- **Find it again.** The message that built it has a button for it, also while the agent is still at work. The button at the top of the chat lists all canvases of the agent.
- **Minimize or close.** Minimized, a canvas leaves a tab at the edge and comes back as it was, with the same view. Closed, it stays closed until it is opened again.
- **Change it.** Move the controls, type into the texts of a design, or pick a part or an element and mention it in the message field. Every change is a version; older ones can be brought back.
- **In other chats.** In a messenger the agent sends a picture, or the file the user asked for.

## The flow

1. **`canvas_open`** makes a canvas or goes on with one, and returns the guide of its kind.
2. **`canvas_edit`** writes files, replaces exact text or sets controls. The server builds the result and returns measured facts, findings with their line, and a picture. A mistake in the source comes back with its line; the last good version stays on screen.
3. **`canvas_read`** looks again: files, measurements, or another view.
4. **`canvas_export`** saves a file as an artifact, to send with `send_message`.

Facts are measured, never claimed by the model. Findings inform and never block: the agent decides whether a thin wall or an overlapping text is meant to be so.

## Printing

The checks for 3D printing follow Prusa's [Modeling with 3D printing in mind](https://help.prusa3d.com/article/modeling-with-3d-printing-in-mind_164135): walls of whole lines, overhangs, contact with the bed, size, loose pieces. What counts as too thin or too steep depends on the printer, so the model says `printer({ nozzle, overhang, bed })` where the agent knows it; otherwise a 0.4 mm nozzle, 45 degrees and a 256 mm cube apply.

## Code

| Package | Does |
|---|---|
| `internal/canvas` | Storage, versions, builds, access, the page around every canvas, and the agent's tools. It knows no kind. |
| `internal/canvas/cad` | 3D parts. `lib/` is the language of the models, `kernel/` the geometry kernel as WebAssembly, `viewer/` the 3D view. |
| `internal/canvas/design` | Designs. `page/` runs inside the artboards, `viewer/` around them. |
| `internal/wiring/canvas.go` | Lists the kinds and connects them to artifacts, workspaces and the cloud computer. |
| `flutter_app/lib/main_canvas*.dart`, `lib/src/canvas/` | The panel, its tabs, the buttons in messages, and the web view. |

A new kind is a package that implements `canvas.Module` (what it is for, its guide, build, picture, export, viewer) and one entry in `canvasModules`. Tools, storage, versions, page and app stay as they are. Two optional interfaces add changes by hand (`HandEditor`) and keep files of the user that a source names (`Adopter`).

`internal/canvas/cad/kernel/build/build.sh` rebuilds the kernel from pinned versions of Manifold and QuickJS.

## Isolation

- **Models** run in a WebAssembly sandbox with limits on time and memory, without files or network.
- **Designs** run in sandboxed frames under a content policy of their own, without network and without access to the page around them or the session.
- **The page** needs no session: the app trades its own for a ticket that works once, and the page gets a cookie for this one canvas.

## Data

`canvases` holds a canvas, `canvas_versions` its sources and settings, `canvas_runs` the runs that worked on it. Results are built again when needed and not stored. A canvas outlives the chat it was made in; deleting it, or the account, deletes all of it.
