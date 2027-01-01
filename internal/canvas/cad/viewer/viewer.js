// The 3D side of the canvas page: millimetres, z up.
import {
  Box3, BufferAttribute, BufferGeometry, DoubleSide, Group, LineBasicMaterial, LineSegments, Mesh as Drawn, MeshBasicMaterial, MeshStandardMaterial,
  Points, PointsMaterial, Vector3,
} from "../page/vendor/three.module.js";
import { openSpace, Space } from "../page/space.js";
import { Mesh } from "./mesh.js";
import { Motion } from "./motion.js";
import { Section } from "./section.js";
export { words } from "./words.js";

const crowd = 10; // parts and groups that still fit on the stage as chips

const icons = {
  section: "M4 4v16M8 6h8.500a2 2 0 0 1 2 2v8a2 2 0 0 1-2 2H8M12 6v12M16 9v6",
  ruler: "M4 15.500 15.500 4 20 8.500 8.500 20zM8 11.500l2 2M11 8.500l2.500 2.500M14 5.500l2 2",
};

export default function mount(stage, host) {
  const renderer = openSpace(stage, host);
  return renderer ? new Viewer(stage, host, renderer) : { show() {} };
}

class Viewer extends Space {
  constructor(stage, host, renderer) {
    super(stage, host, renderer);
    Object.assign(this, { parts: [], hidden: new Set(), section: new Section(), ruler: undefined, turn: 0 });
    this.marks = new Group();
    this.scene.add(this.section.group, this.marks);
    this.drawTools();
    addEventListener("keydown", (e) => {
      if (e.key !== "Escape") return;
      this.setRuler(false);
      this.select();
    });
  }

  // show loads a build. When another one is asked for meanwhile, that one wins.
  async show(build) {
    const turn = ++this.turn;
    let problem;
    const load = async (name) => {
      const response = await fetch(this.host.asset(build, name));
      if (!response.ok) throw new Error(`${response.status}`);
      return response.arrayBuffer();
    };
    const parts = await Promise.all(build.scene.parts.map(async (part) => ({
      ...part, mesh: new Mesh(await load(part.asset)), path: part.path && new Float32Array(await load(part.path)),
    }))).catch((error) => { problem = error; });
    if (turn !== this.turn) return;
    this.clear();
    if (problem) {
      this.drawChips();
      this.draw();
      throw problem;
    }
    this.parts = parts.map((part) => this.addPart(part));
    this.settle(this.frame());
    this.motion.show(build.scene.motion, this.parts);
    this.refresh();
    this.drawChips();
  }

  render() {
    const seen = this.parts.filter((p) => p.visible).map((p) => p.name);
    return { from: this.angle(), ...(seen.length && seen.length < this.parts.length && { only: seen }) };
  }

  addPart(part) {
    const surface = new Drawn(part.mesh.geometry(), new MeshStandardMaterial({
      color: part.color, roughness: 0.62, metalness: 0, side: DoubleSide, polygonOffset: true, polygonOffsetFactor: 1, polygonOffsetUnits: 1,
      ...(part.material === "glass" && { transparent: true, opacity: 0.4, depthWrite: false }),
    }));
    surface.castShadow = surface.receiveShadow = true;
    const lines = new LineSegments(part.mesh.outline(), new LineBasicMaterial({ color: 0x1c2117, transparent: true, opacity: 0.42 }));
    const node = new Group().add(surface, lines);
    this.model.add(node);
    return { ...part, node, surface, lines, get visible() { return node.visible; } };
  }

  // frame is the space of the model, and of the props around it as far as they leave
  // the model large enough to see.
  frame() {
    const all = new Box3().setFromObject(this.model), own = new Box3();
    for (const p of this.parts) if (!p.prop) own.expandByObject(p.node);
    return all.intersect(own.expandByScalar(own.getSize(new Vector3()).length() / 3));
  }

  clear() {
    this.select();
    this.measure();
    for (const p of this.parts) {
      for (const o of [p.surface, p.lines]) {
        o.geometry.dispose();
        o.material.dispose();
      }
    }
    this.model.clear();
    this.parts = [];
  }

  // refresh applies what is hidden and where the model is cut.
  refresh() {
    for (const p of this.parts) {
      p.node.visible = !this.hidden.has(p.name);
      p.surface.material.clippingPlanes = p.lines.material.clippingPlanes = this.section.planes;
      p.surface.material.clipShadows = true;
    }
    this.renderer.localClippingEnabled = Boolean(this.section.axis);
    this.section.fill(this.parts, this.bounds);
    this.draw();
  }

