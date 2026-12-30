// Reading meshes, and finding out what a face is.
import { BufferAttribute, BufferGeometry, Vector3 } from "../page/vendor/three.module.js";

const crease = Math.cos((30 * Math.PI) / 180);

// Mesh is one part as the server sends it: the counts of points and triangles,
// x, y and z of every point, the corners of every triangle.
export class Mesh {
  constructor(buffer) {
    const [points, triangles] = new Uint32Array(buffer, 0, 2);
    this.points = new Float32Array(buffer, 8, 3 * points);
    this.corners = new Uint32Array(buffer, 8 + 12 * points, 3 * triangles);
    this.count = triangles;
    this.weld();
    this.measureFaces();
  }

  // weld gives points at the same place the same id, so that neighbours are found.
  weld() {
    const at = new Map();
    this.ids = new Uint32Array(this.corners.length);
    this.corners.forEach((p, i) => {
      const key = `${this.points[3 * p]},${this.points[3 * p + 1]},${this.points[3 * p + 2]}`;
      if (!at.has(key)) at.set(key, at.size);
      this.ids[i] = at.get(key);
    });
    this.welded = at.size;
  }

  corner(i, into = new Vector3()) { return into.fromArray(this.points, 3 * this.corners[i]); }

  measureFaces() {
    this.normals = new Float32Array(3 * this.count);
    this.areas = new Float32Array(this.count);
    const a = new Vector3(), b = new Vector3(), c = new Vector3();
    for (let t = 0; t < this.count; t++) {
      this.corner(3 * t, a);
      this.corner(3 * t + 1, b).sub(a);
      this.corner(3 * t + 2, c).sub(a);
      b.cross(c);
      this.areas[t] = b.length() / 2;
      b.normalize().toArray(this.normals, 3 * t);
    }
  }

  alike(s, t, limit) {
    const n = this.normals;
    return n[3 * s] * n[3 * t] + n[3 * s + 1] * n[3 * t + 1] + n[3 * s + 2] * n[3 * t + 2] >= limit;
  }

  // geometry has smooth normals inside curved faces and sharp ones at edges.
  geometry() {
    const around = Array.from({ length: this.welded }, () => []);
    this.ids.forEach((id, i) => around[id].push((i / 3) | 0));
    const positions = new Float32Array(9 * this.count), normals = new Float32Array(9 * this.count);
    for (let i = 0; i < 3 * this.count; i++) {
      const t = (i / 3) | 0, p = 3 * this.corners[i];
      let x = 0, y = 0, z = 0;
      for (const s of around[this.ids[i]]) {
        if (!this.alike(s, t, crease)) continue;
        x += this.normals[3 * s] * this.areas[s];
        y += this.normals[3 * s + 1] * this.areas[s];
        z += this.normals[3 * s + 2] * this.areas[s];
      }
      const length = Math.hypot(x, y, z);
      for (const [k, v] of [x, y, z].entries()) {
        positions[3 * i + k] = this.points[p + k];
        normals[3 * i + k] = length ? v / length : this.normals[3 * t + k];
      }
    }
    return new BufferGeometry().setAttribute("position", new BufferAttribute(positions, 3)).setAttribute("normal", new BufferAttribute(normals, 3));
  }

  // neighbours lists the triangles by the edge they share.
  neighbours() {
    if (this.edges) return this.edges;
    this.edges = new Map();
    for (let i = 0; i < 3 * this.count; i++) {
      const key = this.edgeKey(i);
      this.edges.set(key, [...(this.edges.get(key) ?? []), (i / 3) | 0]);
    }
    return this.edges;
  }

  edgeKey(i) {
    const a = this.ids[i], b = this.ids[i % 3 === 2 ? i - 2 : i + 1];
    return a < b ? a * this.welded + b : b * this.welded + a;
  }

