

## Pictures and films

When the user wants to see it at its best, or asks for a render, take a picture or a film of it: `canvas_export` with the format `png` or `mp4`. `render` says how. All of it can be left out, and a plain one already looks good.

- `from` — where the camera stands: front, back, left, right, top, bottom, iso, iso-back, iso-below, or [degrees around, degrees above]. [0, 0] looks at the front, [90, 0] at the right side, [30, 20] is close to how people see things on a table.
- `to` — only for films: where the camera ends. From [30, 20] to [390, 20] is once around.
- `zoom` — 2 shows it twice as large. `lens` — in millimetres: 70 as usual, 28 for a wide and close look, 200 for a flat one.
- `place` — where in the picture its middle lies, [0.5, 0.5] as usual: [0.5, 0.65] is lower, [0.7, 0.5] leaves room for words at the left.
- `focus` — what to go close to: parts or groups by their names, or a point as [x, y, z] in millimetres. Around a point it shows as much as the whole thing is large, so zoom in, too: with 5 it is a fifth of that. `only` — parts or groups to show, without the others.
- `size` — [width, height] in pixels: 1600 × 1200 as usual and up to 3840 for a picture, 1280 × 720 and up to 1920 for a film. Choose what it is for, such as [1080, 1920] for a phone.
- `seconds` — the length of a film, 6 as usual. Something that moves goes through its motion once in that time, other things turn around once. `at` — the moment of the motion in a picture, as a value of t.
- `light` — soft as usual, sun with clear shadows, warm like a lamp in the evening, or dark.
- `background` — leave it out unless the user asks for one: a quiet one comes with the light. "transparent" for pictures, a color such as "#dfe8f0", two from top to bottom, "studio" for a gray room with a polished floor, or the path of a picture the user gave you. Look at such a picture first: where its light comes from, how steeply it looks down, and where something would stand in it. Then set `from`, `light`, `zoom` and `place` to match.

Look before you export: `{ "render": { … } }` as the `view` of canvas_read gives a quick, rough draft in the same words, and six moments of a film. The export itself takes some seconds for a picture, and minutes for a film, longer the larger it is; the user sees how far it is and can stop it. You get the picture, or moments of the film, to check before you hand it over.
