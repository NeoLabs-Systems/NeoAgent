// The 3D side of the canvas page: millimetres, z up.
import {
  Box3, BufferAttribute, BufferGeometry, Color, DirectionalLight, DoubleSide, GridHelper, Group, HemisphereLight, LineBasicMaterial, LineSegments,
  Mesh as Drawn, MeshBasicMaterial, MeshStandardMaterial, PerspectiveCamera, Points, PointsMaterial, PlaneGeometry, Raycaster, Scene, ShadowMaterial,
  Vector2, Vector3, WebGLRenderer, PCFShadowMap,
} from "./vendor/three.module.js";
import { OrbitControls } from "./vendor/OrbitControls.js";
import { Mesh } from "./mesh.js";
import { Section } from "./section.js";
export { words } from "./words.js";

const looks = { angled: [0.62, -1, 0.62], front: [0, -1, 0], back: [0, 1, 0], left: [-1, 0, 0], right: [1, 0, 0], top: [0, -1e-4, 1], bottom: [0, -1e-4, -1] };

const icons = {
  fit: "M4 9V5.5A1.5 1.5 0 0 1 5.5 4H9M15 4h3.5A1.5 1.5 0 0 1 20 5.5V9M20 15v3.5a1.5 1.5 0 0 1-1.5 1.5H15M9 20H5.5A1.5 1.5 0 0 1 4 18.5V15M9.5 9.5h5v5h-5z",
  look: "M12 3.5 19.5 7.8v8.4L12 20.500 4.500 16.200V7.800zM4.700 8 12 12.200 19.300 8M12 12.200v8",
  section: "M4 4v16M8 6h8.500a2 2 0 0 1 2 2v8a2 2 0 0 1-2 2H8M12 6v12M16 9v6",
  ruler: "M4 15.500 15.500 4 20 8.500 8.500 20zM8 11.500l2 2M11 8.500l2.500 2.500M14 5.500l2 2",
};

export default function mount(stage, host) {
  const { t, el } = host;
  let renderer;
  try {
    renderer = new WebGLRenderer({ antialias: true, stencil: true, alpha: true });
  } catch {
    const sorry = el("div", { className: "empty" }, el("p", {}, t("no3d")));
    stage.append(sorry);
    return { show() {}, dispose: () => sorry.remove() };
  }
  return new Viewer(stage, host, renderer);
}

class Viewer {
  constructor(stage, host, renderer) {
    Object.assign(this, { stage, host, renderer, parts: [], hidden: new Set(), section: new Section(), ruler: undefined, turn: 0 });
    const css = getComputedStyle(document.documentElement);
    this.ink = new Color(css.getPropertyValue("--ink").trim());
    this.accent = new Color(css.getPropertyValue("--accent").trim());

    renderer.setPixelRatio(Math.min(devicePixelRatio, 2));
    renderer.shadowMap.enabled = true;
    renderer.shadowMap.type = PCFShadowMap;
    renderer.domElement.style.cssText = "position:absolute;inset:0;touch-action:none;outline-offset:-2px";
    renderer.domElement.tabIndex = 0;
    stage.prepend(renderer.domElement);

    this.scene = new Scene();
    this.camera = new PerspectiveCamera(24, 1, 1, 1000);
    this.camera.up.set(0, 0, 1);
    this.sun = new DirectionalLight(0xffffff, 2.3);
    this.sun.castShadow = true;
    this.sun.shadow.mapSize.set(2048, 2048);
    this.sun.shadow.radius = 5;
    this.lamp = new DirectionalLight(0xffffff, 1.3);
    this.camera.add(this.lamp);
    this.scene.add(this.camera, this.sun, this.sun.target, new HemisphereLight(0xffffff, 0xb8b2a4, 1.9));
    this.model = new Group();
    this.floor = new Group();
    this.marks = new Group();
    this.scene.add(this.model, this.floor, this.section.group, this.marks);

    this.orbit = new OrbitControls(this.camera, renderer.domElement);
    this.orbit.enableDamping = !matchMedia("(prefers-reduced-motion: reduce)").matches;
    this.orbit.dampingFactor = 0.12;
    this.orbit.listenToKeyEvents(renderer.domElement);
    this.orbit.addEventListener("change", () => this.draw());
    this.drawTools();
    this.listenForTaps();
    new ResizeObserver(() => this.resize()).observe(stage);
    this.resize();
  }

  // show loads a build. When another one is asked for meanwhile, that one wins.
  async show(build) {
    const turn = ++this.turn;
    const parts = await Promise.all(build.scene.parts.map(async (part) => {
      const response = await fetch(this.host.asset(build, part.asset));
      return response.ok && { ...part, mesh: new Mesh(await response.arrayBuffer()) };
    }));
    if (turn !== this.turn || parts.some((p) => !p)) return;
    this.clear();
    this.parts = parts.map((part) => this.addPart(part));
    this.bounds = new Box3().setFromObject(this.model);
    const size = this.bounds.getSize(new Vector3()).length() || 1;
    if (!this.size || size > 1.35 * this.size || size < 0.7 * this.size) this.fit(size);
    this.drawFloor(size);
    this.refresh();
    this.drawChips();
  }

