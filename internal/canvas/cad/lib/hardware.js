// Everyday hardware: metric screws, nuts, inserts, threads and gears.
(({ internal }) => {
  const { size, number, describe, facets, box, circle, cylinder, ngon, polygon, union } = internal;

  // Millimetres. clear: free hole; head and deep: cap screw (ISO 4762); flat:
  // countersunk head (ISO 10642); nut: across flats and height (ISO 4032);
  // insert: hole and depth of a common heat-set insert.
  const METRIC = {
    M2: { d: 2, pitch: 0.4, clear: 2.4, head: 3.8, deep: 2, flat: 4, nut: [4, 1.6], insert: [3.2, 4] },
    "M2.5": { d: 2.5, pitch: 0.45, clear: 2.9, head: 4.5, deep: 2.5, flat: 5, nut: [5, 2], insert: [4, 5.7] },
    M3: { d: 3, pitch: 0.5, clear: 3.4, head: 5.5, deep: 3, flat: 6, nut: [5.5, 2.4], insert: [4, 5.7] },
    M4: { d: 4, pitch: 0.7, clear: 4.5, head: 7, deep: 4, flat: 8, nut: [7, 3.2], insert: [5.6, 8.1] },
    M5: { d: 5, pitch: 0.8, clear: 5.5, head: 8.5, deep: 5, flat: 10, nut: [8, 4.7], insert: [6.4, 9.5] },
    M6: { d: 6, pitch: 1, clear: 6.6, head: 10, deep: 6, flat: 12, nut: [10, 5.2], insert: [8, 12.7] },
    M8: { d: 8, pitch: 1.25, clear: 9, head: 13, deep: 8, flat: 16, nut: [13, 6.8] },
    M10: { d: 10, pitch: 1.5, clear: 11, head: 16, deep: 10, flat: 20, nut: [16, 8.4] },
  };

  function metric(name) {
    const m = METRIC[name];
    if (!m) throw new RangeError(`unknown screw size ${describe(name)}: use ${Object.keys(METRIC).join(", ")}`);
    return m;
  }

  // The tools below are for cut(). They hang from z = 0 downwards, so moving
  // them to the height of a face drills into it from above; 1 mm sticks out.
  const down = (tool, depth) => tool.move(0, 0, -depth);

  function hole(d, depth, { chamfer = 0 } = {}) {
    const drill = down(cylinder(d, size(depth, "hole depth") + 1), depth);
    return chamfer ? drill.add(down(cylinder(d, chamfer + 1, { d2: d + 2 * (chamfer + 1) }), chamfer)) : drill;
  }

  function screwHole(name, depth, { head = "none", nut = false, play = 0.4 } = {}) {
    const m = metric(name), tools = [hole(m.clear, depth)];
    if (head === "cap") tools.push(hole(m.head + play, m.deep + 0.2));
    else if (head === "countersunk") {
      const high = (m.flat - m.clear) / 2;
      tools.push(down(cylinder(m.clear, high, { d2: m.flat }), high), cylinder(m.flat, 1));
    } else if (head !== "none") throw new RangeError(`head is "cap", "countersunk" or "none", got ${describe(head)}`);
    if (nut) tools.push(down(ngon(6, m.nut[0] + play / 2).extrude(m.nut[1] + 1), depth + 1));
    return union(tools);
  }

  function insertHole(name) {
    const { insert } = metric(name);
    if (!insert) throw new RangeError(`there is no common insert for ${name}`);
    return hole(insert[0], insert[1] + 1, { chamfer: 0.4 });
  }

  // thread is a screw thread standing on z = 0. Give a size such as "M8", or a
  // diameter and a pitch. For a nut, cut with { inside: true }.
  function thread(name, length, { pitch, inside = false, play = 0.2 } = {}) {
    const m = typeof name === "string" ? metric(name) : { d: size(name, "thread diameter"), pitch };
    const p = size(pitch ?? m.pitch, "thread pitch"), h = size(length, "thread length");
    const deep = 0.5413 * p, outer = m.d / 2 + (inside ? play : 0);
    const steps = Math.max(48, facets(outer)), ring = [];
    // Seen from above, one turn of the outline is one pitch of the ISO profile:
    // a crest of 1/8, a root of 1/4 and 60 degree flanks between them.
    for (let i = 0; i < steps; i++) {
      const t = i / steps, up = Math.min(1, Math.max(0, (3 / 8 - Math.min(t, 1 - t)) * 16 / 5));
      const r = outer - deep * (1 - up), a = 2 * Math.PI * t;
      ring.push([r * Math.cos(a), r * Math.sin(a)]);
    }
    const body = polygon(ring).extrude(h, { twist: 360 * h / p, turn: 12 });
    if (inside) return body;
    return body.and(circle(m.d + 1).extrude(h, { chamfer: Math.min(0.5 + deep, h / 3) }));
  }

  // gear is a spur gear with involute teeth; two gears of the same module run
  // at a distance of module * (teethA + teethB) / 2.
  function gear({ teeth, module: m, width, bore = 0, helix = 0, play = 0.1 }) {
    const z = Math.round(size(teeth, "gear teeth")), pressure = 20 * Math.PI / 180;
    const pitch = size(m, "gear module") * z / 2, base = pitch * Math.cos(pressure);
    const tip = pitch + m, root = Math.max(pitch - 1.25 * m, m * 0.5);
    const inv = (r) => { const t = Math.sqrt(Math.max(0, (r / base) ** 2 - 1)); return t - Math.atan(t); };
    const half = Math.PI / (2 * z) - play / (2 * pitch) + inv(pitch), start = Math.max(base, root), steps = 8;
    const tooth = [];
    for (let i = 0; i <= steps; i++) {
      const r = start + (tip - start) * i / steps;
      tooth.push([r, half - inv(r)]);
    }
    if (tooth.at(-1)[1] < 0) throw new RangeError("the teeth of this gear end in a point: use more teeth");
    const flank = root < base ? [[root, half], ...tooth] : tooth, ring = [];
    for (let i = 0; i < z; i++) {
      const middle = 2 * Math.PI * i / z;
      for (const [r, a] of flank) ring.push([r * Math.cos(middle - a), r * Math.sin(middle - a)]);
      for (const [r, a] of [...flank].reverse()) ring.push([r * Math.cos(middle + a), r * Math.sin(middle + a)]);
    }
    const body = polygon(ring).extrude(width, { twist: helix ? width * Math.tan(helix * Math.PI / 180) / pitch * 180 / Math.PI : 0 });
    return bore ? body.cut(cylinder(bore, width + 2).move(0, 0, -1)) : body;
  }

  // meshing is how far a gear has to be turned so that its teeth fit into those
  // of another one, which is turned by turned; toward is the direction from that
  // one to the gear, both in degrees and seen from the same side.
  function meshing(from, to, toward = 0, turned = 0) {
    const a = size(from, "gear teeth"), b = size(to, "gear teeth");
    return number(toward, "direction") * (1 + a / b) + 180 + 180 / b - number(turned, "turned") * a / b;
  }

  Object.assign(internal, { metric });
  Object.assign(globalThis, { hole, screwHole, insertHole, thread, gear, meshing });
})(globalThis);
