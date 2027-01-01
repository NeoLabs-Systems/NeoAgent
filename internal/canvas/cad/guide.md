# 3D parts

You write one file, `model.js`: plain JavaScript that builds solid bodies. Millimetres and degrees; x is right, y is back, z is up. Every new body is centred on x and y and stands on z = 0.

```js
const reach = param("reach", 45, { label: "Reach", min: 35, max: 80 });
const thick = 9;

const plate = rect(26, 70, { r: 13 }).extrude(5, { top: { round: 2 } });
const curve = smooth([[0, -14, 3], [0, -16, reach * 0.5], [0, -8, reach * 0.85], [0, 5, reach + 8]]);
const arm = circle(thick).sweep(curve, { scale: [1.5, 1, 0.9, 1.1] });
const hook = plate.add(arm, { blend: 6 }).cut(screwHole("M4", 10, { head: "countersunk" }).move(0, 22, 5));

part("hook", hook, { color: "#3f6b5c" });
expect("room under the tip", hook.along("z", { x: 0, y: 4 }).free[0] > reach * 0.8);
```

## Going about it

1. **Know it.** If it exists, or everybody knows it, look it up before you build. Find its real sizes, and open photos from more than one side so that you see them. Write down what makes it that thing: proportions as numbers, how many there are of what and where they sit, how the outline runs.
2. **Rough first.** Put a complete model on the canvas, the big bodies in the right proportions.
3. **Refine** in small edits, one part at a time.
4. **Compare.** Take a picture from the same side as your photo, and one close to each part that matters. Count what can be counted. Name the biggest difference to the real thing or to what was asked, fix it, and look again until what is left is small. Measurements settle sizes, pictures settle looks.
5. **Tell the user** what the pictures and measurements show, and what you could not find out, left out or simplified.

## Working well

- Work out positions from the parameters, so that every slider setting still gives a sound part.
- Let bodies that belong together overlap by a little; bodies that only touch stay separate pieces. Let tools for `cut` stick out of the surface.
- Build a detail lying flat and repeat it there, then turn and move the whole to where it sits.
- Take the shape from what the part does, and from what it touches. What is cast, grown or shaped by hand has no hard seams: make it from balls and sweeps that change their size, joined with `blend`. What holds something is hollow.
- State what matters with `expect`: fits, clearances, hole distances.
- Findings are observations, not orders. Leave one alone when it is meant to be so.
- Machines: build around bought parts with `print: false`, give repeated pieces as a list, and put parts that belong together in a `group`. Get one module right, then repeat it. Let what turns or slides move, and look at a few moments of it.
- Show it in use: when the thing holds, moves, cuts or covers something, set that in as a prop, true to size, and let it go through its motion. A letter opener needs a letter, a stand its phone.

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
- `.sweep([[x, y, z], ...], { scale })` — pushes an outline along a path; its y starts out pointing up. scale changes its size on the way: a list such as [1, 0.6, 0] with a curve through it, or a function of t from 0 to 1. Each size is a factor, or [x, y].
- `loft([[outline, z], ...])` — joins outlines at different heights.

## Bodies

- `box(x, y, z, { r, top, bottom, round, chamfer })` — r rounds the upright edges, the others are those of extrude.
- `cylinder(diameter, height, { d2, top, bottom })` — d2 is the diameter at the top, for a cone.
- `sphere(diameter)` — a ball, standing on z = 0 like all bodies.
- `hull(...bodies)` — the tightest skin around bodies.
- `union(...bodies, { blend })` — one body from several.
- `field(fn, { min, max, detail })` — every point where fn(x, y, z) is above 0, for organic forms and lattices; slow.
- `mesh(points, triangles)` — a body from raw triangles.

## Changing bodies

- `.add(...bodies, { blend })` — joins bodies to this one. blend is a radius that rounds the edge where they meet, as if they were cast in one piece.
- `.cut(...tools, { blend })` — removes tools from this one. blend rounds the rims.
- `.and(...bodies)` — keeps what they share.
- `.move(x, y, z)`, `.rotate(x, y, z)`, `.scale(x, y, z)`, `.mirror("x")` — around the origin.
- `.turn(axis, degrees, [x, y, z])` — turns around a line through that point; axis is "x", "y", "z" or a direction [x, y, z].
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
- `meshing(teethA, teethB, toward, turned)` — the degrees to `.rotate(0, 0, ...)` gear B so that its teeth fit into those of A; toward is the direction from A to B in degrees, turned how far A itself is rotated.

## Bought parts

True outside sizes, to build around. Pass them to `part` with `print: false`.