  addPart(part) {
    const surface = new Drawn(part.mesh.geometry(), new MeshStandardMaterial({
      color: part.color, roughness: 0.62, metalness: 0, side: DoubleSide, polygonOffset: true, polygonOffsetFactor: 1, polygonOffsetUnits: 1,
    }));
    surface.castShadow = surface.receiveShadow = true;
    const lines = new LineSegments(part.mesh.outline(), new LineBasicMaterial({ color: 0x1c2117, transparent: true, opacity: 0.42 }));
    this.model.add(surface, lines);
    return { ...part, surface, lines, get visible() { return surface.visible; } };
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
  }

  // refresh applies what is hidden and where the model is cut.
  refresh() {
    for (const p of this.parts) {
      p.surface.visible = p.lines.visible = !this.hidden.has(p.name);
      p.surface.material.clippingPlanes = p.lines.material.clippingPlanes = this.section.planes;
      p.surface.material.clipShadows = true;
    }
    this.renderer.localClippingEnabled = Boolean(this.section.axis);
    this.section.fill(this.parts, this.bounds);
    this.draw();
  }

  drawFloor(size) {
    for (const o of this.floor.children) { o.geometry.dispose(); o.material.dispose(); }
    this.floor.clear();
    const step = [1, 5, 10, 50, 100, 500].find((s) => size / s < 40) ?? 1000, cells = 2 * Math.ceil((1.1 * size) / step);
    const grid = new GridHelper(cells * step, cells, this.ink, this.ink);
    grid.material.transparent = true;
    grid.material.opacity = 0.09;
    grid.material.depthWrite = false;
    grid.rotation.x = Math.PI / 2;
    const shade = new Drawn(new PlaneGeometry(8 * size, 8 * size), new ShadowMaterial({ opacity: this.host.theme === "dark" ? 0.4 : 0.16 }));
    shade.receiveShadow = true;
    this.floor.add(grid, shade);
    this.floor.position.z = this.bounds.min.z - size / 2000;

    const middle = this.bounds.getCenter(new Vector3()), light = this.sun.shadow.camera;
    this.sun.target.position.copy(middle);
    this.sun.position.copy(middle).add(new Vector3(-0.5, -0.65, 1.5).multiplyScalar(size));
    light.left = light.bottom = -size;
    light.right = light.top = size;
    light.near = size / 100;
    light.far = 4 * size;
    light.updateProjectionMatrix();
    this.sun.shadow.bias = -0.0004;
    this.sun.shadow.normalBias = size / 700;
  }

  // The camera.
  fit(size = this.bounds.getSize(new Vector3()).length(), look) {
    const middle = this.bounds.getCenter(new Vector3());
    const from = look ? new Vector3(...looks[look]) : this.size ? this.camera.position.clone().sub(this.orbit.target) : new Vector3(...looks.angled);
    const narrow = Math.min(1, this.camera.aspect);
    this.size = size;
    this.distance = (0.56 * size) / Math.sin((this.camera.fov * Math.PI) / 360) / narrow;
    this.orbit.target.copy(middle);
    this.camera.position.copy(middle).addScaledVector(from.normalize(), this.distance);
    this.camera.near = size / 200;
    this.camera.far = 30 * size;
    this.camera.updateProjectionMatrix();
    this.orbit.minDistance = size / 20;
    this.orbit.maxDistance = 6 * size;
    this.orbit.update();
    this.draw();
  }

  resize() {
    const { clientWidth: width, clientHeight: height } = this.stage;
    if (!width || !height) return;
    this.renderer.setSize(width, height);
    this.camera.aspect = width / height;
    this.camera.updateProjectionMatrix();
    this.draw();
  }

  // draw paints once per frame and only when something changed.
  draw() {
    if (this.waiting) return;
    this.waiting = requestAnimationFrame(() => {
      this.waiting = undefined;
      this.orbit.update();
      this.renderer.render(this.scene, this.camera);
      this.placeLabel();
    });
  }

