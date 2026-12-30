# 3D parts

You write one file, `model.js`: plain JavaScript that builds solid bodies. Millimetres and degrees; x is right, y is back, z is up. Every new body is centred on x and y and stands on z = 0.

```js
const width = param("width", 60, { label: "Width", min: 30, max: 120 });
const wall = param("wall", 2.4, { label: "Wall", min: 1.2, max: 5, step: 0.2 });
const floor = 3.6;

const outer = box(width, 40, 25, { r: 5, bottom: { chamfer: 0.6 } });
const inner = box(width - 2 * wall, 40 - 2 * wall, 25, { r: 5 - wall }).move(0, 0, floor);
const tray = outer.cut(inner, screwHole("M4", 10, { head: "countersunk" }).move(0, 0, floor));

part("tray", tray);
expect("inner width", tray.along("x", { z: 15 }).free[0], width - 2 * wall);
```

## Working well

- Get a rough complete model on the canvas first, then refine it in small edits.
- Work out positions from the parameters, so that every slider setting still gives a sound part.
- Let bodies that belong together overlap by a little; bodies that only touch stay separate pieces. Let tools for `cut` stick out of the surface.
- State what matters with `expect`: fits, clearances, hole distances. Say it is done once the current version is built, its expectations hold and you have read its measurements.
- Findings are observations, not orders. Leave one alone when it is meant to be so.
- Printing: walls from 1.2 mm, 0.2 mm play for a push fit and 0.3 to 0.4 mm for parts that move, no overhang past 45 degrees without support, a chamfer rather than a round at the bottom edge. Use `print` to say how a part lies on the bed.
- Not everything here is a round-edged box. Take the shape from what the part does, and from what it touches.

## Controls

- `param(name, default, { label, min, max, step, unit, options, group })` — returns the value the user has set. The default decides the control: number, true/false, "#rrggbb", text, or one of `options`. Offer the few settings a person would want to change.

## Flat outlines

- `rect(x, y, { r })` — a rectangle, with corner radius r.
- `circle(diameter)` — a circle.
- `slot(length, width)` — a rectangle with round ends, along x.
- `ngon(sides, across)` — a regular polygon, measured across its flats.
- `polygon([[x, y], ...])` — any outline; more lists of points are holes.
- `stroke([[x, y], ...], width)` — a line with a width and round ends.
- `text(content, { size, bold })` — a line of text; size is the height of a capital.
- `smooth(points, { closed })` — a curve through points, for polygon, stroke and sweep.
- Outlines have `.add(...)`, `.cut(...)`, `.and(...)`, `.move(x, y)`, `.rotate(deg)`, `.scale(x, y)`, `.mirror("x")`, `.offset(by, { corners })`, `.round(radius)`, `.area`, `.bounds`.

## From outline to body

- `.extrude(height, { top, bottom, round, chamfer, twist, taper })` — pulls an outline up. top and bottom each take `{ round: r }` or `{ chamfer: c }`; round and chamfer do both edges.
- `.revolve(degrees)` — turns an outline around the z axis; its x is the distance from the axis, its y the height.
- `.sweep([[x, y, z], ...])` — pushes an outline along a path; its y starts out pointing up.
- `loft([[outline, z], ...])` — joins outlines at different heights.

## Bodies

- `box(x, y, z, { r, top, bottom, round, chamfer })` — r rounds the upright edges, the others are those of extrude.
- `cylinder(diameter, height, { d2, top, bottom })` — d2 is the diameter at the top, for a cone.
- `sphere(diameter)` — a ball, standing on z = 0 like all bodies.
- `hull(...bodies)` — the tightest skin around bodies.
- `union(...bodies)` — one body from several.
- `field(fn, { min, max, detail })` — every point where fn(x, y, z) is above 0, for organic forms and lattices; slow.
- `mesh(points, triangles)` — a body from raw triangles.

## Changing bodies

- `.add(...bodies)` — joins bodies to this one.
- `.cut(...tools)` — removes tools from this one.
- `.and(...bodies)` — keeps what they share.
- `.move(x, y, z)`, `.rotate(x, y, z)`, `.scale(x, y, z)`, `.mirror("x")` — around the origin.
- `.onto(other, side, { x, y, sink })` — sets this body on the top, bottom, front, back, left or right of another.
- `.drop()` — sets it down on z = 0.
- `.hollow(wall, { open })` — leaves a wall; open is the side without one, false for none.
- `.keep(side, at)` — cuts at a plane and keeps what is above, below, left, right, before or behind it.
- `.bend((x, y, z) => [x, y, z], { detail })` — moves every point.
- `.slice(z)`, `.shadow` — the outline at a height, and seen from above.
- `grid(columns, rows, dx, dy, body)`, `ring(count, diameter, body)` — repeat a body, or what a function of the index returns.

## Hardware

Sizes are "M2", "M2.5", "M3", "M4", "M5", "M6", "M8", "M10". The holes are tools for `cut`: they start at z = 0 and go down, so move them to the height of the face.

- `hole(diameter, depth, { chamfer })` — a plain hole.
- `screwHole(size, depth, { head, nut })` — a clearance hole; head is "cap" or "countersunk", nut adds a nut trap at the far end.
- `insertHole(size)` — a hole for a heat-set insert.
- `thread(size, length, { inside, pitch, play })` — a real thread; inside is the tool for a nut.
- `gear({ teeth, module, width, bore, helix })` — a spur gear; two run at a distance of module * (teethA + teethB) / 2.

## Finishing

- `part(name, body, { color, print })` — names a finished body; there must be at least one. Place parts where they sit in use, not side by side. print turns a part, as [x, y, z] degrees, the way it lies on the printer.
- `expect(what, actual, wanted, { within })` — reports whether something came out as intended. Without wanted, actual must be true.
- `.along(axis, { x, y, z })` — what a line through that point meets: `{ solid: [lengths], free: [lengths] }`.
- `.bounds` — `{ min, max, size, center }`, each [x, y, z]. `.volume` — in mm³.

## Looking closer

Every build comes with a picture: three slanted views, front, top, and one cut open. `view` on canvas_read asks for one large picture instead: `{ "from": "front" }` (front, back, left, right, top, bottom, iso, iso-back, iso-below), with `"section": { "axis": "x", "at": 0 }` to cut it open, `"only": ["lid"]` for some of the parts, or `"printed": true` for how they lie on the bed.
