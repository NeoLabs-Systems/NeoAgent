// The finished board in 3D, as it will lie on a table.
import {
  BackSide, BoxGeometry, BufferAttribute, BufferGeometry, DoubleSide, FrontSide, Group, Mesh, MeshBasicMaterial, MeshStandardMaterial, NeutralToneMapping,
  PMREMGenerator, RingGeometry, Scene, SRGBColorSpace, TextureLoader, Vector3,
} from "../page/vendor/three.module.js";
import { Space } from "../page/space.js";

const icons = {
  flip: "M4 12a8 8 0 0 1 13.7-5.6L20 8.5M20 4v4.5h-4.5M20 12a8 8 0 0 1-13.7 5.6L4 15.5M4 20v-4.5h4.5",
  lift: "M4 18.5 12 21l8-2.5M12 14V3.5M8 7l4-3.5L16 7",
  bare: "M6 7h12v10H6zM9 7V4M15 7V4M9 20v-3M15 20v-3",
};

const lifted = 7; // mm

// studio is what metal and lacquer mirror: a bright room with a lamp above.
function studio(renderer) {
  const room = new Scene();
  const add = (size, at, brightness, side = FrontSide) => {
    const box = new Mesh(new BoxGeometry(...size), new MeshBasicMaterial({ side }));
    box.material.color.setScalar(brightness);
    box.position.set(...at);
    room.add(box);
  };
  add([20, 20, 14], [0, 0, 3], 0.55, BackSide);
  add([7, 5, 0.2], [-3, -2, 8.5], 9);
  add([0.2, 9, 4], [9, 0, 4], 3.5);
  add([9, 0.2, 3], [0, 9, 3], 2);
  add([18, 18, 0.2], [0, 0, -3.5], 0.9);
  const maker = new PMREMGenerator(renderer), { texture } = maker.fromScene(room, 0.03);
  maker.dispose();
  for (const { geometry, material } of room.children) { geometry.dispose(); material.dispose(); }
  return texture;
}

export class Solid extends Space {
  corner = [0.45, -1, 1.15]; // a board is seen best from above

  constructor(pane, host, renderer, pick) {
    super(pane, host, renderer);
    Object.assign(this, { pick, hidden: new Set(), parts: [], turn: 0, picked: {}, pose: { over: 0, up: 0 }, goal: { over: 0, up: 0 } });
    renderer.toneMapping = NeutralToneMapping;
    this.scene.environment = studio(renderer);
    this.scene.environmentIntensity = 0.75;
    this.sky.intensity = 0.35;
    this.sun.intensity = 1.9;
    this.lamp.intensity = 0.25;
    this.board = new Group(); // its middle is what it turns around
    this.marks = new Group();
    this.model.add(this.board);

    const { t, el, iconButton } = host;
    this.over = iconButton(icons.flip, t("flip"), () => this.toggle("over", this.over), { pressed: false });
    this.off = iconButton(icons.lift, t("lift"), () => this.toggle("up", this.off), { pressed: false });
    this.bare = iconButton(icons.bare, t("bare"), () => this.hide(this.parts.some((p) => p.node.visible) ? this.parts.map((p) => p.comp) : []), { pressed: false });
    pane.append(el("div", { className: "tools below", role: "toolbar" }, this.tools(), this.over, this.off, this.bare));
  }

  // show loads a build. When another one is asked for meanwhile, that one wins.
  async show(scene, address) {
    const turn = ++this.turn, loader = new TextureLoader();
    let problem;
    const pictures = ["top", "back"].flatMap((face) => ["", "-finish", "-relief"].map((what) => face + what));
    const [file, ...loaded] = await Promise.all([
      fetch(address("solids.bin")).then((r) => (r.ok ? r.arrayBuffer() : Promise.reject(new Error(`${r.status}`)))),
      ...pictures.map((name) => loader.loadAsync(address(`${name}.png`))),
    ]).catch((error) => { problem = error; return []; });
    if (turn !== this.turn) {
      for (const texture of loaded) texture.dispose();
      return;
    }
    this.clear();
    if (problem) {
      this.draw();
      throw problem;
    }
    this.about = scene;
    this.textures = Object.fromEntries(pictures.map((name, i) => [name, loaded[i]]));
    for (const texture of loaded) texture.anisotropy = this.renderer.capabilities.getMaxAnisotropy();
    this.build(scene, file);
    this.hidden = new Set([...this.hidden].filter((ref) => scene.components.some((c) => c.ref === ref)));
    this.apply();
    this.settle();
    this.refresh();
    this.mark(this.picked);
  }

