// The board's side of the canvas page: the finished board, its layers, its circuit,
// and what the checks say.
import { openSpace } from "../page/space.js";
import { Checks } from "./checks.js";
import { Circuit } from "./circuit.js";
import { Layers } from "./layers.js";
import { Solid } from "./solid.js";
export { words } from "./words.js";

// The list of checks has the findings of the build in it.
export const showsFindings = true;

const shown = 12; // connections in a card

export default function mount(stage, host) { return new Viewer(stage, host); }

class Viewer {
  constructor(stage, host) {
    Object.assign(this, { stage, host, picked: {} });
    const { t, el, iconButton } = host;
    document.head.append(el("link", { rel: "stylesheet", href: new URL("viewer.css", import.meta.url).href }));
    const pane = () => el("div", { className: "pane" }), pick = (picked) => this.pick(picked);
    this.panes = { tabBoard: pane(), tabLayers: pane(), tabCircuit: pane() };
    this.stage.prepend(...Object.values(this.panes));
    const renderer = openSpace(this.panes.tabBoard, host);
    this.solid = renderer && new Solid(this.panes.tabBoard, host, renderer, pick);
    this.layers = new Layers(this.panes.tabLayers, host, pick);
    this.circuit = new Circuit(this.panes.tabCircuit, host, pick);
    for (const [name, view] of [["tabLayers", this.layers], ["tabCircuit", this.circuit]]) {
      this.panes[name].append(el("div", { className: "tools below alone" }, iconButton("fit", t("wholeSheet"), () => view.fit())));
    }
    this.tabs = el("div", { className: "segments tabs", role: "group", "aria-label": t("tabs") }, Object.keys(this.panes).map((name) => el("button", { type: "button", onclick: () => this.open(name) }, t(name))));
    this.waits = el("div", { className: "empty waits", hidden: true });
    stage.append(this.tabs, this.waits);

    this.info = el("div", { className: "card", hidden: true });
    this.chips = el("div", { style: "display:contents" }, this.layers.chips);
    this.checks = new Checks(stage, host, {
      open: (finding) => this.goTo(finding), turned: (on) => { for (const area of [...Object.values(this.panes), this.waits]) area.classList.toggle("beside", on); },
    });
    host.tray.prepend(this.info);
    host.tray.append(this.chips);
    addEventListener("keydown", (e) => { if (e.key === "Escape") this.pick({}); });
    this.open("tabBoard");
  }

  show(build) {
    const { scene } = build, { t, el } = this.host;
    this.picked = this.again(scene);
    if (!this.scene) this.checks.toggle(false); // open while there was no board
    this.scene = scene.board ? scene : undefined;
    this.checks.show(scene);
    this.waits.hidden = Boolean(scene.board);
    this.tabs.hidden = !scene.board;
    for (const pane of Object.values(this.panes)) pane.classList.toggle("off", !scene.board);
    this.open(this.tab);
    if (!scene.board) {
      this.waits.replaceChildren(el("b", {}, t("noBoard")), el("p", {}, t("proving")), el("small", {}, scene.waits));
      this.checks.toggle(true);
      return undefined;
    }
    this.layers.show(scene);
    this.circuit.show(scene);
    this.pick(this.picked);
    return this.solid?.show(scene, (name) => this.host.asset(build, name));
  }

  render() { return this.solid && { from: this.solid.angle(this.solid.board) }; }

  // again is what was picked, in another scene. It may have another number there.
  again(scene) {
    const { comp, net } = this.picked;
    const same = (list, key, at) => (at === undefined || !scene.board ? undefined : find(scene[list], key, this.scene[list][at][key]));
    return { comp: same("components", "ref", comp), net: same("nets", "name", net) };
  }

  open(name) {
    this.tab = name;
    for (const [other, pane] of Object.entries(this.panes)) pane.hidden = other !== name;
    [...this.tabs.children].forEach((button, i) => button.setAttribute("aria-pressed", String(Object.keys(this.panes)[i] === name)));
    for (const chip of this.chips.children) chip.hidden = name !== "tabLayers" || !this.scene;
    this.inform();
  }

