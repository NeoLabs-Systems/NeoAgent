// Flat outlines: what bodies are extruded, revolved and swept from.
(({ kernel, internal }) => {
  const TOLERANCE = 0.02; // how far a facet may stay off the true curve, in mm

  // facets is how many straight pieces a circle of this radius gets.
  function facets(radius) {
    const r = Math.max(Math.abs(radius), TOLERANCE * 2);
    const n = Math.ceil(Math.PI / Math.acos(1 - TOLERANCE / r));
    return Math.min(256, Math.max(24, Math.ceil(n / 4) * 4));
  }

  function number(value, what) {
    if (typeof value !== "number" || !Number.isFinite(value)) {
      throw new TypeError(`${what} must be a number, got ${describe(value)}`);
    }
    return value;
  }

  function size(value, what) {
    if (number(value, what) <= 0) throw new RangeError(`${what} must be more than 0, got ${value}`);
    return value;
  }

  function describe(value) {
    if (value === undefined) return "nothing";
    if (value instanceof Shape) return "a flat shape";
    if (value && value.constructor && value.constructor.name === "Solid") return "a body";
    const text = JSON.stringify(value);
    return text === undefined ? typeof value : text.slice(0, 60);
  }

  function shapes(list, what) {
    return list.flat(Infinity).filter(Boolean).map((s) => {
      if (!(s instanceof Shape)) throw new TypeError(`${what} takes flat shapes, got ${describe(s)}`);
      return s.handle;
    });
  }

  class Shape {
    constructor(handle) { this.handle = handle; }

    add(...others) { return new Shape(kernel.shapeBoolean([this.handle, ...shapes(others, "add")], 0)); }
    cut(...others) { return new Shape(kernel.shapeBoolean([this.handle, ...shapes(others, "cut")], 1)); }
    and(...others) { return new Shape(kernel.shapeBoolean([this.handle, ...shapes(others, "and")], 2)); }

    // offset grows the outline, or shrinks it when negative.
    offset(by, { corners = "round" } = {}) {
      const join = { round: 0, sharp: 1, flat: 2 }[corners];
      if (join === undefined) throw new RangeError(`corners is "round", "sharp" or "flat", got ${describe(corners)}`);
      return new Shape(kernel.offset(this.handle, number(by, "offset"), join, facets(by)));
    }

    // round takes the corners off, inner and outer ones alike.
    round(radius) {
      const r = size(radius, "round");
      return this.offset(-r).offset(2 * r).offset(-r);
    }

    transform(matrix) { return new Shape(kernel.shapeTransform(this.handle, matrix)); }
    move(x = 0, y = 0) { return this.transform([1, 0, 0, 1, number(x, "x"), number(y, "y")]); }
    scale(x, y = x) { return this.transform([number(x, "scale"), 0, 0, number(y, "scale"), 0, 0]); }
    mirror(axis) {
      if (axis !== "x" && axis !== "y") throw new RangeError(`mirror takes "x" or "y", got ${describe(axis)}`);
      return this.transform(axis === "x" ? [-1, 0, 0, 1, 0, 0] : [1, 0, 0, -1, 0, 0]);
    }
    rotate(degrees) {
      const a = number(degrees, "rotate") * Math.PI / 180, c = Math.cos(a), s = Math.sin(a);
      return this.transform([c, s, -s, c, 0, 0]);
    }

    get area() { return kernel.shapeInfo(this.handle)[0]; }
    get bounds() {
      const [, x0, y0, x1, y1] = kernel.shapeInfo(this.handle);
      return { min: [x0, y0], max: [x1, y1], size: [x1 - x0, y1 - y0], center: [(x0 + x1) / 2, (y0 + y1) / 2] };
    }
    // rings are the contours as lists of points: outer ones run
    // counter-clockwise, holes clockwise.
    get rings() {
      return kernel.shapeRings(this.handle).map((flat) => {
        const ring = [];
        for (let i = 0; i < flat.length; i += 2) ring.push([flat[i], flat[i + 1]]);
        return ring;
      });
    }
  }

  function polygon(...contours) {
    const list = Array.isArray(contours[0]?.[0]?.[0]) ? contours[0] : contours;
    const flat = list.map((ring) => ring.flatMap((p) => [number(p?.[0], "polygon x"), number(p?.[1], "polygon y")]));
    if (!flat.length || flat.some((ring) => ring.length < 6)) throw new RangeError("a polygon needs at least 3 points");
    return new Shape(kernel.polygon(flat, 0));
  }

  function circle(diameter) {
    const r = size(diameter, "circle diameter") / 2, n = facets(r), ring = [];
    for (let i = 0; i < n; i++) ring.push([r * Math.cos(2 * Math.PI * i / n), r * Math.sin(2 * Math.PI * i / n)]);
    return polygon(ring);
  }

  function rect(x, y, { r = 0 } = {}) {
    const a = size(x, "rect x") / 2, b = size(y, "rect y") / 2, round = number(r, "corner radius r");
    const corners = [[1, 1], [-1, 1], [-1, -1], [1, -1]];
    if (round <= 0) return polygon(corners.map(([i, j]) => [i * a, j * b]));
    if (round > Math.min(a, b) + 1e-9) throw new RangeError(`corner radius ${round} is more than half of the ${x} x ${y} rectangle; ${Math.min(a, b)} is the most`);
    const q = Math.min(round, Math.min(a, b) - 1e-6), steps = facets(q) / 4, ring = [];
    corners.forEach(([i, j], k) => {
      for (let s = 0; s <= steps; s++) {
        const t = (k + s / steps) * Math.PI / 2;
        ring.push([i * (a - q) + q * Math.cos(t), j * (b - q) + q * Math.sin(t)]);
      }
    });
    return polygon(ring);
  }

  // slot is a rectangle with round ends, along x.
  function slot(length, width) {
    if (size(length, "slot length") <= size(width, "slot width")) return circle(width);
    return rect(length, width, { r: width / 2 });
  }

  // ngon is a regular polygon, measured across its flats.
  function ngon(sides, across) {
    const n = Math.round(size(sides, "ngon sides")), r = size(across, "ngon size") / 2 / Math.cos(Math.PI / n);
    return polygon(Array.from({ length: n }, (_, i) => [
      r * Math.cos((2 * i + 1) * Math.PI / n), r * Math.sin((2 * i + 1) * Math.PI / n)]));
  }

  // stroke draws a line of a width through points, with round ends and corners.
  function stroke(points, width) {
    const dots = points.map(([x, y]) => circle(width).move(x, y));
    const legs = dots.slice(1).map((dot, i) => new Shape(kernel.shapeHull([dots[i].handle, dot.handle])));
    return new Shape(kernel.shapeBoolean([...legs, ...dots].map((s) => s.handle), 0));
  }

  // text is a line of text centred on the origin; size is the height of a
  // capital letter.
  function text(content, { size: height = 10, bold = true } = {}) {
    const s = new Shape(kernel.text(String(content), size(height, "text size"), bold ? 1 : 0));
    const { center, size: [w] } = s.bounds;
    return w > 0 ? s.move(-center[0], -height / 2) : s;
  }

  // smooth turns corner points into a curve that runs through all of them. It
  // works on flat and on spatial points.
  function smooth(points, { steps = 12, closed = false } = {}) {
    const n = points.length, out = [];
    const at = (i) => points[closed ? (i + n) % n : Math.max(0, Math.min(n - 1, i))];
    for (let i = 0; i < (closed ? n : n - 1); i++) {
      for (let s = 0; s < steps; s++) {
        const t = s / steps, [a, b, c, d] = [at(i - 1), at(i), at(i + 1), at(i + 2)];
        out.push(b.map((_, k) => 0.5 * (2 * b[k] + (c[k] - a[k]) * t + (2 * a[k] - 5 * b[k] + 4 * c[k] - d[k]) * t * t
          + (3 * b[k] - a[k] - 3 * c[k] + d[k]) * t * t * t)));
      }
    }
    if (!closed) out.push(points[n - 1]);
    return out;
  }

  const words = { polygon, circle, rect, slot, ngon, stroke, text, smooth };
  Object.assign(internal, { Shape, facets, number, size, describe }, words);
  Object.assign(globalThis, words);
})(globalThis);