  build({ board, components, solids, grain }, file) {
    const { width, height, thickness } = board, materials = new Map();
    this.board.position.set(width / 2, height / 2, -thickness / 2);
    const inner = new Group();
    inner.position.set(-width / 2, -height / 2, thickness / 2);
    this.board.add(inner);
    let at = 0;
    const take = (Kind, count) => {
      const out = new Kind(file, at, count);
      at = Math.ceil((at + out.byteLength) / 4) * 4;
      return out;
    };
    const nodes = new Map();
    for (const s of solids) {
      const steps = take(Int16Array, 3 * s.points), geometry = new BufferGeometry();
      geometry.setAttribute("position", new BufferAttribute(Float32Array.from(steps, (v) => v * grain), 3));
      geometry.setAttribute("normal", new BufferAttribute(take(Int8Array, 4 * s.points), 4, true));
      geometry.setIndex(new BufferAttribute(take(s.points > 65535 ? Uint32Array : Uint16Array, 3 * s.triangles), 1));
      const key = `${s.color} ${s.metal} ${s.rough} ${s.face ?? ""}`;
      if (s.face) geometry.setAttribute("uv", new BufferAttribute(Float32Array.from({ length: 2 * s.points }, (_, i) => (i % 2 ? steps[3 * (i >> 1) + 1] * grain / height : steps[3 * (i >> 1)] * grain / width)), 2));
      if (!materials.has(key)) materials.set(key, s.face ? this.painted(s.face) : new MeshStandardMaterial({ color: s.color, metalness: s.metal, roughness: s.rough }));
      const mesh = new Mesh(geometry, materials.get(key));
      mesh.castShadow = mesh.receiveShadow = true;
      if (!nodes.has(s.comp)) {
        nodes.set(s.comp, new Group());
        inner.add(nodes.get(s.comp));
        if (s.comp >= 0) this.parts.push({ comp: s.comp, ref: components[s.comp].ref, node: nodes.get(s.comp) });
      }
      nodes.get(s.comp).add(mesh);
    }
    this.plate = nodes.get(-1);
    this.materials = [...materials.values()];
    inner.add(this.marks);
  }

  // painted is the material of a face of the board.
  painted(face) {
    const { [face]: map, [`${face}-finish`]: finish, [`${face}-relief`]: normalMap } = this.textures;
    map.colorSpace = SRGBColorSpace;
    return new MeshStandardMaterial({ map, roughnessMap: finish, metalnessMap: finish, normalMap, roughness: 1, metalness: 1, alphaTest: 0.5 });
  }

  clear() {
    this.unmark();
    this.board.traverse((o) => o.geometry?.dispose());
    for (const material of this.materials ?? []) material.dispose();
    for (const texture of Object.values(this.textures ?? {})) texture.dispose();
    this.board.clear();
    this.parts = [];
  }

  // draw keeps the near limit of the view close to the board. With a far range between
  // the limits, letters flicker with what they lie on.
  draw() {
    if (this.bounds) {
      this.camera.near = Math.max(this.size / 200, this.bounds.distanceToPoint(this.camera.position) - 1.5 * this.size);
      this.camera.updateProjectionMatrix();
    }
    super.draw();
  }

  // refresh applies what is hidden.
  refresh() {
    for (const p of this.parts) p.node.visible = !this.hidden.has(p.ref);
    this.bare.setAttribute("aria-pressed", String(this.parts.length > 0 && this.parts.every((p) => !p.node.visible)));
    this.draw();
  }

  // hide leaves out these components and shows all others.
  hide(comps) {
    this.hidden = new Set(comps.map((comp) => this.about.components[comp].ref));
    this.refresh();
  }

  hideMore(comp) {
    this.hidden.add(this.about.components[comp].ref);
    this.refresh();
  }

  // apply sets how far the board is turned over and the parts are lifted.
  apply() {
    this.board.rotation.y = Math.PI * this.pose.over;
    for (const p of this.parts) p.node.position.z = lifted * this.pose.up;
  }

