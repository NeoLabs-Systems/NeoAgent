---
title: Canvas
sidebar_label: Canvas
description: How agents build designs, 3D parts and circuit boards beside the chat, and how to add another kind of canvas.
---

# Canvas

**A canvas is a workspace beside the chat: the agent writes its sources, the server builds and measures the result, and the user watches, turns sliders and saves files.**

## Kinds

| Kind | For | Sources | Saves as |
|---|---|---|---|
| `cad` | Real objects with exact measurements, from a bracket to a machine that moves | `model.js` | STL, 3MF, GLB, PNG, MP4, parts list as CSV |
| `pcb` | Circuit boards with two layers of copper, ready for a manufacturer | `board.js`, `<part>.part.json` | Gerber and drill files as ZIP, parts list and placement as CSV, GLB, PNG, MP4 |
| `design` | Anything flat: posters, screens, slides, click-through prototypes | HTML artboards, CSS, SVG, `controls.json` | PNG, PDF, one HTML file |

3D parts are computed in the server itself, with the [Manifold](https://github.com/elalish/manifold) geometry kernel; nothing has to be installed, and there is no STEP export. Circuit boards are placed, routed, checked and drawn there too, without KiCad or any other program. Pictures of a design, and its PNG and PDF, are drawn by the browser of the user's [cloud computer](runtime-and-tools.md), or, with `TERMINAL_ENV=host`, by the Chromium or Chrome installed on the server. Without one the design still shows live in the app.

## Using it

- **Open.** Ask for something to look at or hold. The canvas opens beside the chat as soon as the agent starts; on a narrow window it gets a screen of its own. The Windows and Linux apps open it in the browser.
- **Watch it grow.** While the agent is at work, the canvas shows a blurred impression of what is written so far: parts, blocks and components appear one after the other. It turns sharp, and the controls and files appear, when the agent is done. Older versions stay within reach meanwhile.
- **Find it again.** The message that built it has a button for it, also while the agent is still at work. The button at the top of the chat lists all canvases of the agent, and the [Library](library.md) those of all agents.
- **Minimize or close.** Minimized, a canvas leaves a tab at the edge and comes back as it was, with the same view. Closed, it stays closed until it is opened again.
- **See it in use.** 3D designs come with what they are for, such as a letter that runs through a letter opener. It can be hidden like any part, is in pictures, and never in STL, 3MF, GLB or the parts list. In a model these are parts with `prop: true`.
- **Get a picture or a film of it.** Ask the agent for a render, or choose Picture or Video where files are saved: that one is taken from where you look at it, with the parts you see. The canvas shows how far it is and can stop it. Then **Open render** shows it in full, also while the agent is still at work, with the earlier ones to leaf through. The file is in the [Library](library.md), too.
- **Change it.** Move the controls, type into the texts of a design, or pick a part or an element and mention it in the message field. Every change is a version; older ones can be brought back.
- **In other chats.** In a messenger the agent sends a picture, or the file the user asked for.

## The flow

1. **`canvas_open`** makes a canvas or goes on with one, and returns the guide of its kind.
2. **`canvas_edit`** writes files, replaces exact text or sets controls. The server builds the result and returns measured facts, findings with their line, and a picture. A mistake in the source comes back with its line; the last good version stays on screen.
3. **`canvas_read`** looks again: files, measurements, or another view. A 3D part can be seen from any angle, close to one of its parts, cut open, or at a moment of its motion.
4. **`canvas_export`** saves a file as an artifact, to send with `send_message`. With a picture or a film, the agent gets to see the result before it hands it over.

**Drafts.** The model writes a `canvas_edit` bit by bit. About once a second the agent engine hands over what is there (`ai.CallWatcher`), and the module builds it with `Source.Draft` set: quickly, without checks, leaving out what is only half written. This happens only while somebody has the canvas open, and nothing of it is stored. A canvas is unfinished from the first change of a run until every run that works on it has ended.

Facts are measured, never claimed by the model. Findings inform: the agent decides whether a thin wall or an overlapping text is meant to be so. Only a circuit board with something open gets no files for the manufacturer.

The guide for 3D parts asks the agent to look at photos of what it copies before it builds, and to compare the result from the same side before it calls it done.

## Round shapes

Bodies can be joined and cut with `blend`, a radius that rounds the edge where they meet, as on a cast part. `internal/canvas/script/kernel/build/seam.h` works out where a ball of that radius cannot get; everything else of the bodies stays exact. An outline can change its size while it is swept along a path, for handles, horns and limbs.

## Pictures and films

3D parts and circuit boards can be rendered as a picture (PNG) or a film (MP4, H.264 without sound). The server follows the light itself, on the processor: no Blender, no graphics card, no ffmpeg and no cloud computer. The agent describes a render in a few words, which [`photo/guide.md`](https://github.com/NeoLabs-Systems/neoagent/blob/main/internal/canvas/photo/guide.md) explains to it:

| Word | Means |
|---|---|
| `from`, `to` | Where the camera stands, and in a film where it ends |
| `zoom`, `lens`, `place`, `focus`, `only` | What is in the picture, how large and where |
| `size`, `seconds`, `at` | Pixels, length of a film, moment of a motion |
| `light` | `soft`, `sun`, `warm` or `dark` |
| `background` | Left out, a quiet one that fits the light. Otherwise `transparent` (pictures only), one color or two, `studio`, or a picture of the user |

- **Materials.** In a model, `part(…, { material: "wood" })` says what a part is made of, which changes only how it looks. Without it, parts look like plastic, and bought ones like metal.
- **Motion.** A model that moves goes through its motion once in a film. Anything else turns around once, unless `to` says otherwise.
- **Drafts.** `canvas_read` with the view `{ "render": { … } }` takes a rough picture in a moment, or six moments of a film.
- **Time.** A picture takes seconds to a minute, a film minutes, depending on its size and the server. Renders take turns and leave at least a quarter of the processors free, as far as there is more than one. After 20 minutes one is given up; a film that would take longer says so after its first pictures.
- **Limits.** Up to 3840 pixels a side for pictures and 1920 for films. No sound, and no video as a background.

## Printing

The checks for 3D printing follow Prusa's [Modeling with 3D printing in mind](https://help.prusa3d.com/article/modeling-with-3d-printing-in-mind_164135): walls of whole lines, overhangs, contact with the bed, size, loose pieces. What counts as too thin or too steep depends on the printer, so the model says `printer({ nozzle, overhang, bed })` where the agent knows it; otherwise a 0.4 mm nozzle, 45 degrees and a 256 mm cube apply.

## Circuit boards

The agent writes which parts there are, what connects them and what matters about where they stand. The server finds the smallest layout that keeps to it, and runs five stages of checks at every build:

| Stage | Looks at |
|---|---|
| `datasheet` | Every number, pin and pad of a part has a page and a quote, and both are found in the PDF of the manufacturer. |
| `circuit` | Limits, logic levels, supplies, currents, heat, open pins, and what the datasheets ask for around a part. |
| `situations` | Voltages over time when a cable is plugged in, at start-up, when the load jumps, and in a short circuit. |
| `layout` | Every connection, distance, width and hole, measured on the finished copper by code that did not make it. |
| `files` | The Gerber and drill files, read back and compared with the design. |

- **A stage that looked at nothing has not passed.** What a datasheet leaves open is a gap, and a gap keeps a board from being made just like a fault.
- **Reasons, not switches.** The agent can accept a finding with a reason, which stays visible. Proof from datasheets and the finished files have no exceptions.
- **Parts.** The library in `internal/canvas/pcb/parts/library` holds proven records. For any other part the agent saves the PDF in the workspace and writes a record; the canvas keeps a copy of the PDF.

**Limits.** Two layers, parts on the front, no BGA, radio only as a certified module, no fast signals beyond USB at full speed. No mains, nothing above 60 V, nothing medical, nothing safety-relevant in vehicles. Diodes, transistors and switching regulators in a supply are checked for limits, but not followed over time. The checks replace no measurement: order a few boards first, and power them up with a limited current.

## Code

| Package | Does |
|---|---|
| `internal/canvas` | Storage, versions, builds, access, the page around every canvas, and the agent's tools. It knows no kind. |
| `internal/canvas/script`, `render`, `gltf`, `wasm`, `parallel` | What kinds share: scripts in a sandbox with the geometry kernel, pictures of solid bodies without a browser, 3D files, and work on all processors whose crash fails one build and not the server. |
| `internal/canvas/studio`, `video`, `photo` | Renders: `studio` follows the light through a set of bodies, `video` turns pictures into an MP4 file, and `photo` connects both with the words of the agent. |
| `internal/canvas/cad` | 3D parts. `lib/` is the language of the models, `viewer/` the 3D view. |
| `internal/canvas/pcb` | Circuit boards, see below. |
| `internal/canvas/design` | Designs. `page/` runs inside the artboards, `viewer/` around them. |
| `internal/wiring/canvas.go` | Lists the kinds and connects them to artifacts, workspaces and the cloud computer. |
| `flutter_app/lib/main_canvas*.dart`, `lib/src/canvas/` | The panel, its tabs, the buttons in messages, and the web view. |

A new kind is a package that implements `canvas.Module` (what it is for, its guide, build, picture, export, viewer) and one entry in `canvasModules`. Tools, storage, versions, page and app stay as they are. Two optional interfaces add changes by hand (`HandEditor`) and keep files of the user that a source names (`Adopter`).

A kind whose things can be photographed describes them as a `photo.Thing` (bodies, materials and how they move) and gets all formats, words and the guide from `photo`.

`internal/canvas/script/kernel/build/build.sh` rebuilds the kernel from pinned versions of Manifold and QuickJS, `internal/canvas/video/build/build.sh` the encoder from a pinned version of [minih264](https://github.com/lieff/minih264).

Inside `internal/canvas/pcb` each package does one thing, and those that check import none of those that make:

| Package | Does |
|---|---|
| `source`, `parts`, `units` | Read `board.js` and the records of parts. |
| `board`, `geom`, `verdict` | The design, the layout, the geometry of copper, and what a check says. |
| `datasheet` | Reads PDFs and proves records with them. |
| `circuit`, `situations` | Analyse the circuit, and simulate it over time. |
| `layout`, `ink`, `fab` | Make the layout, the print on the board, and the files. |
| `drc`, `readback` | Check the layout and the files. |
| `look`, `viewer/` | Pictures, 3D models and the view beside the chat. |

After a change to the layout engine or to an example, `go test ./internal/canvas/pcb/pcbtest -update` stores the layouts again that the tests of the other packages use.

Tests that only compute skip the race detector with `canvastest.SkipUnderRace`; run `go test ./internal/canvas/...` without `-race` too, as CI does.

## Isolation

- **Models and boards** run in a WebAssembly sandbox with limits on time and memory, without files or network. Datasheets are read in one of their own.
- **Designs** run in sandboxed frames under a content policy of their own, without network and without access to the page around them or the session.
- **The page** needs no session: the app trades its own for a ticket that works once, and the page gets a cookie for this one canvas.

## Data

`canvases` holds a canvas, `canvas_versions` its sources and settings, `canvas_runs` the runs that worked on it, and `canvas_renders` its pictures and films, whose files are artifacts. Other results are built again when needed and not stored. A canvas outlives the chat it was made in; deleting it, or the account, deletes all of it. Files saved from a canvas stay in the library when only the canvas is deleted.