  // The tools at the side.
  drawTools() {
    const { t, el, iconButton } = this.host;
    this.cut = iconButton(icons.section, t("section"), () => this.cutOpen(this.section.axis ? undefined : "y"), { pressed: false });
    this.rule = iconButton(icons.ruler, t("ruler"), () => this.setRuler(!this.ruler), { pressed: false });
    this.stage.append(el("div", { className: "tools", role: "toolbar" }, this.tools(), this.cut, this.rule));
    this.info = el("div", { className: "card", hidden: true });
    this.slider = el("div", { className: "card", hidden: true });
    this.chips = el("div", { style: "display:contents" });
    this.motion = new Motion(this.host, { started: () => { this.select(); this.measure(); }, moved: () => this.draw() });
    this.host.tray.prepend(this.info, this.motion.card, this.slider, this.chips);
    this.label = el("div", { className: "chip", hidden: true, style: "position:absolute;translate:-50% -50%;pointer-events:none" });
    this.stage.append(this.label);
  }

  // drawChips lists what can be hidden: groups, and parts that are in none.
  drawChips() {
    const { t, el, menu } = this.host, entries = new Map();
    for (const p of this.parts) {
      const key = p.group ? `group ${p.group}` : `part ${p.name}`;
      if (!entries.has(key)) entries.set(key, { name: p.group || p.name, parts: [] });
      entries.get(key).parts.push(p);
    }
    const chips = [...entries.values()].map((entry) => this.chip(entry));
    if (chips.length > crowd) {
      const all = el("button", { type: "button", className: "chip", onclick: () => menu(all, el("div", { className: "chips" }, chips)) }, t("parts", { count: chips.length }));
      this.chips.replaceChildren(all);
    } else {
      this.chips.replaceChildren(...(chips.length < 2 ? [] : chips));
    }
  }

  chip({ name, parts }) {
    const { el } = this.host, seen = () => String(parts.some((p) => p.visible));
    const prop = parts.every((p) => p.prop);
    const chip = el("button", {
      type: "button", className: prop ? "chip prop" : "chip", title: prop ? this.host.t("prop") : "", "aria-pressed": seen(), onclick: () => {
        const hide = parts.some((p) => p.visible);
        for (const p of parts) hide ? this.hidden.add(p.name) : this.hidden.delete(p.name);
        this.select();
        this.refresh();
        chip.setAttribute("aria-pressed", seen());
      },
    }, el("span", { className: "dot" }), name);
    chip.style.setProperty("--dot", (parts.find((p) => !p.bought) ?? parts[0]).color);
    return chip;
  }

  cutOpen(axis) {
    const { t, el } = this.host;
    this.section.axis = axis;
    this.cut.setAttribute("aria-pressed", String(Boolean(axis)));
    this.slider.hidden = !axis;
    if (axis) {
      const value = el("span", { className: "number" });
      const range = el("input", { type: "range", min: 0, max: 1, step: 0.002, "aria-label": t("at"), oninput: () => move(Number(range.value)) });
      const move = (at) => {
        this.section.at = at;
        this.section.place(this.bounds);
        range.style.setProperty("--at", `${100 * at}%`);
        value.textContent = `${axis} = ${this.number(this.section.position)} mm`;
        this.draw();
      };
      this.slider.replaceChildren(
        el("div", { className: "segments", role: "group", "aria-label": t("axis") }, ["x", "y", "z"].map((a) => el("button", { type: "button", "aria-pressed": String(a === axis), onclick: () => this.cutOpen(a) }, a.toUpperCase()))),
        range, value);
      this.select();
      this.refresh();
      range.value = this.section.at;
      move(this.section.at);
    } else {
      this.refresh();
    }
  }

  tapped(event) {
    const hit = this.hit(event);
    if (!this.ruler) this.select(hit);
    else if (hit) this.measure(this.snap(hit, event));
  }

  hit(event) {
    const hits = this.under(event, this.parts.filter((p) => p.visible).map((p) => p.surface));
    const first = hits.find((h) => this.section.planes.every((plane) => plane.distanceToPoint(h.point) >= 0));
    return first && { point: first.point, triangle: first.faceIndex, part: this.parts.find((p) => p.surface === first.object) };
  }

