// A flat drawing that can be moved and enlarged with a mouse, fingers or keys. What
// is on it are SVG elements in units of their own, y up.
const svgNS = "http://www.w3.org/2000/svg";

export function svg(tag, attributes = {}, ...children) {
  const node = document.createElementNS(svgNS, tag);
  for (const [key, value] of Object.entries(attributes)) if (value !== undefined) node.setAttribute(key, value);
  node.append(...children.flat());
  return node;
}

// line makes the data of a path out of x, y, x, y, ...
export function line(points, closed) {
  let out = "";
  for (let i = 0; i < points.length; i += 2) out += `${i ? "L" : "M"}${points[i]} ${points[i + 1]}`;
  return closed ? `${out}Z` : out;
}

// write puts a text at a point: size is the height of its capitals, side where it
// goes from there, 1 to the right, -1 to the left, 0 both ways.
export function write(text, [x, y], size, side = 0, upright = false, attributes = {}) {
  const node = svg("text", {
    transform: `translate(${x} ${y}) ${upright ? "rotate(90) " : ""}scale(1 -1)`, "font-size": size / 0.72, y: size / 2,
    "text-anchor": ["end", "middle", "start"][side + 1], ...attributes,
  });
  node.textContent = text;
  return node;
}

export class Sheet {
  // box is what fit shows, [x0, y0, x1, y1]. tapped and hovered get the element under
  // the pointer, moved is called with a new scale, and resized when the pane has
  // another size.
  constructor(pane, label, { tapped, hovered, moved, resized }) {
    Object.assign(this, { pane, moved, resized, x: 0, y: 0, scale: 1, pointers: new Map() });
    this.plane = svg("g");
    this.root = svg("svg", { class: "sheet", tabindex: 0, role: "img", "aria-label": label }, this.plane);
    pane.append(this.root);
    this.listen(tapped, hovered);
    new ResizeObserver(() => this.resize()).observe(pane);
  }

  show(box, ...children) {
    const same = this.box && this.box.every((v, i) => Math.abs(v - box[i]) < 1);
    this.box = box;
    this.plane.replaceChildren(...children);
    if (same) this.place();
    else this.fit();
  }

  resize() {
    const { clientWidth: width, clientHeight: height } = this.pane;
    if (!width || !height || !this.box) return;
    this.resized?.();
    if (!this.width || this.whole) {
      this.fit();
    } else { // what was in the middle stays there
      this.x += (width - this.width) / 2;
      this.y += (height - this.height) / 2;
      this.place();
    }
    [this.width, this.height] = [width, height];
  }

  // fit shows a box, or all of the sheet, beside the tools and above the tray.
  fit(box = this.box) {
    const { clientWidth: width, clientHeight: height } = this.pane;
    if (!width || !height) { // hidden: resize does it when the pane is seen again
      this.width = undefined;
      return;
    }
    const [x0, y0, x1, y1] = box, room = { left: width < 720 ? 14 : 76, right: 14, top: 66, bottom: 68 };
    const wide = width - room.left - room.right, high = height - room.top - room.bottom;
    this.scale = Math.max(1, Math.min(wide / (x1 - x0), high / (y1 - y0)));
    this.x = room.left + wide / 2 - (this.scale * (x0 + x1)) / 2;
    this.y = room.top + high / 2 + (this.scale * (y0 + y1)) / 2;
    this.least = Math.min(this.least ?? Infinity, 0.5 * this.scale);
    this.whole = box === this.box;
    this.place();
  }

  place() {
    this.plane.setAttribute("transform", `matrix(${this.scale} 0 0 ${-this.scale} ${this.x} ${this.y})`);
    this.moved?.(this.scale);
  }

  zoom(by, [x, y] = [this.pane.clientWidth / 2, this.pane.clientHeight / 2]) {
    const scale = Math.min(400, Math.max(this.least ?? 1, this.scale * by));
    this.x = x - ((x - this.x) * scale) / this.scale;
    this.y = y - ((y - this.y) * scale) / this.scale;
    this.scale = scale;
    this.whole = false;
    this.place();
  }

  move(dx, dy) {
    this.x += dx;
    this.y += dy;
    this.whole = false;
    this.place();
  }

  // at is where a pointer is on the pane.
  at(event) {
    const box = this.root.getBoundingClientRect();
    return [event.clientX - box.left, event.clientY - box.top];
  }

  listen(tapped, hovered) {
    const { root, pointers } = this;
    let still = false; // nothing was moved since the first finger came down
    const middle = () => {
      const all = [...pointers.values()], x = all.reduce((sum, p) => sum + p[0], 0) / all.length, y = all.reduce((sum, p) => sum + p[1], 0) / all.length;
      return { x, y, spread: all.length > 1 ? Math.hypot(all[0][0] - all[1][0], all[0][1] - all[1][1]) : 0 };
    };
    root.addEventListener("pointerdown", (e) => {
      if (e.button) return;
      still = !pointers.size;
      pointers.set(e.pointerId, this.at(e));
      root.setPointerCapture(e.pointerId);
      this.start = this.at(e);
    });
    root.addEventListener("pointermove", (e) => {
      const at = this.at(e);
      if (!pointers.has(e.pointerId)) return hovered?.(e.target, at);
      if (still && Math.hypot(at[0] - this.start[0], at[1] - this.start[1]) < 5) return undefined;
      still = false;
      const before = middle();
      pointers.set(e.pointerId, at);
      const after = middle();
      this.move(after.x - before.x, after.y - before.y);
      if (before.spread && after.spread) this.zoom(after.spread / before.spread, [after.x, after.y]);
      return undefined;
    });
    const up = (e) => {
      if (!pointers.delete(e.pointerId) || !still || e.type !== "pointerup") return;
      tapped?.(document.elementFromPoint(e.clientX, e.clientY));
    };
    root.addEventListener("pointerup", up);
    root.addEventListener("pointercancel", up);
    root.addEventListener("pointerleave", () => hovered?.(undefined));
    root.addEventListener("dblclick", () => this.fit());
    root.addEventListener("wheel", (e) => {
      e.preventDefault();
      this.zoom(Math.exp(-e.deltaY * (e.deltaMode ? 0.05 : e.ctrlKey ? 0.01 : 0.002)), this.at(e));
    }, { passive: false });
    root.addEventListener("keydown", (e) => {
      const act = {
        ArrowLeft: () => this.move(60, 0), ArrowRight: () => this.move(-60, 0), ArrowUp: () => this.move(0, 60), ArrowDown: () => this.move(0, -60),
        "+": () => this.zoom(1.3), "=": () => this.zoom(1.3), "-": () => this.zoom(1 / 1.3), 0: () => this.fit(),
      }[e.key];
      if (!act || e.metaKey || e.ctrlKey) return;
      e.preventDefault();
      act();
    });
  }
}
