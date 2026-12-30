// The model: its controls, its parts, what it promises, and what is measured.
(({ kernel, internal }) => {
  const { Shape, Solid, solids, number, describe, union } = internal;
  const PALETTE = ["#c8a15a", "#5b8f8a", "#8c7ab8", "#c4705a", "#6f8fbf", "#9aa35c"], METAL = "#a7abb0";
  const THIN = 0.8; // two lines of a 0.4 mm nozzle
  const STEEP = 0.72; // just past 45 degrees
  const BED = 256;
  const FEW = 12; // parts up to which the gaps between all of them are told
  const MANY = 8; // findings of one kind that are told one by one
  internal.CONTACT = 0.02; // parts less deep in each other than this only touch

  const controls = [], parts = [], checks = [], notes = new Map();

  // param is a control the user can change. Its default says what kind it is: a
  // number, true or false, a "#rrggbb" color, one of options, or a text.
  internal.param = function param(name, value, { label, min, max, step, unit, options, group } = {}) {
    if (typeof name !== "string" || !name) throw new TypeError(`param needs a name first, got ${describe(name)}`);
    if (controls.some((c) => c.name === name)) throw new RangeError(`there are two params named "${name}"`);
    const control = { name, label: label ?? name, default: value, group };
    if (options) {
      control.type = "choice";
      control.options = options;
      if (!options.includes(value)) throw new RangeError(`the default of param "${name}" is not one of its options`);
    } else if (typeof value === "number") {
      control.type = "number";
      control.min = min ?? Math.min(0, value * 2);
      control.max = max ?? Math.max(0, value * 2);
      control.step = step ?? (Number.isInteger(value) ? 1 : 0.1);
      control.unit = unit ?? "mm";
      if (!(control.min < control.max)) throw new RangeError(`param "${name}" needs a min below its max`);
    } else if (typeof value === "boolean") {
      control.type = "switch";
    } else if (typeof value === "string") {
      control.type = /^#[0-9a-f]{6}$/i.test(value) ? "color" : "text";
    } else {
      throw new TypeError(`the default of param "${name}" must be a number, text or true/false, got ${describe(value)}`);
    }
    control.value = accept(control, internal.values[name]);
    controls.push(control);
    return control.value;
  };

  // accept takes a value the user set if the control still allows it.
  function accept(control, set) {
    if (set === undefined || set === null || typeof set !== typeof control.default) return control.default;
    if (control.type === "number") return Math.min(control.max, Math.max(control.min, set));
    if (control.type === "choice") return control.options.includes(set) ? set : control.default;
    if (control.type === "color") return /^#[0-9a-f]{6}$/i.test(set) ? set : control.default;
    return typeof set === "string" ? set.slice(0, 200) : set;
  }

  // part names a finished body; a list of bodies is several pieces of the same
  // thing. print turns it, in degrees around x, y and z, the way it should lie on
  // the printer, or is false for what is bought. motion moves it, see motion.js.
  internal.part = function part(name, body, { color, print = [0, 0, 0], group = "", motion } = {}) {
    if (typeof name !== "string" || !name) throw new TypeError(`part needs a name first, got ${describe(name)}`);
    if (parts.some((p) => p.name === name)) throw new RangeError(`there are two parts named "${name}"`);
    if (body instanceof Shape) throw new TypeError(`part "${name}" is a flat shape: extrude it first`);
    const start = motion ? internal.pose(motion, 0) : null, pieces = solids([body], "part").map((s) => (start ? s.transform(start) : s));
    if (!pieces.length || pieces.some((s) => s.empty)) throw new RangeError(`part "${name}" is empty: nothing is left of it`);
    const [first] = pieces, volume = first.volume, bought = print === false, line = internal.line();
    if (pieces.some((s) => Math.abs(s.volume - volume) > 1e-3 * volume)) {
      throw new RangeError(`the bodies of part "${name}" differ: a list is for several pieces of the same thing. Join bodies with union, or name each one`);
    }
    const solid = pieces.length > 1 ? union(pieces) : first;
    if (solid.volume < (pieces.length - 1e-3) * volume) internal.note("overlap", `pieces of "${name}" overlap each other`);
    const own = bought ? METAL : PALETTE[parts.filter((p) => !p.bought).length % PALETTE.length];
    const single = ({ handle, bounds }) => ({ handle, box: bounds, triangles: kernel.info(handle)[3] });
    parts.push({
      name, group: String(group), solid, first, pieces: pieces.map(single), count: pieces.length, bought, print: bought ? [0, 0, 0] : print, line, color: color ?? own,
      motion, start: start && internal.matrix.back(start), box: solid.bounds,
    });
    return solid;
  };

  // expect states what must be true, so that the result says whether it is.
  internal.expect = function expect(what, actual, wanted = true, { within = 0.05 } = {}) {
    const ok = typeof wanted === "number"
      ? typeof actual === "number" && Math.abs(actual - wanted) <= within
      : actual === wanted;
    checks.push({ what: String(what), actual: actual ?? null, wanted, ok, line: internal.line() });
    return ok;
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

  // measure tells the size of one piece and where all of them are, and for what
  // is printed how that will go.
  function measure({ name, first, box, count, bought, print, line }) {
    const [volume, area] = kernel.info(first.handle);
    const known = { count, bought, size: place(first.bounds.size), min: place(box.min), max: place(box.max), volume: round(volume), area: round(area) };
    if (bought) return known;
    const pieces = first.pieces, lying = first.rotate(...print).drop();
    const [thin, tx, ty, tz, overhang, ox, oy, oz, bed] = kernel.skin(lying.handle, THIN, STEEP, 0);
    const say = (kind, text) => notes.set(`${kind}:${name}`, { kind, text, part: name, line, count: 1 });
    if (pieces.length > 1) {
      const loose = pieces.map((p) => p.bounds).slice(0, 4).map((b) => `${place(b.size).join(" x ")} at (${place(b.center).join(", ")})`);
      say("loose-pieces", `"${name}" is ${pieces.length} separate pieces that do not touch: ${loose.join("; ")}`);
    }
    if (thin < THIN) say("thin-wall", `"${name}" is only ${round(thin)} mm thick at (${place([tx, ty, tz]).join(", ")}) as printed`);
    if (overhang > 20) say("overhang", `"${name}" has ${Math.round(overhang)} mm² hanging over by more than 45 degrees as printed, most of it at (${place([ox, oy, oz]).join(", ")})`);
    if (bed < 10) say("no-footing", `"${name}" touches the print bed with only ${round(bed)} mm²`);
    if (lying.bounds.size.some((v) => v > BED)) say("too-big", `"${name}" is larger than a common ${BED} mm printer`);
    return { ...known, pieces: pieces.length, bedContact: round(bed), overhangArea: round(overhang) };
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

  // finish measures the parts and hands their meshes to the host.
  internal.finish = function finish() {
    if (!parts.length) throw new Error('the model has no part: name each finished body with part("name", body)');
    const facts = parts.map(measure), pairs = compare(), frames = internal.frames(parts);
    let meshes = 0;
    const out = parts.map(({ name, group, solid, first, count, bought, color, print, line, pivot, poses }, i) => {
      const runs = kernel.emit(solid.handle), origins = [], mesh = meshes++;
      for (let k = 0; k < runs.length; k += 2) {
        const made = internal.origins.get(runs[k]);
        origins.push({ from: runs[k + 1], what: made?.what ?? "", line: made?.line ?? 0 });
      }
      if (count > 1) { kernel.emit(first.handle); meshes++; }
      return { name, group, color, line, print, origins, pivot, poses, mesh, single: meshes - 1, ...facts[i] };
    });
    const motion = frames ? { ...internal.cycle, frames } : undefined;
    return JSON.stringify({ controls, parts: out, pairs, motion, checks, notes: [...notes.values()] });
  };

  Object.assign(globalThis, { param: internal.param, part: internal.part, expect: internal.expect });
})(globalThis);
