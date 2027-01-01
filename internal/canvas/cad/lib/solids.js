// Bodies: centred on x and y, standing on z = 0, unless they are moved.
(({ kernel, internal }) => {
  const { Shape, facets, number, size, describe, circle, rect, smooth } = internal;

  // made wraps a surface that is new, and remembers the line that made it, so
  // that a face the user clicks leads back to the source.
  function made(handle, what) {
    const [tagged, id] = kernel.tag(handle);
    internal.origins.set(id, { what, line: internal.line() });
    return new Solid(tagged);
  }

  function solids(list, what) {
    return list.flat(Infinity).filter(Boolean).map((s) => {
      if (s instanceof Shape) throw new TypeError(`${what} takes bodies, got a flat shape: extrude it first`);
      if (!(s instanceof Solid)) throw new TypeError(`${what} takes bodies, got ${describe(s)}`);
      return s;
    });
  }

  const handles = (list) => list.map((s) => s.handle);

  // joined takes the settings off the end of a list of bodies.
  function joined(list, what) {
    const last = list.at(-1), set = last && Object.getPrototypeOf(last) === Object.prototype;
    const { blend = 0, ...other } = set ? last : {};
    for (const name in other) throw new TypeError(`${what} has no setting "${name}", only blend`);
    if (number(blend, "blend") < 0) throw new RangeError(`blend is a radius, got ${blend}`);
    return { bodies: solids(set ? list.slice(0, -1) : list, what), blend };
  }

  // seam is what rounds the edge where two bodies meet. For each of them a number
  // says from where the edge is seen: 1 from outside of it, 0 from within.
  function seam([a, fromA], [b, fromB], radius) {
    const fill = made(kernel.seamFill(a.handle, fromA, b.handle, fromB, radius), "blend");
    if (fill.empty) internal.note("blend-misses", "this blend rounds nothing: the bodies do not meet");
    return fill.handle;
  }

  class Solid {
    static what = "a body";

    constructor(handle) { this.handle = handle; }

    add(...others) {
      const { bodies, blend } = joined(others, "add");
      if (!blend) return new Solid(kernel.boolean([this.handle, ...handles(bodies)], 0));
      return bodies.reduce((all, body) =>
        new Solid(kernel.boolean([all.handle, body.handle, seam([all, 1], [body, 1], blend)], 0)), this);
    }

    cut(...others) {
      const { bodies: tools, blend } = joined(others, "cut");
      if (!tools.length) return this;
      const rims = blend ? tools.map((tool) => seam([this, 0], [tool, 1], blend)) : [];
      const out = new Solid(kernel.boolean([this.handle, ...handles(tools), ...rims], 1));
      const before = this.volume, removed = before - out.volume;
      if (removed <= before * 1e-7) internal.note("cut-misses", "this cut removes nothing: the tool does not reach the body");
      else if (out.empty) internal.note("cut-empties", "this cut removes the whole body");
      return out;
    }

    and(...others) {
      const out = new Solid(kernel.boolean([this.handle, ...handles(solids(others, "and"))], 2));
      if (out.empty) internal.note("and-empty", "these bodies share no space, so nothing is left");
      return out;
    }

    transform(matrix) { return new Solid(kernel.transform(this.handle, matrix)); }
    scale(x, y = x, z = x) {
      return this.transform([number(x, "scale"), 0, 0, 0, number(y, "scale"), 0, 0, 0, number(z, "scale"), 0, 0, 0]);
    }
    mirror(axis) {
      const i = "xyz".indexOf(axis);
      if (i < 0 || String(axis).length !== 1) throw new RangeError(`mirror takes "x", "y" or "z", got ${describe(axis)}`);
      return this.scale(...[0, 1, 2].map((k) => (k === i ? -1 : 1)));
    }
    // drop sets the body down on z = 0.
    drop() { return this.move(0, 0, -this.bounds.min[2]); }

    // onto puts the body on a side of another one, its z = 0 against that side,
    // and lets it sink in a little so that both become one piece. x and y shift
    // it on that side, away from its middle.
    onto(other, side = "top", { x = 0, y = 0, sink = 0.01 } = {}) {
      const [target] = solids([other], "onto");
      const { min, max, center } = target.bounds;
      const placed = {
        top: () => this.move(center[0] + x, center[1] + y, max[2] - sink),
        bottom: () => this.rotate(180).move(center[0] + x, center[1] + y, min[2] + sink),
        front: () => this.rotate(90).move(center[0] + x, min[1] + sink, center[2] + y),
        back: () => this.rotate(-90).move(center[0] + x, max[1] - sink, center[2] + y),
        left: () => this.rotate(0, -90).move(min[0] + sink, center[1] + x, center[2] + y),
        right: () => this.rotate(0, 90).move(max[0] - sink, center[1] + x, center[2] + y),
      }[side];
      if (!placed) throw new RangeError(`onto takes "top", "bottom", "front", "back", "left" or "right", got ${describe(side)}`);
      return placed();
    }

    // keep cuts at a plane and keeps what lies above, below, left, ... of it.
    keep(side, at = 0) {
      const normal = { above: [0, 0, 1], below: [0, 0, -1], right: [1, 0, 0], left: [-1, 0, 0], behind: [0, 1, 0], before: [0, -1, 0] }[side];
      if (!normal) throw new RangeError(`keep takes "above", "below", "left", "right", "before" or "behind", got ${describe(side)}`);
      return new Solid(kernel.trim(this.handle, normal, number(at, "plane") * (normal[0] + normal[1] + normal[2])));
    }

    // hollow leaves a wall and removes the inside; open names the side that
    // stays without a wall.
    hollow(wall, { open = "top" } = {}) {
      const t = size(wall, "wall"), { min, max } = this.bounds;
      const inner = made(kernel.inset(this.handle, t, 12), "hollow");
      if (inner.empty) throw new RangeError(`a wall of ${t} leaves no room inside`);
      if (!open) return this.cut(inner);
      const axis = { left: 0, right: 0, front: 1, back: 1, bottom: 2, top: 2 }[open];
      if (typeof open !== "string" || axis === undefined) throw new RangeError(`open takes a side such as "top", got ${describe(open)}`);
      // The opening is as wide as the inside where it meets that side.
      const far = open === "right" || open === "back" || open === "top";
      const edge = far ? inner.bounds.max[axis] : inner.bounds.min[axis];
      const reach = far ? max[axis] - edge + 1 : min[axis] - edge - 1;
      const shift = [0, 0, 0];
      shift[axis] = reach;
      const mouth = far
        ? inner.keep(["right", "behind", "above"][axis], edge - 0.05)
        : inner.keep(["left", "before", "below"][axis], edge + 0.05);
      return this.cut(inner, hull(mouth, mouth.move(...shift)));
    }

    // bend moves every point of the surface: fn takes x, y, z and returns the
    // new [x, y, z]. detail is how finely the surface is divided for it.
    bend(fn, { detail = 2 } = {}) {
      return made(kernel.warp(kernel.refine(this.handle, size(detail, "detail")), fn), "bend");
    }

    slice(z) { return new Shape(kernel.slice(this.handle, number(z, "slice height"))); }
    get shadow() { return new Shape(kernel.project(this.handle)); }
    get pieces() { return kernel.split(this.handle).map((h) => new Solid(h)); }
    get volume() { return kernel.info(this.handle)[0]; }
    get empty() { return kernel.info(this.handle)[3] === 0; }
    get bounds() {
      const b = kernel.info(this.handle).slice(4), min = b.slice(0, 3), max = b.slice(3);
      return { min, max, size: max.map((v, i) => v - min[i]), center: max.map((v, i) => (v + min[i]) / 2) };
    }
  }

  Object.assign(Solid.prototype, internal.placing);

  // An edge treatment as levels from the end face inwards: how high above the
  // face, and how far the outline is drawn in there.
  function edge(option, what) {
    if (!option) return [[0, 0]];
    if (option.chamfer) return [[0, size(option.chamfer, `${what} chamfer`)], [option.chamfer, 0]];
    const r = size(option.round, `${what} round`), steps = Math.max(4, Math.ceil(facets(r) / 6)), out = [];
    for (let i = 0; i <= steps; i++) {
      const t = i / steps * Math.PI / 2;
      out.push([r * (1 - Math.cos(t)), r * (1 - Math.sin(t))]);
    }
    return out;
  }

  // drawIn says for every corner of an outline which way it moves when the
  // outline is drawn in by 1, and how much of that the outline can take.
  function drawIn(rings) {
    let most = Infinity;
    const ways = rings.flatMap((ring) => {
      const n = ring.length;
      const normals = ring.map((p, i) => {
        const q = ring[(i + 1) % n], dx = q[0] - p[0], dy = q[1] - p[1], l = Math.hypot(dx, dy);
        return [-dy / l, dx / l, l];
      });
      const moves = ring.map((p, i) => {
        const a = normals[(i + n - 1) % n], b = normals[i], k = 1 / Math.max(1e-6, 1 + a[0] * b[0] + a[1] * b[1]);
        return [(a[0] + b[0]) * k, (a[1] + b[1]) * k];
      });
      normals.forEach(([nx, ny, length], i) => {
        const a = moves[i], b = moves[(i + 1) % n], shrink = -((b[0] - a[0]) * ny - (b[1] - a[1]) * nx);
        if (shrink > 1e-9) most = Math.min(most, length / shrink);
      });
      return moves;
    });
    return { ways, most };
  }

  // rebuild makes a body from an outline that place puts somewhere at every
  // level: place takes a point, the level and the number of the point. flat is
  // the outline of an end the way it lies in its own plane, which is what has to
  // be divided into triangles: those of another outline could fold over.
  function rebuild(what, rings, levels, place, flat = place) {
    const count = rings.flat().length, points = [], triangles = [];
    const at = (put, i) => { let k = 0; return rings.map((ring) => ring.map(([x, y]) => put(x, y, i, k++))); };
    for (let i = 0; i < levels; i++) points.push(at(place, i).flat(2));
    for (let i = 0; i < levels - 1; i++) {
      let first = i * count;
      for (const { length } of rings) {
        for (let k = 0; k < length; k++) {
          const a = first + k, b = first + (k + 1) % length;
          triangles.push(a, b, b + count, a, b + count, a + count);
        }
        first += length;
      }
    }
    const end = (i) => kernel.fill(at(flat, i).map((ring) => ring.flatMap(([x, y]) => [x, y])));
    triangles.push(...end(0).reverse(), ...end(levels - 1).map((k) => k + (levels - 1) * count));
    return made(kernel.mesh(points.flat(), triangles), what);
  }

  // turn is how many degrees of twist one layer takes.
  Shape.prototype.extrude = function extrude(height, { top, bottom, round, chamfer, twist = 0, taper = 1, turn = 4 } = {}) {
    const h = size(height, "height"), both = round ? { round } : chamfer ? { chamfer } : null;
    const upper = edge(top ?? both, "top"), lower = edge(bottom ?? both, "bottom");
    if (upper.length === 1 && lower.length === 1) {
      const steps = twist ? Math.ceil(Math.abs(twist) / turn) : 0;
      return made(kernel.extrude(this.handle, h, steps, number(twist, "twist"), number(taper, "taper"), taper), "extrude");
    }
    if (twist || taper !== 1) throw new RangeError("twist and taper do not go together with rounded or chamfered edges");
    const above = upper.at(-1)[0], below = lower.at(-1)[0];
    if (above + below > h) throw new RangeError(`the edges need ${above + below} of height, but the body is ${h} high`);
    const rings = this.rings, { ways, most } = drawIn(rings), deepest = Math.max(upper[0][1], lower[0][1]);
    if (deepest > most * 1.0001) {
      throw new RangeError(`an edge of ${deepest} does not fit this outline: its tightest spot takes ${Math.floor(most * 100) / 100} at most`);
    }
    const levels = [...lower, ...upper.map(([z, inset]) => [h - z, inset]).reverse()]
      .filter(([z], i, all) => i === 0 || z - all[i - 1][0] > 1e-6);
    return rebuild("extrude", rings, levels.length, (x, y, i, k) => {
      const [z, inset] = levels[i], by = Math.min(inset, most * 0.999);
      return [x + ways[k][0] * by, y + ways[k][1] * by, z];
    });
  };

  // revolve turns the outline around the z axis: x is the distance from the
  // axis, y the height.
  Shape.prototype.revolve = function revolve(degrees = 360) {
    const { min, max } = this.bounds;
    if (min[0] < -1e-6) throw new RangeError("revolve needs an outline with x of 0 or more: x is the distance from the axis");
    return made(kernel.revolve(this.handle, facets(max[0]), number(degrees, "revolve")), "revolve");
  };

  const add = (a, b) => a.map((v, i) => v + b[i]), sub = (a, b) => a.map((v, i) => v - b[i]);
  const times = (a, k) => a.map((v) => v * k), dot = (a, b) => a[0] * b[0] + a[1] * b[1] + a[2] * b[2];
  const cross = (a, b) => [a[1] * b[2] - a[2] * b[1], a[2] * b[0] - a[0] * b[2], a[0] * b[1] - a[1] * b[0]];
  const unit = (a) => times(a, 1 / (Math.hypot(...a) || 1));

  // sizes reads how large an outline is along its path: a function of the way from
  // 0 to 1, or a list of sizes at equal distances with a curve through them. Each
  // is a factor, or one for the width and one for the height.
  function sizes(scale) {
    const pair = (v) => (Array.isArray(v) ? v : [v, v]).map((k) => number(k, "scale"));
    const solid = (v) => v.map((k) => Math.max(k, 1e-3));
    if (typeof scale === "function") return (t) => solid(pair(scale(t)));
    const list = [scale].flat().map(pair), last = list.length - 1;
    if (last < 1) return () => solid(list[0]);
    const beyond = (end, next) => end.map((v, k) => 2 * v - next[k]), steps = 12;
    const curve = smooth([beyond(list[0], list[1]), ...list, beyond(list[last], list[last - 1])], { steps }).slice(steps, -steps);
    return (t) => {
      const at = t * (curve.length - 1), i = Math.min(Math.floor(at), curve.length - 2);
      return solid(curve[i].map((v, k) => v + (curve[i + 1][k] - v) * (at - i)));
    };
  }

  // sweep pushes an outline along a path of [x, y, z] points; its y axis starts
  // out pointing up. Corners are mitred; smooth() makes a path without corners.
  Shape.prototype.sweep = function sweep(path, { scale } = {}) {
    const points = path.map((p) => [number(p[0], "path x"), number(p[1], "path y"), number(p[2] ?? 0, "path z")])
      .filter((p, i, all) => i === 0 || Math.hypot(...sub(p, all[i - 1])) > 1e-6);
    if (points.length < 2) throw new RangeError("a path needs at least 2 different points");
    const legs = points.slice(1).map((p, i) => ({ from: points[i], long: Math.hypot(...sub(p, points[i])), along: unit(sub(p, points[i])) }));
    let up = Math.abs(legs[0].along[2]) > 0.99 ? [0, 1, 0] : [0, 0, 1];
    legs.forEach((leg, i) => {
      const before = legs[i - 1]?.along ?? leg.along, after = legs[i + 1]?.along ?? leg.along;
      if (dot(leg.along, after) < -0.9) throw new RangeError(`the path turns back on itself at point ${i + 2}`);
      up = unit(sub(up, times(leg.along, dot(up, leg.along))));
      Object.assign(leg, { up, right: cross(up, leg.along), start: unit(add(before, leg.along)), end: unit(add(leg.along, after)) });
    });
    // The outline stands where two legs meet, and in between where its size changes.
    const whole = legs.reduce((sum, leg) => sum + leg.long, 0), fine = scale === undefined ? Infinity : whole / 96;
    const size = sizes(scale ?? 1), stations = [{ leg: legs[0], part: 0, size: size(0) }];
    let gone = 0;
    for (const leg of legs) {
      const steps = Math.ceil(leg.long / fine) || 1;
      for (let s = 1; s <= steps; s++) stations.push({ leg, part: s / steps, size: size(Math.min(1, (gone + leg.long * s / steps) / whole)) });
      gone += leg.long;
    }
    return rebuild("sweep", this.rings, stations.length, (x, y, i) => {
      const { leg, part, size: [wide, high] } = stations[i], off = add(times(leg.right, x * wide), times(leg.up, y * high));
      const lean = (plane) => dot(off, plane) / dot(leg.along, plane);
      return add(add(leg.from, off), times(leg.along, leg.long * part - lean(leg.start) * (1 - part) - lean(leg.end) * part));
    }, (x, y) => [x, y]);
  };

  // loft joins outlines at different heights: loft([[shape, z], ...]).
  function loft(sections) {
    if (sections.length < 2) throw new RangeError("loft needs at least 2 sections: [[shape, z], ...]");
    const rings = sections.map(([shape], i) => {
      if (!(shape instanceof Shape)) throw new TypeError(`section ${i + 1} of loft must be [flat shape, height]`);
      if (shape.rings.length !== 1) throw new RangeError(`section ${i + 1} of loft must be one outline without holes`);
      return { ring: shape.rings[0], center: shape.bounds.center };
    });
    const turn = 2 * Math.PI, wrap = (a) => ((a % turn) + turn) % turn;
    const angles = [...new Set(rings.flatMap(({ ring, center }) =>
      ring.map((p) => Math.round(wrap(Math.atan2(p[1] - center[1], p[0] - center[0])) * 1e6) / 1e6)))]
      .sort((a, b) => a - b).filter((a, i, all) => i === 0 || a - all[i - 1] > 1e-3);
    const reach = ({ ring, center }, angle, section) => {
      const d = [Math.cos(angle), Math.sin(angle)], hits = [];
      ring.forEach((p, i) => {
        const q = ring[(i + 1) % ring.length], a = [p[0] - center[0], p[1] - center[1]], e = [q[0] - p[0], q[1] - p[1]];
        const det = d[0] * e[1] - d[1] * e[0];
        if (Math.abs(det) < 1e-12) return;
        const far = (a[0] * e[1] - a[1] * e[0]) / det, along = (a[0] * d[1] - a[1] * d[0]) / det;
        if (far > 0 && along > -1e-9 && along < 1 + 1e-9) hits.push(far);
      });
      if (!hits.length || Math.max(...hits) - Math.min(...hits) > 1e-3) {
        throw new RangeError(`section ${section + 1} of loft folds back: every point must be visible from its middle`);
      }
      return hits[0];
    };
    const radii = rings.map((r, i) => angles.map((a) => reach(r, a, i)));
    return rebuild("loft", [angles.map((a) => [Math.cos(a), Math.sin(a)])], sections.length, (x, y, i, k) => {
      const { center } = rings[i], r = radii[i][k];
      return [center[0] + r * x, center[1] + r * y, sections[i][1]];
    });
  }

  function box(x, y, z, { r = 0, ...edges } = {}) {
    return rect(size(x, "box x"), size(y, "box y"), { r }).extrude(size(z, "box z"), edges);
  }

  // cylinder(d, h), or a cone with d2 as the diameter at the top.
  function cylinder(d, h, { d2, ...edges } = {}) {
    if (d2 === undefined) return circle(size(d, "cylinder diameter")).extrude(h, edges);
    const lower = number(d, "cylinder diameter") / 2, upper = number(d2, "d2") / 2;
    return made(kernel.cylinder(size(h, "height"), lower, upper, facets(Math.max(lower, upper))), "cylinder");
  }

  // sphere, too, stands on z = 0.
  function sphere(d) {
    const r = size(d, "sphere diameter") / 2;
    return made(kernel.sphere(r, facets(r)), "sphere").move(0, 0, r);
  }

  function hull(...bodies) { return made(kernel.hull(handles(solids(bodies, "hull"))), "hull"); }
  function union(...bodies) {
    const { bodies: [first, ...rest], blend } = joined(bodies, "union");
    if (!first) throw new TypeError("union takes at least one body");
    return first.add(rest, { blend });
  }

  // field makes a body of every point where fn(x, y, z) is above 0, for
  // organic forms and lattices. It is slow: cells beyond 100 a side take long.
  function field(fn, { min, max, detail = 1 }) {
    const cells = max.reduce((n, v, i) => n * (v - min[i]) / size(detail, "detail"), 1);
    if (!(cells < 3e6)) throw new RangeError("this field is too fine: raise detail or make it smaller");
    return made(kernel.field(fn, [...min, ...max], detail), "field");
  }

  // mesh builds a body from points and triangles, for what nothing else makes.
  function mesh(points, triangles) { return made(kernel.mesh(points.flat(), triangles.flat()), "mesh"); }

  const each = (item, i, ...rest) => (typeof item === "function" ? item(i, ...rest) : item);

  // grid repeats a body, or what item(column, row) returns, around the origin.
  function grid(columns, rows, dx, dy, item) {
    const out = [];
    for (let i = 0; i < columns; i++) {
      for (let j = 0; j < rows; j++) out.push(each(item, i, j).move((i - (columns - 1) / 2) * dx, (j - (rows - 1) / 2) * dy));
    }
    return union(out);
  }

  // ring repeats a body, or what item(index) returns, on a circle, turned along.
  function ring(count, diameter, item) {
    return union(Array.from({ length: count }, (_, i) =>
      each(item, i).move(size(diameter, "ring diameter") / 2).rotate(0, 0, i * 360 / count)));
  }

  const words = { box, cylinder, sphere, hull, union, loft, field, mesh, grid, ring };
  Object.assign(internal, { Solid, solids }, words);
  Object.assign(globalThis, words);
})(globalThis);
