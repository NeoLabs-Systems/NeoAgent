import { layout } from "./layout.js";

const gap = 80;

// Board lays all artboards out on one surface to pan and zoom, and passes taps
// on to them.
export class Board {
  // heard(artboard, message) gets what the pages say.
  constructor(stage, host, { tapped, opened, heard }) {
    Object.assign(this, { host, heard, x: 0, y: 0, zoom: 1, artboards: [] });
    const { el } = host;
    this.mark = el("div", { className: "mark", hidden: true });
    this.plane = el("div", { className: "plane" }, this.mark);
    this.root = el("div", { className: "board", tabIndex: 0, "aria-label": host.t("board") }, this.plane);
    this.opened = opened;
    stage.prepend(this.root);
    addEventListener("message", ({ source, data }) => {
      const artboard = this.artboards.find((a) => a.frame.contentWindow === source || a.next?.contentWindow === source);
      if (artboard) this.hear(artboard, source, data);
    });
    this.listen(tapped);
    new ResizeObserver(() => { if (this.artboards.length && !this.moved) { this.arrange(); this.fit(); } }).observe(this.root);
  }

  // show loads a build. Where only settings changed, the pages take them over
  // as they are; a page that changed replaces the old one once it is ready.
  show(build) {
    const { parts, settings } = build.scene;
    this.settings = settings;
    const same = parts.length === this.artboards.length && parts.every((p, i) => p.file === this.artboards[i].file);
    const before = new Map(this.artboards.map((a) => [a.file, a]));
    this.artboards = parts.map((part) => {
      const old = before.get(part.file);
      before.delete(part.file);
      const artboard = old ?? this.add(part);
      const { height } = artboard;
      const loaded = artboard.look === part.look;
      Object.assign(artboard, part);
      if (part.follows && old?.follows && old.width === part.width) artboard.height = height;
      artboard.label.textContent = part.name;
      if (loaded) this.tell(artboard, { do: "set", ...settings });
      else this.load(artboard, this.host.asset(build, part.asset));
      return artboard;
    });
    for (const gone of before.values()) gone.node.remove();
    this.arrange();
    if (!same) this.fit();
  }

  add(part) {
    const { el } = this.host;
    const label = el("button", { type: "button", className: "name", onclick: () => this.opened(this.artboards.findIndex((a) => a.node === node)) });
    const node = el("div", { className: "artboard" }, label);
    this.mark.before(node);
    return { node, label, height: part.height };
  }

  load(artboard, address) {
    artboard.next?.remove();
    const frame = this.host.el("iframe", { title: artboard.name, src: address, style: artboard.frame ? "opacity:0" : "" });
    frame.setAttribute("sandbox", "allow-scripts");
    if (artboard.frame) artboard.next = frame;
    else artboard.frame = frame;
    artboard.node.append(frame);
  }

  tell(artboard, message) { artboard.frame.contentWindow.postMessage(message, "*"); }

  hear(artboard, source, data) {
    if (data.said === "ready") {
      if (artboard.next?.contentWindow === source) {
        artboard.frame.remove();
        artboard.next.style.opacity = "";
        artboard.frame = artboard.next;
        artboard.next = undefined;
      }
      this.tell(artboard, { do: "set", ...this.settings }); // it may have been set meanwhile
    }
    if (artboard.follows && data.height && data.height !== artboard.height && artboard.frame.contentWindow === source) {
      artboard.height = data.height;
      this.arrange();
      if (!this.moved) this.fit();
    }
    this.heard(artboard, data);
  }

  arrange() {
    const { clientWidth, clientHeight } = this.root;
    this.set = layout(this.artboards, clientWidth, clientHeight, gap);
    this.artboards.forEach((a, i) => Object.assign(a.node.style, {
      left: `${this.set.spots[i].x}px`, top: `${this.set.spots[i].y}px`, width: `${a.width}px`, height: `${a.height}px`,
    }));
  }

  // The camera.
  fit() {
    const { clientWidth: wide, clientHeight: high } = this.root;
    if (!this.set || !wide) return;
    this.moved = false;
    const narrow = wide < 600, top = narrow ? 100 : 44, side = narrow ? 16 : 68, below = narrow ? 24 : 60; // clear of the tools
    this.zoom = Math.min((wide - 2 * side) / this.set.width, (high - top - below) / this.set.height, 1);
    this.x = (wide - this.set.width * this.zoom) / 2;
    this.y = top + Math.max(0, (high - top - below - this.set.height * this.zoom) / 2);
    this.draw();
  }

