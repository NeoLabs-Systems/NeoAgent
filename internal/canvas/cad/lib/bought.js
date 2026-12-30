// Bought parts: outside sizes from their standards, to build around.
(({ kernel, internal }) => {
  const { size, describe, metric, box, circle, cylinder, ngon, rect, polygon, union, grid } = internal;

  function known(table, name, what) {
    const found = table[name];
    if (!found) throw new RangeError(`unknown ${what} ${describe(name)}: use ${Object.keys(table).join(", ")}`);
    return found;
  }

  // screw fits the screwHole of the same size and head at the same place.
  function screw(name, length, { head = "none" } = {}) {
    const m = metric(name), long = size(length, "screw length");
    if (head === "countersunk") {
      const high = (m.flat - m.d) / 2, slot = ngon(6, m.d * 0.6).extrude(high);
      return cylinder(m.d, long).add(cylinder(m.d, high, { d2: m.flat }).move(0, 0, long - high)).cut(slot.move(0, 0, long - high * 0.6)).move(0, 0, -long);
    }
    if (head !== "none" && head !== "cap") throw new RangeError(`head is "cap", "countersunk" or "none", got ${describe(head)}`);
    const cap = cylinder(m.head, m.deep, { top: { chamfer: m.deep / 12 } }).cut(ngon(6, m.d * 0.83).extrude(m.deep).move(0, 0, m.deep / 2));
    return cylinder(m.d, long + 0.1).move(0, 0, -long).add(cap).move(0, 0, head === "cap" ? -m.deep - 0.2 : 0);
  }

  function nut(name) {
    const m = metric(name);
    return ngon(6, m.nut[0]).extrude(m.nut[1], { chamfer: m.nut[1] / 12 }).cut(cylinder(m.d, m.nut[1] + 2).move(0, 0, -1));
  }

  // Bore, outside diameter and width (ISO 15).
  const BEARINGS = {
    623: [3, 10, 4], 624: [4, 13, 5], 625: [5, 16, 5], 626: [6, 19, 6], 608: [8, 22, 7], 688: [8, 16, 5], 6900: [10, 22, 6], 6000: [10, 26, 8],
    6001: [12, 28, 8], 6002: [15, 32, 9], 6003: [17, 35, 10], 6004: [20, 42, 12],
  };

  function bearing(name) {
    const [bore, outside, wide] = known(BEARINGS, name, "bearing"), wall = (outside - bore) / 2, deep = wide * 0.06;
    const shield = (z) => circle(outside - wall * 0.44).cut(circle(bore + wall * 0.44)).extrude(deep + 1).move(0, 0, z);
    return circle(outside).cut(circle(bore)).extrude(wide).cut(shield(-1), shield(wide - deep));
  }

  // T-slot profiles: module, slot opening, lip, width inside the slot, depth, hole in the middle.
  const PROFILES = {
    2020: [20, 1, 6.2, 1.8, 11.5, 6.1, 4.2], 2040: [20, 2, 6.2, 1.8, 11.5, 6.1, 4.2], 3030: [30, 1, 8.2, 2.2, 16.5, 9, 6.8], 3060: [30, 2, 8.2, 2.2, 16.5, 9, 6.8],
    4040: [40, 1, 8.2, 4.5, 20, 12.3, 6.8], 4080: [40, 2, 8.2, 4.5, 20, 12.3, 6.8],
  };

  // profile stands upright; its long side, if it has one, is along y.
  function profile(name, length) {
    const [unit, rows, open, lip, inside, deep, bore] = known(PROFILES, name, "profile"), half = unit / 2, slope = (inside - open) / 2;
    const slot = polygon([[half + 1, -open / 2], [half + 1, open / 2], [half - lip, open / 2], [half - lip, inside / 2], [half - deep + slope, inside / 2],
      [half - deep, open / 2], [half - deep, -open / 2], [half - deep + slope, -inside / 2], [half - lip, -inside / 2], [half - lip, -open / 2]]);
    let outline = rect(unit, unit * rows, { r: unit * 0.05 });
    for (let i = 0; i < rows; i++) {
      const y = (i - (rows - 1) / 2) * unit;
      outline = outline.cut(slot.move(0, y), slot.rotate(180).move(0, y), circle(bore).move(0, y));
    }
    const end = slot.rotate(90).move(0, (rows - 1) / 2 * unit);
    return outline.cut(end, end.rotate(180)).extrude(size(length, "profile length"));
  }

  // Stepper motors (NEMA ICS 16): flange, hole distance, hole, collar and its
  // height, shaft and its length, body length.
  const STEPPERS = {
    NEMA11: [28.2, 23, 2.5, 22, 2, 5, 20, 32], NEMA14: [35.2, 26, 3, 22, 2, 5, 22, 34], NEMA17: [42.3, 31, 3, 22, 2, 5, 24, 40], NEMA23: [57, 47.14, 5.1, 38.1, 1.6, 6.35, 21, 56],
  };

  // stepper has its flange at z = 0, the shaft up and the body below.
  function stepper(name, { length } = {}) {
    const [flange, apart, d, collar, step, shaft, reach, usual] = known(STEPPERS, name, "stepper motor"), long = size(length ?? usual, "motor length");
    const cover = Math.min(9, long / 4), corner = flange * 0.1, square = (h, inset) => box(flange - inset, flange - inset, h, { r: corner });
    const body = union(square(cover, 0), square(long - 2 * cover + 0.2, 0.8).move(0, 0, cover - 0.1), square(cover, 0).move(0, 0, long - cover)).move(0, 0, -long);
    return body.cut(grid(2, 2, apart, apart, cylinder(d, 6).move(0, 0, -5)))
      .add(cylinder(collar, step + 1).move(0, 0, -1), cylinder(shaft, reach + 1, { top: { chamfer: 0.4 } }).move(0, 0, -1));
  }

  Object.assign(globalThis, { screw, nut, bearing, profile, stepper });
  // From here on a script reaches the kernel only through the words above.
  delete globalThis.kernel;
})(globalThis);