  // The tools at the side.
  drawTools() {
    const { t, el, iconButton, menu, closeMenu } = this.host;
    const look = iconButton(icons.look, t("look"), () => menu(look, Object.keys(looks).map((name) => el("button", {
      type: "button", role: "menuitem", onclick: () => { closeMenu(); this.fit(undefined, name); },
    }, t(name)))));
    this.cut = iconButton(icons.section, t("section"), () => this.cutOpen(this.section.axis ? undefined : "y"), { pressed: false });
    this.rule = iconButton(icons.ruler, t("ruler"), () => this.setRuler(!this.ruler), { pressed: false });
    this.stage.append(el("div", { className: "tools", role: "toolbar" }, iconButton(icons.fit, t("fit"), () => this.bounds && this.fit()), look, this.cut, this.rule));
    this.info = el("div", { className: "card", hidden: true });
    this.slider = el("div", { className: "card", hidden: true });
    this.chips = el("div", { style: "display:contents" });
    this.host.tray.prepend(this.info, this.slider, this.chips);
    this.label = el("div", { className: "chip", hidden: true, style: "position:absolute;translate:-50% -50%;pointer-events:none" });
    this.stage.append(this.label);
  }

  drawChips() {
    const { el } = this.host;
    this.chips.replaceChildren(...(this.parts.length < 2 ? [] : this.parts.map((p) => {
      const chip = el("button", {
        type: "button", className: "chip", "aria-pressed": String(p.visible), onclick: () => {
          if (!this.hidden.delete(p.name)) this.hidden.add(p.name);
          this.select();
          this.refresh();
          chip.setAttribute("aria-pressed", String(p.visible));
        },
      }, el("span", { className: "dot" }), p.name);
      chip.style.setProperty("--dot", p.color);
      return chip;
    })));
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

  // A tap is a press that did not turn the model.
  listenForTaps() {
    const canvas = this.renderer.domElement;
    let from;
    canvas.addEventListener("pointerdown", (e) => { from = [e.clientX, e.clientY]; });
    canvas.addEventListener("pointerup", (e) => {
      if (!from || Math.hypot(e.clientX - from[0], e.clientY - from[1]) > 5) return;
      const hit = this.hit(e);
      if (this.ruler) this.measure(hit && this.snap(hit, e));
      else this.select(hit);
    });
    canvas.addEventListener("dblclick", () => this.bounds && this.fit());
    addEventListener("keydown", (e) => {
      if (e.key !== "Escape") return;
      this.setRuler(false);
      this.select();
    });
  }

  hit(event) {
    const box = this.renderer.domElement.getBoundingClientRect(), ray = new Raycaster();
    ray.setFromCamera(new Vector2(((event.clientX - box.left) / box.width) * 2 - 1, 1 - ((event.clientY - box.top) / box.height) * 2), this.camera);
    const hits = ray.intersectObjects(this.parts.filter((p) => p.visible).map((p) => p.surface));
    const first = hits.find((h) => this.section.planes.every((plane) => plane.distanceToPoint(h.point) >= 0));
    return first && { point: first.point, triangle: first.faceIndex, part: this.parts.find((p) => p.surface === first.object) };
  }

  number(value) { return new Intl.NumberFormat(document.documentElement.lang, { maximumFractionDigits: 2 }).format(value); }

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
    this.scene.add(this.face);

    const is = part.mesh.describe(face), mm = (v) => `${this.number(v)} mm`;
    const says = [
      is.kind === "flat" && `${t("size")} ${this.number(is.size[0])} × ${mm(is.size[1])}`,
      is.kind === "round" && `${t("diameter")} ${mm(is.diameter)}, ${t("length")} ${mm(is.length)}`,
      is.kind === "free" && `${t("area")} ${this.number(is.area)} mm²`,
    ].filter(Boolean)[0];
    this.info.replaceChildren(el("h2", {}, part.name), el("p", {}, says), origin && el("p", {}, t("madeBy", origin)),
      this.host.mention && origin && el("div", { className: "row" }, el("button", {
        type: "button", className: "button", onclick: () => this.host.mention(t("about", { part: part.name, ...origin })),
      }, t("ask"))) || "");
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
      const corner = part.mesh.corner(3 * triangle + k), seen = corner.clone().project(this.camera);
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
    const line = new BufferGeometry().setFromPoints(this.ends);
    this.marks.add(new Points(line, new PointsMaterial({ color: this.accent, size: 9, sizeAttenuation: false, depthTest: false })));
    if (this.ends.length < 2) return;
    this.marks.add(new LineSegments(line, new LineBasicMaterial({ color: this.accent, depthTest: false })));
    const [a, b] = this.ends, d = b.clone().sub(a);
    this.label.textContent = `${this.number(d.length())} mm`;
    this.label.hidden = false;
    this.label.title = `x ${this.number(Math.abs(d.x))}, y ${this.number(Math.abs(d.y))}, z ${this.number(Math.abs(d.z))}`;
  }

  placeLabel() {
    if (this.label.hidden) return;
    const [a, b] = this.ends, at = a.clone().add(b).multiplyScalar(0.5).project(this.camera);
    this.label.style.left = `${((at.x + 1) / 2) * this.stage.clientWidth}px`;
    this.label.style.top = `${((1 - at.y) / 2) * this.stage.clientHeight}px`;
  }
}
