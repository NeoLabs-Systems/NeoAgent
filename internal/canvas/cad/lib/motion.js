// Motion: parts that move while a cycle runs, the poses the viewer plays, and
// what runs into each other on the way.
(({ kernel, internal }) => {
  const { Pose, number, size, describe } = internal, { REST, apply, after, back } = internal.matrix;
  const MOMENTS = 23; // where a cycle is checked: a prime, so that teeth meet in ever new places
  const FEWEST = 5; // moments that are checked whatever it takes
  const EFFORT = 1.5e6; // triangles to compare before no further moment is checked
  const FRAMES = [48, 768];
  const TURN = Math.PI / 3, OFF = 0.3; // how far a part may turn from one frame to the next, and be off its way between them

  const cycle = internal.cycle = { until: 1, seconds: 4, checked: 0 };

  // cycle says how far t runs from 0 and how long that takes.
  function setCycle({ until = 1, seconds = 4 } = {}) {
    Object.assign(cycle, { until: size(until, "until"), seconds: size(seconds, "seconds") });
  }

  // pose asks a motion where its part is at t.
  internal.pose = function pose(motion, t) {
    if (typeof motion !== "function") throw new TypeError(`motion is a function such as (p, t) => p.turn("z", 360 * t), got ${describe(motion)}`);
    const at = motion(new Pose(), t);
    if (!(at instanceof Pose)) throw new TypeError(`motion must return its first argument, moved or turned, got ${describe(at)}`);
    return at.matrix;
  };

  const poseOf = (p, t) => (p.motion ? after(p.start, internal.pose(p.motion, t)) : REST);
  const still = (m) => m.every((v, i) => Math.abs(v - REST[i]) < 1e-7);

  // seven is a pose as the shift of a point and a quaternion.
  function seven(m, point) {
    const [xx, xy, xz, yx, yy, yz, zx, zy, zz] = m, trace = xx + yy + zz;
    let q;
    if (trace > 0) q = [yz - zy, zx - xz, xy - yx, trace + 1];
    else if (xx > yy && xx > zz) q = [1 + xx - yy - zz, xy + yx, xz + zx, yz - zy];
    else if (yy > zz) q = [xy + yx, 1 + yy - xx - zz, yz + zy, zx - xz];
    else q = [xz + zx, yz + zy, 1 + zz - xx - yy, xy - yx];
    const length = Math.hypot(...q);
    return [...apply(m, point).map((v, i) => v - point[i]), ...q.map((v) => v / length)];
  }

  // follow notes the poses of a part, and how many times more of them it takes
  // to join them by even steps. It turns around its middle: that keeps what spins
  // in place exactly there.
  function follow(p, count) {
    let need = 0;
    p.pivot = p.box.center;
    p.poses = [];
    for (let i = 0; i <= count; i++) {
      const now = seven(poseOf(p, cycle.until * i / count), p.pivot), before = p.poses.at(-1);
      if (before) {
        const alike = now[3] * before[3] + now[4] * before[4] + now[5] * before[5] + now[6] * before[6];
        if (alike < 0) for (let k = 3; k < 7; k++) now[k] = -now[k];
        const angle = 2 * Math.acos(Math.min(1, Math.abs(alike)));
        const off = Math.hypot(now[0] - before[0], now[1] - before[1], now[2] - before[2]) / 2 * Math.tan(angle / 4);
        need = Math.max(need, angle / TURN, Math.sqrt(off / OFF));
      }
      p.poses.push(now);
    }
    return need;
  }

  // frames gives every moving part its poses and returns how many steps they are.
  internal.frames = function frames(parts) {
    const moving = parts.filter((p) => p.motion), [least, most] = FRAMES;
    for (let count = moving.length && least; ;) {
      const need = Math.max(0, ...moving.map((p) => follow(p, count)));
      if (need <= 1 || count >= most) return count;
      count = Math.min(most, count * Math.ceil(need));
    }
  };

  const reach = ({ min, max }, m) => {
    const at = [0, 1, 2, 3, 4, 5, 6, 7].map((i) => apply(m, [i & 1 ? max[0] : min[0], i & 2 ? max[1] : min[1], i & 4 ? max[2] : min[2]]));
    return { min: [0, 1, 2].map((k) => Math.min(...at.map((p) => p[k]))), max: [0, 1, 2].map((k) => Math.max(...at.map((p) => p[k]))) };
  };

  internal.apart = (p, q, near = 0) => p.min.some((v, i) => v - near > q.max[i] || q.min[i] - near > p.max[i]);

  // meet is the space that the pieces of two parts share, the second one put
  // somewhere else, and how deep they are in each other: round bodies are made of
  // flat faces, so those that touch overlap by a hair.
  internal.meet = function meet(a, b, way) {
    const met = { volume: 0, depth: 0, effort: 0 };
    for (const q of b.pieces) {
      const box = way ? reach(q.box, way) : q.box, close = a.pieces.filter((p) => !internal.apart(p.box, box));
      if (!close.length) continue;
      const there = way ? kernel.transform(q.handle, way) : q.handle;
      for (const p of close) {
        const [volume, area] = kernel.info(kernel.boolean([p.handle, there], 2));
        met.volume += volume;
        met.depth = Math.max(met.depth, area ? 2 * volume / area : 0);
        met.effort += p.triangles + q.triangles;
      }
    }
    return met;
  };

  // clashes finds parts that run into each other while they move. known says how
  // deep two parts are in each other at rest.
  internal.clashes = function clashes(parts, known) {
    const pairs = [];
    parts.forEach((a, i) => parts.slice(i + 1).forEach((b) => {
      if ((a.motion || b.motion) && a.motion !== b.motion) pairs.push({ a, b, depth: internal.CONTACT + known(a, b) });
    }));
    let effort = 0, checked = 0;
    while (pairs.length && checked < MOMENTS - 1 && (checked < FEWEST || effort < EFFORT)) {
      const t = cycle.until * (9 * ++checked % MOMENTS) / MOMENTS;
      const at = new Map(parts.map((p) => { const pose = poseOf(p, t); return [p, { pose, box: p.motion ? reach(p.box, pose) : p.box }]; }));
      for (const pair of pairs) {
        const a = at.get(pair.a), b = at.get(pair.b);
        if (internal.apart(a.box, b.box)) continue;
        const way = after(b.pose, back(a.pose));
        if (still(way)) continue;
        const met = internal.meet(pair.a, pair.b, way);
        effort += met.effort;
        if (met.depth > pair.depth) Object.assign(pair, met, { t });
      }
    }
    cycle.checked = checked;
    return pairs.filter((pair) => pair.t);
  };

  Object.assign(globalThis, { cycle: setCycle });
})(globalThis);
