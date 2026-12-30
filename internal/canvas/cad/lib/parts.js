// The model: its controls, its parts, what it promises, and what is measured.
(({ kernel, internal }) => {
  const { Shape, Solid, solids, number, describe, union } = internal;
  const PALETTE = ["#c8a15a", "#5b8f8a", "#8c7ab8", "#c4705a", "#6f8fbf", "#9aa35c"];
  const THIN = 0.8; // two lines of a 0.4 mm nozzle
  const STEEP = 0.72; // just past 45 degrees
  const BED = 256;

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

  // part names a finished body. print turns it, in degrees around x, y and z,
  // the way it should lie on the printer.
  internal.part = function part(name, body, { color, print = [0, 0, 0] } = {}) {
    if (typeof name !== "string" || !name) throw new TypeError(`part needs a name first, got ${describe(name)}`);
    if (parts.some((p) => p.name === name)) throw new RangeError(`there are two parts named "${name}"`);
    if (body instanceof Shape) throw new TypeError(`part "${name}" is a flat shape: extrude it first`);
    const solid = body instanceof Solid ? body : union(solids([body], "part"));
    if (solid.empty) throw new RangeError(`part "${name}" is empty: nothing is left of it`);
    parts.push({ name, solid, print, line: internal.line(), color: color ?? PALETTE[parts.length % PALETTE.length] });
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

  function measure({ name, solid, print, line }) {
    const { min, max, size } = solid.bounds, [volume, area] = kernel.info(solid.handle);
    const pieces = solid.pieces, lying = solid.rotate(...print).drop();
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
    return {
      size: place(size), min: place(min), max: place(max), volume: round(volume), area: round(area),
      pieces: pieces.length, bedContact: round(bed), overhangArea: round(overhang),
    };
  }

  // Two parts either share space, which no print can, or have a gap.
  function meet(a, b) {
    const p = a.solid.bounds, q = b.solid.bounds, near = 5;
    if (p.min.some((v, i) => v - near > q.max[i] || q.min[i] - near > p.max[i])) return null;
    const shared = kernel.info(kernel.boolean([a.solid.handle, b.solid.handle], 2))[0];
    if (shared > 0.01) {
      notes.set(`overlap:${a.name}:${b.name}`, {
        kind: "overlap", text: `"${a.name}" and "${b.name}" overlap by ${round(shared)} mm³`, line: b.line, count: 1,
      });
      return { a: a.name, b: b.name, overlap: round(shared) };
    }
    const gap = kernel.gap(a.solid.handle, b.solid.handle, near);
    return gap < near ? { a: a.name, b: b.name, gap: round(gap) } : null;
  }

  // finish measures the parts and hands their meshes to the host.
  internal.finish = function finish() {
    if (!parts.length) throw new Error('the model has no part: name each finished body with part("name", body)');
    const facts = parts.map(measure), pairs = [];
    if (parts.length <= 12) {
      parts.forEach((a, i) => parts.slice(i + 1).forEach((b) => { const m = meet(a, b); if (m) pairs.push(m); }));
    }
    const out = parts.map(({ name, solid, color, print, line }, i) => {
      const runs = kernel.emit(solid.handle), origins = [];
      for (let k = 0; k < runs.length; k += 2) {
        const made = internal.origins.get(runs[k]);
        origins.push({ from: runs[k + 1], what: made?.what ?? "", line: made?.line ?? 0 });
      }
      return { name, color, line, print, origins, ...facts[i] };
    });
    return JSON.stringify({ controls, parts: out, pairs, checks, notes: [...notes.values()] });
  };

  Object.assign(globalThis, { param: internal.param, part: internal.part, expect: internal.expect });
})(globalThis);