  // pick marks a component, a net or a spot everywhere, and says what it is.
  pick(picked) {
    this.picked = picked;
    for (const view of [this.solid, this.layers, this.circuit]) if (this.scene) view?.mark(picked);
    this.inform();
  }

  inform() {
    const { comp, net } = this.picked;
    this.info.hidden = !this.scene || (comp === undefined && net === undefined);
    if (!this.info.hidden) this.info.replaceChildren(...(comp === undefined ? this.netInfo(net) : this.partInfo(comp)).filter(Boolean));
  }

  partInfo(comp) {
    const { t, el, mention } = this.host, c = this.scene.components[comp], nets = [...new Set(c.pads.map((p) => p.net))].filter((net) => net >= 0);
    return [
      el("h2", {}, c.ref, c.value && el("span", { className: "quiet" }, ` ${c.value}`)),
      el("p", {}, [c.about, c.package].filter(Boolean).join(", ")),
      el("div", { className: "nets" }, nets.slice(0, shown).map((net) => this.netButton(net)), nets.length > shown && el("small", {}, `+ ${nets.length - shown}`)),
      el("div", { className: "row" },
        mention && el("button", { type: "button", className: "button", onclick: () => mention(t("aboutPart", { ref: c.ref, value: c.value || c.kind })) }, t("askAbout")),
        this.tab === "tabBoard" && this.solid && el("button", { type: "button", className: "button quiet", onclick: () => { this.pick({}); this.solid.hideMore(comp); } }, t("hidePart"))),
    ];
  }

  netInfo(net) {
    const { t, el, mention } = this.host, { name, kind } = this.scene.nets[net];
    const pins = this.scene.components.flatMap((c, comp) => c.pads.filter((p) => p.net === net).map((p) => ({ comp, pin: `${c.ref}.${p.pin}`, says: `${c.ref}.${p.name ?? p.pin}` })));
    const count = new Set(pins.map((p) => p.pin)).size, named = [...new Map(pins.map((p) => [p.says, p])).values()];
    return [
      el("h2", {}, name, el("span", { className: "quiet" }, ` ${t(kind)}, ${t("pinCount", { count })}`)),
      el("div", { className: "nets" }, named.slice(0, shown).map(({ comp, says }) => el("button", { type: "button", onclick: () => this.pick({ comp }) }, says)), named.length > shown && el("small", {}, `+ ${named.length - shown}`)),
      mention && el("div", { className: "row" }, el("button", { type: "button", className: "button", onclick: () => mention(t("aboutNet", { net: name })) }, t("askAbout"))),
    ];
  }

  netButton(net) {
    return this.host.el("button", { type: "button", onclick: () => this.pick({ net }) }, this.scene.nets[net].name);
  }

  // goTo shows where a finding is. It names a pin such as U1.5(OUT), a part or a net.
  goTo({ at = "", spot }) {
    if (!this.scene) return;
    const net = find(this.scene.nets, "name", at), comp = net === undefined ? find(this.scene.components, "ref", at.split(/[.\s]/)[0]) : undefined;
    if (innerWidth < 720) this.checks.toggle(false);
    if (spot && this.tab === "tabCircuit" && comp === undefined && net === undefined) this.open("tabLayers");
    this.pick({ net, comp, spot: spot ?? (comp !== undefined ? center(this.scene.components[comp].body) : undefined) });
  }
}

const center = (body) => [(Math.min(body[0], body[4]) + Math.max(body[0], body[4])) / 2, (Math.min(body[1], body[5]) + Math.max(body[1], body[5])) / 2];

// find is the number of what has this name in a list.
function find(list, key, name) {
  const i = list.findIndex((one) => one[key] === name);
  return i < 0 ? undefined : i;
}