  // toggle moves to another pose in a moment, from wherever a move before got to.
  toggle(what, button) {
    this.goal[what] = 1 - this.goal[what];
    button.setAttribute("aria-pressed", String(this.goal[what] === 1));
    const from = { ...this.pose }, start = performance.now(), last = matchMedia("(prefers-reduced-motion: reduce)").matches ? 1 : 450;
    cancelAnimationFrame(this.moving);
    this.floor.visible = false;
    const step = (now) => {
      const share = Math.min(1, Math.max(0, (now - start) / last)), eased = share * share * (3 - 2 * share);
      for (const key of Object.keys(from)) this.pose[key] = from[key] + (this.goal[key] - from[key]) * eased;
      this.apply();
      if (share < 1) {
        this.moving = requestAnimationFrame(step);
      } else {
        this.floor.visible = true;
        this.settle();
      }
      this.draw();
    };
    this.moving = requestAnimationFrame(step);
  }

  tapped(event) {
    const seen = this.parts.filter((p) => p.node.visible), meshes = [...seen.map((p) => p.node), this.plate].flatMap((node) => node.children);
    const first = this.under(event, meshes)[0]?.object, part = seen.find((p) => p.node === first?.parent);
    this.pick(part ? { comp: part.comp } : {});
  }

  // mark tints a component, colors a net on the board, and rings a spot.
  mark(picked) {
    this.picked = picked;
    this.unmark();
    const { about } = this, { comp, net, spot } = picked;
    if (!about) return;
    const paint = (options) => new MeshBasicMaterial({ color: this.accent, side: DoubleSide, toneMapped: false, ...options });
    const show = (geometry, z) => {
      const mesh = new Mesh(geometry, paint());
      mesh.position.z = z;
      this.marks.add(mesh);
    };
    const part = this.parts.find((p) => p.comp === comp);
    if (part) {
      this.tint = paint({ transparent: true, opacity: 0.45, side: FrontSide });
      this.tinted = part.node.children.map((mesh) => new Mesh(mesh.geometry, this.tint));
      part.node.add(...this.tinted);
    }
    const under = -about.board.thickness;
    if (net !== undefined) for (const layer of [0, 1]) show(netShape(about, net, layer), layer ? under - 0.02 : 0.02);
    if (spot) for (const z of [0.04, under - 0.04]) show(new RingGeometry(1.1, 1.45, 40).translate(...spot, 0), z);
    this.draw();
  }

  unmark() {
    for (const o of this.marks.children) { o.geometry.dispose(); o.material.dispose(); }
    this.marks.clear();
    for (const mesh of this.tinted ?? []) mesh.removeFromParent(); // what it is made of belongs to the part
    this.tint?.dispose();
    this.tinted = this.tint = undefined;
  }
}

// netShape is the copper of a net on one side, as flat triangles.
function netShape({ tracks, components, vias }, net, layer) {
  const corners = [];
  const fan = (ring) => { for (let i = 2; i < ring.length; i++) corners.push(...ring[0], 0, ...ring[i - 1], 0, ...ring[i], 0); };
  const disc = ([x, y], radius) => fan(Array.from({ length: 16 }, (_, i) => [x + radius * Math.cos((i * Math.PI) / 8), y + radius * Math.sin((i * Math.PI) / 8)]));
  for (const { points: [ax, ay, bx, by], width } of tracks.filter((track) => track.net === net && track.layer === layer)) {
    const along = new Vector3(bx - ax, by - ay, 0).setLength(width / 2), { x: dx, y: dy } = along;
    fan([[ax - dy, ay + dx], [bx - dy, by + dx], [bx + dy, by - dx], [ax + dy, ay - dx]]);
    disc([ax, ay], width / 2);
    disc([bx, by], width / 2);
  }
  for (const via of vias.filter((v) => v.net === net)) disc(via.at, via.diameter / 2);
  for (const pad of components.flatMap((c) => c.pads)) {
    if (pad.net === net && (!layer || pad.both)) fan(Array.from({ length: pad.shape.length / 2 }, (_, i) => pad.shape.slice(2 * i, 2 * i + 2)));
  }
  return new BufferGeometry().setAttribute("position", new BufferAttribute(new Float32Array(corners), 3));
}
