// The model: its parts, and what is measured.
(({ kernel, internal }) => {
  const { Shape, Solid, solids, number, describe, union, controls, checks } = internal;
  const PALETTE = ["#c8a15a", "#5b8f8a", "#8c7ab8", "#c4705a", "#6f8fbf", "#9aa35c"];
  // What things are made of, with the color each has on its own. Plastic takes turns.
  const MATERIALS = { plastic: "", rubber: "#3a3a3d", ceramic: "#f0ebe0", paper: "#efe9dc", wood: "#c0905c", metal: "#a7abb0", glass: "#e6f0ee", glow: "#ffe0b0" };
  const FEW = 12; // parts up to which the gaps between all of them are told
  const MANY = 8; // findings of one kind that are told one by one
  internal.CONTACT = 0.02; // parts less deep in each other than this only touch

  const parts = [], notes = new Map();

  // part names a finished body; a list of bodies is several pieces of the same
  // thing. print turns it, in degrees around x, y and z, the way it should lie on
  // the printer, or is false for what is bought. material is how it looks. motion moves
  // it, see motion.js. A prop is no part of the thing, it only shows how it is used.
  internal.part = function part(name, body, { color, material, print = [0, 0, 0], group = "", motion, prop = false } = {}) {
    if (typeof name !== "string" || !name) throw new TypeError(`part needs a name first, got ${describe(name)}`);
    if (parts.some((p) => p.name === name)) throw new RangeError(`there are two parts named "${name}"`);
    if (body instanceof Shape) throw new TypeError(`part "${name}" is a flat shape: extrude it first`);
    material ??= prop ? "paper" : print === false ? "metal" : "plastic";
    if (!Object.hasOwn(MATERIALS, material)) throw new RangeError(`there is no material ${describe(material)}: use ${Object.keys(MATERIALS).join(", ")}`);
    const start = motion ? internal.pose(motion, 0) : null, pieces = solids([body], "part").map((s) => (start ? s.transform(start) : s));
    if (!pieces.length || pieces.some((s) => s.empty)) throw new RangeError(`part "${name}" is empty: nothing is left of it`);
    const [first] = pieces, volume = first.volume, bought = !prop && print === false, line = internal.line();
    if (pieces.some((s) => Math.abs(s.volume - volume) > 1e-3 * volume)) {
      throw new RangeError(`the bodies of part "${name}" differ: a list is for several pieces of the same thing. Join bodies with union, or name each one`);
    }
    const solid = pieces.length > 1 ? union(pieces) : first;
    if (solid.volume < (pieces.length - 1e-3) * volume) internal.note("overlap", `pieces of "${name}" overlap each other`);
    const own = MATERIALS[material] || PALETTE[parts.filter((p) => !p.bought && !p.prop).length % PALETTE.length];
    const single = ({ handle, bounds }) => ({ handle, box: bounds, triangles: kernel.info(handle)[3] });
    parts.push({
      name, group: String(group), solid, first, pieces: pieces.map(single), count: pieces.length, bought, prop: Boolean(prop), print: print || [0, 0, 0], line, color: color ?? own, material,
      motion, start: start && internal.matrix.back(start), box: solid.bounds,
    });
    return solid;
  };

  // along lists what a straight line through a point meets, from low to high:
  // the lengths in material and the free ones between them.
  Solid.prototype.along = function along(axis, { x = 0, y = 0, z = 0 } = {}) {
    const i = "xyz".indexOf(axis);
    if (i < 0) throw new RangeError(`along takes "x", "y" or "z", got ${describe(axis)}`);
    const { min, max } = this.bounds, from = [number(x, "x"), number(y, "y"), number(z, "z")], to = [...from];
    from[i] = min[i] - 1;
    to[i] = max[i] + 1;
    const hits = kernel.ray(this.handle, [...from, ...to]), out = { solid: [], free: [] };
    for (let k = 1; k < hits.length; k++) (k % 2 ? out.solid : out.free).push(hits[k] - hits[k - 1]);
    return out;
  };

  internal.note = function note(kind, text) {
    const line = internal.line(), key = `${kind}:${line}`, known = notes.get(key);
    if (known) known.count++;
    else notes.set(key, { kind, text, line, count: 1 });
  };

  const round = (v) => Math.round(v * 100) / 100;
  const place = (p) => p.map(round);

  // outline tells the size of one piece and where all of them are.
  internal.outline = ({ first, box, count, bought, prop }) => ({ count, bought, prop, size: place(first.bounds.size), min: place(box.min), max: place(box.max) });

  // measure tells what else is known about a part, and for what is printed how
  // that will go.
  function measure(part) {
    const { name, first, bought, prop, print, line } = part, [volume, area] = kernel.info(first.handle);
    const known = { ...internal.outline(part), volume: round(volume), area: round(area) };
    if (bought || prop) return known;
    const pieces = first.pieces, say = (kind, text) => notes.set(`${kind}:${name}`, { kind, text: `"${name}" ${text}`, line, count: 1 });
    if (pieces.length > 1) {
      const loose = pieces.map((p) => p.bounds).slice(0, 4).map((b) => `${place(b.size).join(" x ")} at (${place(b.center).join(", ")})`);
      say("loose-pieces", `is ${pieces.length} separate pieces that do not touch: ${loose.join("; ")}`);
    }
    return { ...known, pieces: pieces.length, ...internal.printing(first.rotate(...print).drop(), say) };
  }

  // worstFirst tells the deepest of many findings and counts the rest.
  function worstFirst(kind, found, text) {
    found.sort((p, q) => q.depth - p.depth).slice(0, MANY).forEach((f) => {
      notes.set(`${kind}:${f.a.name}:${f.b.name}`, { kind, text: text(f), line: f.b.line, count: 1 });
    });
    if (found.length > MANY) notes.set(`${kind}:more`, { kind, text: `${found.length - MANY} more pairs of parts do so too`, line: 0, count: 1 });
  }

  // compare finds parts that share space, which nothing real can, and the gaps
  // between parts that are close.
  function compare() {
    const few = parts.length <= FEW, near = few ? 5 : 0, pairs = [], overlaps = [];
    parts.forEach((a, i) => parts.slice(i + 1).forEach((b) => {
      if (internal.apart(a.box, b.box, near)) return;
      const hit = internal.meet(a, b);
      if (hit.depth > internal.CONTACT && hit.volume > 0.01) {
        overlaps.push({ a, b, ...hit });
        pairs.push({ a: a.name, b: b.name, overlap: round(hit.volume) });
      } else if (few) {
        const gap = kernel.gap(a.solid.handle, b.solid.handle, near);
        if (gap < near) pairs.push({ a: a.name, b: b.name, gap: round(gap) });
      }
    }));
    worstFirst("overlap", overlaps, (f) => `"${f.a.name}" and "${f.b.name}" overlap by ${round(f.volume)} mm³`);
    const known = (a, b) => overlaps.find((f) => f.a === a && f.b === b)?.depth ?? 0;
    worstFirst("clash", internal.clashes(parts, known), (f) => `"${f.a.name}" and "${f.b.name}" run into each other at t = ${round(f.t)}, by ${round(f.volume)} mm³`);
    return few ? pairs : [];
  }

  // report hands the meshes of the parts to the host, with what is known.
  internal.report = function report(facts, more) {
    if (parts.every((p) => p.prop)) throw new Error('the model has no part: name each finished body with part("name", body)');
    let meshes = 0;
    const out = parts.map(({ name, group, solid, first, count, color, material, print, line, pivot, poses }, i) => {
      const runs = kernel.emit(solid.handle), origins = [], mesh = meshes++;
      for (let k = 0; k < runs.length; k += 2) {
        const made = internal.origins.get(runs[k]);
        origins.push({ from: runs[k + 1], what: made?.what ?? "", line: made?.line ?? 0 });
      }
      if (count > 1) { kernel.emit(first.handle); meshes++; }
      return { name, group, color, material, line, print, origins, pivot, poses, mesh, single: meshes - 1, ...facts[i] };
    });
    return JSON.stringify({ controls, parts: out, ...more });
  };

  // finish measures the parts.
  internal.finish = function finish() {
    const facts = parts.map(measure), pairs = compare(), frames = internal.frames(parts);
    const motion = frames ? { ...internal.cycle, frames } : undefined;
    return internal.report(facts, { pairs, motion, checks, notes: [...notes.values()] });
  };

  internal.parts = parts;
  globalThis.part = internal.part;
})(globalThis);