  // outline holds the lines where the surface breaks.
  outline() {
    const lines = [];
    const seen = new Set();
    for (let i = 0; i < 3 * this.count; i++) {
      const key = this.edgeKey(i);
      if (seen.has(key)) continue;
      seen.add(key);
      const [s, t] = this.neighbours().get(key);
      if (t !== undefined && this.alike(s, t, crease)) continue;
      const a = 3 * this.corners[i], b = 3 * this.corners[i % 3 === 2 ? i - 2 : i + 1];
      lines.push(this.points[a], this.points[a + 1], this.points[a + 2], this.points[b], this.points[b + 1], this.points[b + 2]);
    }
    return new BufferGeometry().setAttribute("position", new BufferAttribute(new Float32Array(lines), 3));
  }

  // face collects the triangles that make one face with the given one, inside
  // the range of triangles that one line of the model made.
  face(start, [from, to]) {
    const found = new Set([start]), next = [start];
    while (next.length) {
      const t = next.pop();
      for (let i = 3 * t; i < 3 * t + 3; i++) {
        for (const s of this.neighbours().get(this.edgeKey(i))) {
          if (s < from || s >= to || found.has(s) || !this.alike(s, t, crease)) continue;
          found.add(s);
          next.push(s);
        }
      }
    }
    return [...found];
  }

  // describe measures a face: flat with its size, round with its diameter, or
  // just its area.
  describe(face) {
    const area = face.reduce((sum, t) => sum + this.areas[t], 0);
    const normal = (t) => new Vector3().fromArray(this.normals, 3 * t);
    const first = normal(face[0]);
    let away = face[0], least = 1;
    for (const t of face) {
      const d = normal(t).dot(first);
      if (Math.abs(d) < least) [least, away] = [Math.abs(d), t];
    }
    if (least > 0.9999) return { kind: "flat", area, ...this.extent(face, first) };
    const axis = first.clone().cross(normal(away)).normalize();
    if (face.every((t) => Math.abs(normal(t).dot(axis)) < 0.01)) {
      const round = this.circle(face, axis);
      if (round) return { kind: "round", area, ...round };
    }
    return { kind: "free", area };
  }

  // across gives two directions at right angles to one, along x, y and z where
  // it can.
  across(axis) {
    const u = [new Vector3(1, 0, 0), new Vector3(0, 1, 0), new Vector3(0, 0, 1)]
      .sort((a, b) => Math.abs(a.dot(axis)) - Math.abs(b.dot(axis)))[0].projectOnPlane(axis).normalize();
    return [u, axis.clone().cross(u)];
  }

  range(face, direction) {
    let low = Infinity, high = -Infinity;
    const p = new Vector3();
    for (const t of face) {
      for (let i = 3 * t; i < 3 * t + 3; i++) {
        const d = this.corner(i, p).dot(direction);
        low = Math.min(low, d);
        high = Math.max(high, d);
      }
    }
    return high - low;
  }

  extent(face, normal) {
    const [u, v] = this.across(normal);
    return { size: [this.range(face, u), this.range(face, v)] };
  }

  // circle fits one through the corners seen along the axis.
  circle(face, axis) {
    const [u, v] = this.across(axis), at = [];
    for (const t of face) for (let i = 3 * t; i < 3 * t + 3; i++) { const p = this.corner(i); at.push([p.dot(u), p.dot(v)]); }
    const n = at.length, mx = at.reduce((s, p) => s + p[0], 0) / n, my = at.reduce((s, p) => s + p[1], 0) / n;
    let xx = 0, xy = 0, yy = 0, xr = 0, yr = 0;
    for (const [px, py] of at) {
      const x = px - mx, y = py - my, r = x * x + y * y;
      xx += x * x; xy += x * y; yy += y * y; xr += x * r; yr += y * r;
    }
    const d = 2 * (xx * yy - xy * xy);
    if (Math.abs(d) < 1e-9) return undefined;
    const cx = mx + (yy * xr - xy * yr) / d, cy = my + (xx * yr - xy * xr) / d;
    const radii = at.map(([x, y]) => Math.hypot(x - cx, y - cy));
    const radius = radii.reduce((s, r) => s + r, 0) / n;
    if (radii.some((r) => Math.abs(r - radius) > 0.01 * radius + 0.01)) return undefined;
    return { diameter: 2 * radius, length: this.range(face, axis) };
  }
}