  zoomBy(factor, x = this.root.clientWidth / 2, y = this.root.clientHeight / 2) {
    const zoom = Math.min(8, Math.max(0.02, this.zoom * factor));
    this.x = x - ((x - this.x) * zoom) / this.zoom;
    this.y = y - ((y - this.y) * zoom) / this.zoom;
    this.zoom = zoom;
    this.moved = true;
    this.draw();
  }

  draw() {
    this.plane.style.transform = `translate(${this.x}px, ${this.y}px) scale(${this.zoom})`;
    this.plane.style.setProperty("--unit", 1 / this.zoom);
  }

  // spot finds the artboard under a point of the screen, and the point in it.
  spot(event) {
    const box = this.root.getBoundingClientRect();
    const x = (event.clientX - box.left - this.x) / this.zoom, y = (event.clientY - box.top - this.y) / this.zoom;
    for (const [i, artboard] of this.artboards.entries()) {
      const at = this.set.spots[i], inside = [x - at.x, y - at.y];
      if (inside[0] >= 0 && inside[1] >= 0 && inside[0] <= artboard.width && inside[1] <= artboard.height) return { artboard, at: inside };
    }
    return undefined;
  }

  // outline marks a box of an artboard, or nothing.
  outline(artboard, box) {
    this.mark.hidden = !box;
    if (!box) return;
    const spot = this.set.spots[this.artboards.indexOf(artboard)];
    Object.assign(this.mark.style, { left: `${spot.x + box[0]}px`, top: `${spot.y + box[1]}px`, width: `${box[2]}px`, height: `${box[3]}px` });
  }

  listen(tapped) {
    const { root } = this, fingers = new Map();
    let from, last = { at: 0 };
    root.addEventListener("wheel", (e) => {
      e.preventDefault();
      const box = root.getBoundingClientRect(), step = e.deltaMode ? 16 : 1;
      if (e.ctrlKey || e.metaKey) return this.zoomBy(Math.exp(-e.deltaY * step * 0.01), e.clientX - box.left, e.clientY - box.top);
      this.x -= (e.shiftKey ? e.deltaY : e.deltaX) * step;
      this.y -= e.shiftKey ? 0 : e.deltaY * step;
      this.moved = true;
      return this.draw();
    }, { passive: false });
    root.addEventListener("pointerdown", (e) => {
      if (e.target.closest("button")) return;
      root.setPointerCapture(e.pointerId);
      fingers.set(e.pointerId, e);
      from = fingers.size === 1 ? e : undefined;
    });
    root.addEventListener("pointermove", (e) => {
      const before = fingers.get(e.pointerId);
      if (!before) return;
      const [a, b] = fingers.values();
      if (b) {
        const other = before === a ? b : a, box = root.getBoundingClientRect();
        const far = (p) => Math.hypot(p.clientX - other.clientX, p.clientY - other.clientY) || 1;
        this.zoomBy(far(e) / far(before), (e.clientX + other.clientX) / 2 - box.left, (e.clientY + other.clientY) / 2 - box.top);
      }
      if (from && Math.hypot(e.clientX - from.clientX, e.clientY - from.clientY) > 5) from = undefined;
      if (!from) {
        this.x += (e.clientX - before.clientX) / fingers.size;
        this.y += (e.clientY - before.clientY) / fingers.size;
        this.moved = true;
        root.classList.add("dragging");
        this.draw();
        fingers.set(e.pointerId, e);
      }
    });
    const up = (e) => {
      if (!fingers.delete(e.pointerId)) return;
      root.classList.remove("dragging");
      if (!from || e.type === "pointercancel") return;
      const twice = e.timeStamp - last.at < 380 && Math.hypot(e.clientX - last.x, e.clientY - last.y) < 12;
      last = { at: twice ? 0 : e.timeStamp, x: e.clientX, y: e.clientY };
      tapped(this.spot(e), twice);
    };
    root.addEventListener("pointerup", up);
    root.addEventListener("pointercancel", up);
    root.addEventListener("keydown", (e) => {
      const act = { "+": () => this.zoomBy(1.25), "=": () => this.zoomBy(1.25), "-": () => this.zoomBy(0.8), 0: () => this.fit() }[e.key];
      if (act && !e.ctrlKey && !e.metaKey) act();
    });
  }
}
