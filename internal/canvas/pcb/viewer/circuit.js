// The circuit as a drawing. Where everything stands was decided when it was built,
// once for a wide and once for a tall screen.
import { markIn } from "./layers.js";
import { line, Sheet, svg, write } from "./sheet.js";

const closed = new Set(["frame", "body", "solid"]), texts = new Set(["ref", "value", "pin", "number", "tag", "rail"]);

export class Circuit {
  constructor(pane, host, pick) {
    this.pane = pane;
    this.sheet = new Sheet(pane, host.t("tabCircuit"), {
      tapped: (node) => {
        const { net, comp } = node?.closest("[data-net], [data-comp]")?.dataset ?? {};
        pick(net !== undefined ? { net: Number(net) } : comp !== undefined ? { comp: Number(comp) } : {});
      },
      resized: () => { if (this.shape !== this.suited) this.arrange(); },
    });
  }

  show({ circuit }) {
    this.circuit = circuit;
    this.groups = circuit.groups.map((marks) => svg("g", {}, marks.map(draw)));
    this.arrange();
  }

  get suited() { return this.circuit[this.pane.clientWidth < this.pane.clientHeight ? "tall" : "wide"]; }

  arrange() {
    const { box, at } = this.shape = this.suited;
    this.groups.forEach((group, i) => group.setAttribute("transform", `translate(${at[2 * i]} ${at[2 * i + 1]})`));
    this.sheet.show(box, ...this.groups);
  }

  mark({ net, comp, spot }) {
    markIn(this.sheet.root, { net, comp });
    if (!spot || comp === undefined || this.pane.hidden) return;
    const group = this.circuit.groups.findIndex((marks) => marks.some((m) => m.comp === comp));
    if (group < 0) return;
    const [x, y] = this.circuit.groups[group].find((m) => m.comp === comp).points, at = this.shape.at.slice(2 * group);
    this.sheet.fit([x + at[0] - 14, y + at[1] - 14, x + at[0] + 18, y + at[1] + 8]);
  }

  fit() { this.sheet.fit(); }
}

function draw(m) {
  const about = { class: `mark-${m.kind}`, "data-net": m.net < 0 ? undefined : m.net, "data-comp": m.comp < 0 ? undefined : m.comp };
  if (texts.has(m.kind)) return write(m.text, m.points, m.size, m.side, false, about);
  const d = line(m.points, closed.has(m.kind));
  // A thin line is hard to hit, so it gets a wide one that cannot be seen.
  return m.kind === "wire" ? svg("g", about, svg("path", { class: "grip", d }), svg("path", { d })) : svg("path", { ...about, d });
}
