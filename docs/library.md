---
title: Library
sidebar_label: Library
description: Everything your agents made, captured or mentioned in one place, from every chat and every computer.
---

# Library

**The Library lists what your agents made, captured or mentioned, so you find it again without searching through chats.**

Open **Library** in the menu. On a phone it is a tab at the bottom.

## What it shows

| Filter | Entries |
| --- | --- |
| **Images** | Generated pictures, screenshots, pictures from messengers, designs, and image files in a workspace |
| **Files** | Files agents worked on, exports, audio, PDFs, 3D parts and circuit boards, tables and charts from answers |
| **Links** | Links in what agents wrote, and [shared web pages](devices.md#shared-web-pages) |

- **Newest first,** by day, from all agents and computers.
- **One run, one entry.** The screenshots of a run are shown as one, with all of them in the preview.
- **Projects stay tidy.** When a run changes more than 30 files of a folder, the folder is listed instead.
- **Your own files stay out.** Only files that changed while an agent used the computer are listed. Hidden files, `node_modules` and `__pycache__` never are.

## Using it

- **Narrow it.** By kind, by computer, by agent, or with the search for names, folders, links and chat titles. It doesn't search inside files.
- **From one chat.** **Show in Library** in the menu of a chat shows only what came up there.
- **Look.** Pictures, tables, Markdown and text show right away. From there you can download, open, go to the folder, the chat or the [canvas](canvas.md).
- **All files.** Choose a computer to browse its whole workspace.

## Pictures in answers

A picture that an agent puts into its answer is shown right in the message, and a tap enlarges it. It is read from the agent's workspace the same way the Library reads it, so the same rules apply: a computer that is off isn't started, and the message says why a picture is missing. Tap that note to look again.

A picture from the web stays a link until you open it, so no other server learns that you read the message.

## Several computers

The Library works the same for the cloud computer, a sandbox, and every computer of your own with the [desktop app](devices.md#this-device).

- **Files stay where they are.** The Library notes down where a file is, and copies nothing. Opening one reads it from its computer.
- **A computer that is off is never started** for the Library. Its files stay listed and open once it runs again. Pictures, canvases and links are on the server and always open.
- **Your own computer** shows files only with the **Workspace files** permission. A desktop app from before the Library doesn't report which files changed; update it.
- **A deleted file** leaves the list when its computer is on and you look at that part of the list.

## For developers

| Part | Does |
| --- | --- |
| `internal/library` | Merges what its sources have, serves `/api/library`, and notes down which workspace files a run changed (`workspace_files`) |
| `internal/fileview` | Content types, small pictures, and headers that keep a stored file from acting as part of the app |
| `internal/artifacts` | Stored files, each with the agent, run and computer it is from |
| `internal/wiring/library.go` | Lists the sources and connects the computers |
| `flutter_app/lib/main_library*.dart`, `lib/src/library/` | The page, its preview, and the state behind it |
| `flutter_app/lib/main_answer_picture.dart` | A picture of the Library in a message |

- **A new kind of entry** is a type with one method, `Items`, and one line in `newLibrary`. Paging, search, filters and the page stay as they are.
- **The agent loop knows nothing of it.** Tools run in a context that says which run and computer they work for; `internal/artifacts` stores that with a file. When a run ends, each computer it used is asked what changed since.
- **Every computer answers the same request:** `POST /workspace/search` with `changedWithin`, in seconds. It is an age, not a time, so a computer whose clock is wrong answers correctly.
- **Opened files are harmless.** HTML, SVG and anything else that could run scripts is served with a sandbox policy.

| Route | Returns |
| --- | --- |
| `GET /api/library` | A page of entries, narrowed by `kind`, `q`, `agentId`, `device` and `conversationId`, and the user's computers |
| `GET /api/library/series/{id}` | All pictures of an entry that stands for several |
| `GET /api/library/folder?device=&path=` | What is in a folder of a workspace |
| `GET /api/library/file?device=&path=` | A file of a workspace |
| `GET /api/library/named?run=&path=` | The entry of a file as an answer of a run names it: by its path in the workspace of the computer the run used last, or by the address of a stored file |

The event `library:changed` tells the apps that there is something new.

## Related

- [Devices](devices.md): the computers the files are on
- [Canvas](canvas.md): designs, 3D parts and circuit boards
- [Persistence](persistence.md): where stored files and records live
