// Placing: move, rotate and turn, the same for bodies and for the poses that
// parts take while they move. A matrix is the images of x, y and z, then the shift.
(({ internal }) => {
  const { number, describe } = internal;
  const REST = [1, 0, 0, 0, 1, 0, 0, 0, 1, 0, 0, 0];

  const apply = (m, [x, y, z], shift = 1) => [0, 1, 2].map((i) => m[i] * x + m[3 + i] * y + m[6 + i] * z + shift * m[9 + i]);
  // after is the matrix that does first, then second.
  const after = (first, second) => [0, 3, 6, 9].flatMap((c) => apply(second, first.slice(c, c + 3), c === 9 ? 1 : 0));
  // back undoes a matrix that only moves and turns.
  function back(m) {
    const r = [m[0], m[3], m[6], m[1], m[4], m[7], m[2], m[5], m[8]];
    return [...r, ...apply([...r, 0, 0, 0], m.slice(9)).map((v) => -v)];
  }

  function direction(axis, what) {
    const v = { x: [1, 0, 0], y: [0, 1, 0], z: [0, 0, 1] }[axis] ?? axis;
    if (!Array.isArray(v) || v.length !== 3) throw new RangeError(`${what} takes "x", "y", "z" or a direction [x, y, z], got ${describe(axis)}`);
    const length = Math.hypot(...v.map((c) => number(c, `${what} direction`)));
    if (!length) throw new RangeError(`${what} needs a direction that is not [0, 0, 0]`);
    return v.map((c) => c / length);
  }

  const words = {
    move(x = 0, y = 0, z = 0) { return this.transform([1, 0, 0, 0, 1, 0, 0, 0, 1, number(x, "x"), number(y, "y"), number(z, "z")]); },

    // rotate turns around x, then y, then z, through the origin.
    rotate(x = 0, y = 0, z = 0) {
      const [a, b, c] = [x, y, z].map((d) => number(d, "rotate") * Math.PI / 180);
      const [ca, sa, cb, sb, cc, sc] = [Math.cos(a), Math.sin(a), Math.cos(b), Math.sin(b), Math.cos(c), Math.sin(c)];
      return this.transform([
        cb * cc, cb * sc, -sb,
        sa * sb * cc - ca * sc, sa * sb * sc + ca * cc, sa * cb,
        ca * sb * cc + sa * sc, ca * sb * sc - sa * cc, ca * cb,
        0, 0, 0]);
    },

    // turn turns around a line through a point.
    turn(axis, degrees, through = [0, 0, 0]) {
      const [x, y, z] = direction(axis, "turn"), a = number(degrees, "turn") * Math.PI / 180;
      const c = Math.cos(a), s = Math.sin(a), k = 1 - c;
      const r = [x * x * k + c, x * y * k + z * s, x * z * k - y * s, x * y * k - z * s, y * y * k + c, y * z * k + x * s, x * z * k + y * s, y * z * k - x * s, z * z * k + c];
      const p = through.map((v) => number(v, "a point to turn around")), q = apply([...r, 0, 0, 0], p);
      return this.transform([...r, p[0] - q[0], p[1] - q[1], p[2] - q[2]]);
    },
  };

  // Pose is where a part is while it moves, compared to where it was put.
  class Pose {
    constructor(matrix = REST) { this.matrix = matrix; }
    transform(matrix) { return new Pose(after(this.matrix, matrix)); }
  }
  Object.assign(Pose.prototype, words);

  Object.assign(internal, { placing: words, Pose, matrix: { REST, apply, after, back } });
})(globalThis);
