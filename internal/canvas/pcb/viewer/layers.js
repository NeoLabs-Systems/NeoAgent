// The layers of the board on top of each other, seen from the front.
import { line, Sheet, svg, write } from "./sheet.js";

const boxOf = (points) => {
  const xs = points.filter((_, i) => i % 2 === 0), ys = points.filter((_, i) => i % 2);
  return [Math.min(...xs), Math.min(...ys), Math.max(...xs), Math.max(...ys)];
};
export const middle = (points) => { const [x0, y0, x1, y1] = boxOf(points); return [(x0 + x1) / 2, (y0 + y1) / 2]; };

export class Layers {
  constructor(pane, host, pick) {
    // The names of the parts are drawn anyway, so the print only shows when asked for.
    Object.assign(this, { pane, host, hidden: new Set(["print"]) });
    const { el, t } = host;
    this.tip = el("div", { className: "chip tip", hidden: true });
    this.sheet = new Sheet(pane, t("tabLayers"), {
      tapped: (node) => pick(this.found(node)), hovered: (node, at) => this.hover(node, at),
      moved: (scale) => {
        this.sheet.root.classList.toggle("near", scale > 40);
        for (const mark of this.sheet.root.querySelectorAll("[data-at]")) mark.setAttribute("transform", `translate(${mark.dataset.at}) scale(${1 / scale})`);
      },
    });
    pane.append(this.tip);
    for (const layer of this.hidden) this.sheet.root.classList.add(`no-${layer}`);
    this.chips = [["front", "layerFront"], ["behind", "layerBehind"], ["print", "layerPrint"], ["parts", "layerParts"]].map(([layer, word]) => {
      const chip = el("button", {
        type: "button", className: `chip layer-${layer}`, "aria-pressed": String(!this.hidden.has(layer)), onclick: () => {
          const off = !this.hidden.delete(layer);
          if (off) this.hidden.add(layer);
          chip.setAttribute("aria-pressed", String(!off));
          this.sheet.root.classList.toggle(`no-${layer}`, off);
        },
      }, el("span", { className: "dot" }), t(word));
      return chip;
    });
  }

  show(scene) {
    this.scene = scene;
    const { board } = scene, outline = board.outline, copper = [this.copper(0), this.copper(1)];
    const holes = [...scene.drills.map((d) => svg("path", { d: line(d, true) })), ...scene.vias.map((v) => svg("circle", { cx: v.at[0], cy: v.at[1], r: v.drill / 2 }))];
    this.marks = svg("g", { class: "spots" });
    this.sheet.show([0, 0, board.width, board.height],
      svg("path", { class: "ground", d: line(outline, true) }),
      svg("g", { class: "areas" }, scene.components.map((c, comp) => svg("path", { d: line(c.body, true), "data-comp": comp }))),
      svg("g", { class: "behind" }, copper[1]), svg("g", { class: "front" }, copper[0]),
      svg("g", { class: "holes" }, holes),
      svg("path", { class: "outline", d: line(outline, true) }),
      svg("g", { class: "print" }, this.print(scene.ink[0])),
      svg("g", { class: "parts" }, scene.components.map((c, i) => this.part(c, i))),
      svg("g", { class: "open" }, scene.open.map((o) => svg("path", { d: line(o.points), "data-net": o.net }))),
      this.marks);
  }

  // copper draws one side: the filled area, the tracks, and the pads on top.
  copper(layer) {
    const { scene } = this, on = (net) => (net < 0 ? undefined : net), round = (v) => svg("circle", { class: "pad", cx: v.at[0], cy: v.at[1], r: v.diameter / 2, "data-net": on(v.net) });
    return [
      svg("path", { class: "fill", d: scene.fills[layer].map((ring) => line(ring, true)).join(""), "data-net": on(scene.fillNet) }),
      scene.tracks.filter((track) => track.layer === layer).map((track) => svg("path", { class: "track", d: line(track.points), "stroke-width": track.width, "data-net": on(track.net) })),
      scene.vias.map(round),
      scene.components.flatMap((c, comp) => c.pads.map((pad, i) => (layer && !pad.both ? undefined : svg("path", { class: "pad", d: line(pad.shape, true), "data-net": on(pad.net), "data-comp": comp, "data-pad": i }))).filter(Boolean)),
    ].flat();
  }