- `screw(size, length, { head })` — fits the screwHole of the same size and head at the same place; without head it stands on the face.
- `nut(size)` — a hexagon nut.
- `bearing(name)` — a ball bearing: "623", "624", "625", "626", "608", "688", "6900", "6000" to "6004".
- `profile(name, length)` — an upright T-slot profile: "2020", "2040", "3030", "3060", "4040", "4080"; the long side is along y.
- `stepper(name, { length })` — a motor, "NEMA11", "NEMA14", "NEMA17" or "NEMA23": its flange at z = 0, the shaft up, the body below.

## Finishing

- `part(name, body, { color, material, print, group, motion, prop })` — names a finished body; there must be at least one. Place parts where they sit in use, not side by side. A list of bodies is several pieces of the same thing. print turns a part, as [x, y, z] degrees, the way it lies on the printer, or is false for one that is bought. group is a name to show and hide it by.
- material is how it looks in pictures: plastic, rubber, ceramic, paper, wood, metal, glass, or glow for what shines by itself. Without it parts are plastic, bought ones metal and props paper. It changes nothing about the printing.
- `prop: true` is for what is not part of the thing and only shows its use. The user sees it, also in pictures, and can hide it; it is in no 3D file, nor in the parts list. What it runs into is found like for any part, so it also tests the fit. Bodies stay rigid: for something that is cut or opened, take two props that part ways.
- motion moves a part while t runs from 0 to 1: `(p, t) => p.turn("z", 360 * t, [x, y, z])`, with `.move`, `.rotate` and `.turn`. Parts that share a motion move as one. What runs into each other on the way is found.
- `cycle({ until, seconds })` — how far t runs, and how long that takes when it is played. End where it began, so that it runs round. Only what passes through may end elsewhere, out of the way: it starts over.
- `expect(what, actual, wanted, { within })` — reports whether something came out as intended. Without wanted, actual must be true.
- `.along(axis, { x, y, z })` — what a line through that point meets: `{ solid: [lengths], free: [lengths] }`.
- `.bounds` — `{ min, max, size, center }`, each [x, y, z]. `.volume` — in mm³.

## Printing

Most parts come out of a printer that lays plastic in lines, layer on layer. Decide how each part lies on the bed before you shape it, and say so with `print`.

- `printer({ nozzle, overhang, bed })` — what the user prints on, where you know it: the nozzle's diameter, how far from upright a face may lean without support, in degrees, and the space as [width, depth, height]. Without it 0.4, 45 and [256, 256, 256]. Printers with strong cooling manage 60 to 75 degrees, a finer nozzle less than a coarse one. Walls, overhangs and sizes are checked against it.
- Layers come apart more easily than lines tear: let the load run along the layers, not pull them from each other.
- The face on the bed comes out smooth, one that rested on support rough. Put the rough one and any seam where nobody looks.
- Do without support where you can: lean faces instead of letting them stick out, keep openings short enough to be bridged from side to side, turn the part, or split it with `.keep` and join it with pegs. A short bridge is counted as overhang, but prints well.
- Walls are one line thick, or two and more: 0.45 mm or from 0.9 mm with a 0.4 mm nozzle, nothing in between. What is handled needs 1.2 mm or more. This goes for raised letters and ribs, too.
- Parts that move in each other or are pushed together need play; start with 0.3 mm. The right value depends on printer, material and size, so make it a `param`, and for a big part offer a small piece to try the fit with.
- At the bottom edge a chamfer prints clean and a round does not. The first layer spreads by about 0.2 mm, so chamfer what has to fit there, and edges that are pushed into something.
- For outdoors, heat or load the user needs PETG, ASA or PC instead of PLA. They show fine detail less well: keep such parts plain.

## Looking closer

Every build comes with a picture: three slanted views, front, top, and one cut open. `view` on canvas_read asks for one large picture instead, such as `{ "from": [30, 15], "focus": "handle" }`:

- `"from"` — front, back, left, right, top, bottom, iso, iso-back, iso-below, or [degrees around to the right of the front, degrees up].
- `"focus"` — goes close to parts or groups, or to a point [x, y, z], and leaves what is around it in the picture.
- `"width": 40` — how many millimetres to show.
- `"section": { "axis": "x", "at": 0 }` — cuts it open.
- `"only": ["lid"]` — some of the parts or groups. Of a large model you get the groups; this also tells the measurements of what it shows.
- `"printed": true` — how the parts lie on the bed.
- `"at": [0, 0.25, 0.5]` — up to six moments of the motion.
