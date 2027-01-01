// A 3D stage for viewers: millimetres, z up. It has the light, the floor, the
// camera and what a finger or a mouse does with it; what stands there is up to
// the viewer.
import {
  Box3, Color, DirectionalLight, GridHelper, Group, HemisphereLight, Mesh, PerspectiveCamera, PlaneGeometry, Quaternion, Raycaster, Scene, ShadowMaterial,
  Vector2, Vector3, WebGLRenderer, PCFShadowMap,
} from "./vendor/three.module.js";
import { OrbitControls } from "./vendor/OrbitControls.js";
import { addWords } from "./strings.js";

addWords({
  en: {
    fit: "Show all", look: "View", front: "Front", back: "Back", left: "Left", right: "Right", top: "Top", bottom: "Bottom", angled: "From the corner",
    no3d: "This device cannot show 3D here. The pictures and files work all the same.",
  },
  de: {
    fit: "Alles zeigen", look: "Ansicht", front: "Vorne", back: "Hinten", left: "Links", right: "Rechts", top: "Oben", bottom: "Unten", angled: "Schräg",
    no3d: "Dieses Gerät kann hier kein 3D zeigen. Bilder und Dateien gehen trotzdem.",
  },
});

const looks = { front: [0, -1, 0], back: [0, 1, 0], left: [-1, 0, 0], right: [1, 0, 0], top: [0, -1e-4, 1], bottom: [0, -1e-4, -1] };

const icons = {
  look: "M12 3.5 19.5 7.8v8.4L12 20.500 4.500 16.200V7.800zM4.700 8 12 12.200 19.300 8M12 12.200v8",
};

// openSpace makes a renderer, or says on the stage that there can be none.
export function openSpace(stage, { t, el }) {
  try {
    return new WebGLRenderer({ antialias: true, stencil: true, alpha: true });
  } catch {
    stage.append(el("div", { className: "empty" }, el("p", {}, t("no3d"))));
    return undefined;
  }
}

export class Space {
  // corner is where the first look comes from. A viewer may choose another one.
  corner = [0.62, -1, 0.62];

  constructor(stage, host, renderer) {
    Object.assign(this, { stage, host, renderer });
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
    this.sky = new HemisphereLight(0xffffff, 0xb8b2a4, 1.9);
    this.scene.add(this.camera, this.sun, this.sun.target, this.sky);
    this.model = new Group();
    this.floor = new Group();
    this.scene.add(this.model, this.floor);

    this.orbit = new OrbitControls(this.camera, renderer.domElement);
    this.orbit.enableDamping = !matchMedia("(prefers-reduced-motion: reduce)").matches;
    this.orbit.dampingFactor = 0.12;
    this.orbit.listenToKeyEvents(renderer.domElement);
    this.orbit.addEventListener("change", () => this.draw());
    this.listenForTaps();
    new ResizeObserver(() => this.resize()).observe(stage);
    this.resize();
  }

  // tools are the buttons every 3D view has: show all, and look from a side.
  tools() {
    const { t, el, iconButton, menu, closeMenu } = this.host;
    const look = iconButton(icons.look, t("look"), () => menu(look, ["angled", ...Object.keys(looks)].map((name) => el("button", {
      type: "button", role: "menuitem", onclick: () => { closeMenu(); this.fit(undefined, name); },
    }, t(name)))));
    return [iconButton("fit", t("fit"), () => this.bounds && this.fit()), look];
  }

  // settle takes the space that is now in use on the stage. The camera only moves
  // when that has another size than before.
  settle(bounds = new Box3().setFromObject(this.model)) {
    this.bounds = bounds;
    const size = this.bounds.getSize(new Vector3()).length() || 1;
    if (!this.size || size > 1.35 * this.size || size < 0.7 * this.size) this.fit(size);
    this.drawFloor(size);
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
    const shade = new Mesh(new PlaneGeometry(8 * size, 8 * size), new ShadowMaterial({ opacity: this.host.theme === "dark" ? 0.4 : 0.16 }));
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

  // fit shows all of it, from where the camera is or from one of the looks.
  fit(size = this.bounds.getSize(new Vector3()).length(), look) {
    const middle = this.bounds.getCenter(new Vector3());
    const from = look || !this.size ? new Vector3(...(looks[look] ?? this.corner)) : this.camera.position.clone().sub(this.orbit.target);
    this.size = size;
    this.distance = (0.56 * size) / Math.sin((this.camera.fov * Math.PI) / 360) / this.narrow;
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

  // angle is where the camera stands, seen from a thing on the stage: how many degrees
  // around from its front to the right, and above.
  angle(thing = this.model) {
    const { x, y, z } = this.camera.position.clone().sub(this.orbit.target).normalize().applyQuaternion(thing.getWorldQuaternion(new Quaternion()).invert());
    return [Math.atan2(x, -y), Math.asin(Math.max(-1, Math.min(1, z)))].map((a) => Math.round((1800 * a) / Math.PI) / 10);
  }

  // narrow is below 1 where the stage is higher than wide and shows less.
  get narrow() { return Math.min(1, this.camera.aspect); }

  resize() {
    const { clientWidth: width, clientHeight: height } = this.stage;
    if (!width || !height) return;
    this.renderer.setSize(width, height);
    const before = this.narrow;
    this.camera.aspect = width / height;
    // What was in view stays in view.
    const { position } = this.camera, { target } = this.orbit;
    position.sub(target).multiplyScalar(before / this.narrow).add(target);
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
      this.drawn?.();
    });
  }

  // A tap is a press that did not turn the model.
  listenForTaps() {
    const canvas = this.renderer.domElement;
    let from;
    canvas.addEventListener("pointerdown", (e) => { from = [e.clientX, e.clientY]; });
    canvas.addEventListener("pointerup", (e) => {
      if (from && Math.hypot(e.clientX - from[0], e.clientY - from[1]) <= 5) this.tapped(e);
    });
    canvas.addEventListener("dblclick", () => this.bounds && this.fit());
  }

  // tapped is for the viewer to answer.
  tapped() {}

  // under lists what lies under the pointer, the nearest first.
  under(event, objects) {
    const box = this.renderer.domElement.getBoundingClientRect(), ray = new Raycaster();
    ray.setFromCamera(new Vector2(((event.clientX - box.left) / box.width) * 2 - 1, 1 - ((event.clientY - box.top) / box.height) * 2), this.camera);
    return ray.intersectObjects(objects);
  }

  number(value) { return new Intl.NumberFormat(document.documentElement.lang, { maximumFractionDigits: 2 }).format(value); }
}