  // select marks the face that was tapped and says what it is.
  select(hit) {
    const { t, el } = this.host;
    this.face?.geometry.dispose();
    this.face?.removeFromParent();
    this.face = undefined;
    this.info.hidden = !hit;
    this.draw();
    if (!hit) return;
    const { part, triangle } = hit;
    const at = part.origins.findLastIndex((o) => o.from <= triangle), origin = part.origins[at];
    const face = part.mesh.face(triangle, [origin?.from ?? 0, part.origins[at + 1]?.from ?? part.mesh.count]);
    const corners = new Float32Array(9 * face.length);
    face.forEach((f, i) => corners.set(part.surface.geometry.attributes.position.array.subarray(9 * f, 9 * f + 9), 9 * i));
    this.face = new Drawn(new BufferGeometry().setAttribute("position", new BufferAttribute(corners, 3)),
      new MeshBasicMaterial({ color: this.accent, transparent: true, opacity: 0.6, side: DoubleSide, clippingPlanes: this.section.planes }));
    part.node.add(this.face);

    const is = part.mesh.describe(face), mm = (v) => `${this.number(v)} mm`;
    const says = [
      is.kind === "flat" && `${t("size")} ${this.number(is.size[0])} × ${mm(is.size[1])}`,
      is.kind === "round" && `${t("diameter")} ${mm(is.diameter)}, ${t("length")} ${mm(is.length)}`,
      is.kind === "free" && `${t("area")} ${this.number(is.area)} mm²`,
    ].filter(Boolean)[0];
    const stock = [part.count > 1 && t("pieces", part), part.bought && t("bought"), part.prop && t("prop")].filter(Boolean).join(", ");
    this.info.replaceChildren(...[
      el("h2", {}, part.name), stock && el("p", {}, stock), el("p", {}, says), origin && el("p", {}, t("madeBy", origin)),
      el("div", { className: "row" },
        this.host.mention && origin && el("button", {
          type: "button", className: "button", onclick: () => this.host.mention(t("about", { part: part.name, ...origin })),
        }, t("ask")),
        this.parts.length > 1 && el("button", {
          type: "button", className: "button quiet", onclick: () => { this.hidden.add(part.name); this.select(); this.refresh(); this.drawChips(); },
        }, t("hide"))),
    ].filter(Boolean));
  }

  // The ruler: two taps give a distance.
  setRuler(on) {
    this.ruler = on;
    this.rule.setAttribute("aria-pressed", String(on));
    this.renderer.domElement.style.cursor = on ? "crosshair" : "";
    this.select();
    this.measure();
    if (on) this.host.say(this.host.t("rulerHelp"));
  }

  // snap takes the nearest corner when the tap was close to one.
  snap({ point, triangle, part }, event) {
    const box = this.renderer.domElement.getBoundingClientRect();
    const near = [0, 1, 2].map((k) => {
      const corner = part.node.localToWorld(part.mesh.corner(3 * triangle + k)), seen = corner.clone().project(this.camera);
      return { corner, far: Math.hypot(((seen.x + 1) / 2) * box.width + box.left - event.clientX, ((1 - seen.y) / 2) * box.height + box.top - event.clientY) };
    }).sort((a, b) => a.far - b.far)[0];
    return near.far < 14 ? near.corner : point.clone();
  }

  measure(point) {
    for (const o of this.marks.children) { o.geometry.dispose(); o.material.dispose(); }
    this.marks.clear();
    this.label.hidden = true;
    this.ends = point ? [...(this.ends?.length === 1 ? this.ends : []), point] : [];
    this.draw();
    if (!this.ends.length) return;
    const line = new BufferGeometry().setFromPoints(this.ends), look = { color: this.accent, depthTest: false, transparent: true };
    this.marks.add(new Points(line, new PointsMaterial({ ...look, size: 9, sizeAttenuation: false })));
    if (this.ends.length === 2) this.marks.add(new LineSegments(line, new LineBasicMaterial(look)));
    for (const o of this.marks.children) o.renderOrder = 1e4; // over everything else
    if (this.ends.length < 2) return;
    const [a, b] = this.ends, d = b.clone().sub(a);
    this.label.textContent = `${this.number(d.length())} mm`;
    this.label.hidden = false;
    this.label.title = `x ${this.number(Math.abs(d.x))}, y ${this.number(Math.abs(d.y))}, z ${this.number(Math.abs(d.z))}`;
  }

  // The label of the ruler goes along with the model.
  drawn() {
    if (this.label.hidden) return;
    const [a, b] = this.ends, at = a.clone().add(b).multiplyScalar(0.5).project(this.camera);
    this.label.style.left = `${((at.x + 1) / 2) * this.stage.clientWidth}px`;
    this.label.style.top = `${((1 - at.y) / 2) * this.stage.clientHeight}px`;
  }
}