  print(ink) {
    return [
      ...ink.lines.map((l) => svg("path", { d: line(l.points), "stroke-width": l.width })),
      ...ink.dots.map((d) => svg("path", { class: "dot", d: line(d, true) })),
    ];
  }

  // part is the outline of a component with its name, and with the nets of its pads
  // for a closer look.
  part(c, comp) {
    const [x0, y0, x1, y1] = boxOf(c.body), short = Math.min(x1 - x0, y1 - y0), upright = y1 - y0 > 1.4 * (x1 - x0) && short < 3;
    const size = Math.min(1.2, Math.max(0.42, Math.min(0.5 * short, (0.8 * Math.max(x1 - x0, y1 - y0)) / c.ref.length)));
    if (c.kind === "hole" || c.kind === "slot") return svg("g");
    return svg("g", { "data-comp": comp },
      svg("path", { class: "body", d: line(c.body, true) }),
      write(c.ref, middle(c.body), size, 0, upright, { class: "ref" }),
      c.pads.map((pad) => {
        const [a, b, d, e] = boxOf(pad.shape), wide = d - a, high = e - b, name = pad.net < 0 ? pad.pin : this.scene.nets[pad.net].name;
        return write(name, middle(pad.shape), Math.min(0.5, 0.5 * Math.min(wide, high), (0.85 * Math.max(wide, high)) / name.length), 0, high > wide, { class: "netname", "data-net": pad.net < 0 ? undefined : pad.net });
      }));
  }

  // found is the component or the net an element stands for.
  found(node) {
    const net = node?.closest("[data-net]")?.dataset.net, comp = node?.closest("[data-comp]")?.dataset.comp;
    return net !== undefined ? { net: Number(net) } : comp !== undefined ? { comp: Number(comp) } : {};
  }

  hover(node, at) {
    const { net } = this.found(node), pad = node?.dataset?.pad !== undefined && this.scene.components[node.dataset.comp];
    const says = [net !== undefined && this.scene.nets[net].name, pad && `${pad.ref}.${pad.pads[node.dataset.pad].pin}`, pad && pad.pads[node.dataset.pad].name].filter(Boolean);
    this.tip.hidden = !says.length || !at;
    if (this.tip.hidden) return;
    this.tip.textContent = [...new Set(says)].join("  ");
    this.tip.style.transform = `translate(${at[0] + 14}px, ${at[1] + 14}px)`;
  }

  // mark picks out a net, a component or a spot.
  mark({ net, comp, spot }) {
    markIn(this.sheet.root, { net, comp });
    this.marks.replaceChildren(...(spot ? [svg("g", { "data-at": spot.join(" ") }, svg("circle", { class: "halo", r: 22 }), svg("circle", { r: 13 }))] : []));
    if (spot && !this.pane.hidden) this.sheet.fit([spot[0] - 5, spot[1] - 5, spot[0] + 5, spot[1] + 5]);
    this.sheet.place();
  }

  fit() { this.sheet.fit(); }
}

// markIn sets what is picked apart from the rest of a drawing.
export function markIn(root, { net, comp }) {
  for (const node of root.querySelectorAll(".on")) node.classList.remove("on");
  const picked = [net !== undefined && `[data-net="${net}"]`, comp !== undefined && `[data-comp="${comp}"]`].filter(Boolean);
  for (const node of picked.length ? root.querySelectorAll(picked.join()) : []) node.classList.add("on");
  root.classList.toggle("picked", net !== undefined);
}
