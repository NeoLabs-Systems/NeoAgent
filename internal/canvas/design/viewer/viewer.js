// The design side of the canvas page.
import { Board } from "./board.js";
import { Player } from "./player.js";
export { words } from "./words.js";

const icons = {
  fit: "M4 9V5.5A1.5 1.5 0 0 1 5.5 4H9M15 4h3.5A1.5 1.5 0 0 1 20 5.5V9M20 15v3.5a1.5 1.5 0 0 1-1.5 1.5H15M9 20H5.5A1.5 1.5 0 0 1 4 18.5V15",
  closer: "M12 6v12M6 12h12",
  further: "M6 12h12",
  play: "M8 5.5v13l10.5-6.5z",
  stop: "M7 7h10v10H7z",
  phone: "M8.5 3.5h7a1.5 1.5 0 0 1 1.5 1.5v14a1.5 1.5 0 0 1-1.5 1.5h-7A1.5 1.5 0 0 1 7 19V5a1.5 1.5 0 0 1 1.5-1.5M11 17.5h2",
  tablet: "M6.5 3.5h11A1.5 1.5 0 0 1 19 5v14a1.5 1.5 0 0 1-1.5 1.5h-11A1.5 1.5 0 0 1 5 19V5a1.5 1.5 0 0 1 1.5-1.5M11 17.5h2",
  screen: "M4.5 5h15A1.5 1.5 0 0 1 21 6.5v9a1.5 1.5 0 0 1-1.5 1.5h-15A1.5 1.5 0 0 1 3 15.5v-9A1.5 1.5 0 0 1 4.5 5M9 20h6M12 17v3",
};
const widths = { phone: 390, tablet: 820, screen: 0 };

export default function mount(stage, host) { return new Viewer(stage, host); }

class Viewer {
  constructor(stage, host) {
    Object.assign(this, { stage, host });
    const { el, t, iconButton } = host;
    for (const file of ["style.css", "player.css"]) document.head.append(el("link", { rel: "stylesheet", href: new URL(file, import.meta.url).href }));
    this.board = new Board(stage, host, { tapped: (spot, twice) => this.tap(spot, twice), opened: (at) => this.play(at), heard: (artboard, data) => this.hear(artboard, data) });
    this.playButton = iconButton(icons.play, t("play"), () => (this.player ? this.stop() : this.play(0)), { pressed: false });
    this.zooms = [iconButton(icons.fit, t("fit"), () => this.board.fit()), iconButton(icons.closer, t("closer"), () => this.board.zoomBy(1.4)), iconButton(icons.further, t("further"), () => this.board.zoomBy(1 / 1.4))];
    this.devices = Object.entries(widths).map(([name, width]) => iconButton(icons[name], t(name), () => this.setWidth(width), { pressed: !width }));
    for (const b of this.devices) b.hidden = true;
    stage.append(el("div", { className: "tools", role: "toolbar" }, this.playButton, this.zooms, this.devices));
    this.card = el("div", { className: "card", hidden: true });
    host.tray.prepend(this.card);
    addEventListener("keydown", (e) => { if (e.key === "Escape") this.leave(); });
  }

  show(build) {
    this.build = build;
    this.select();
    this.board.show(build);
    if (!this.player) return;
    const { board } = this.player, parts = build.scene.parts, at = parts.findIndex((p) => p.file === board.file);
    if (at < 0) return this.stop();
    if (parts.length === this.player.boards.length && parts[at].look === board.look) this.player.frame.contentWindow.postMessage({ do: "set", ...build.scene.settings }, "*");
    else this.play(at);
  }

  // tap selects what lies under a point; a second tap edits its text.
  tap(spot, twice) {
    if (!spot) return this.select();
    this.asked = spot;
    if (!twice) return this.board.tell(spot.artboard, { do: "pick", at: spot.at });
    return this.edit(spot);
  }

  edit({ artboard, at }) {
    this.asked = undefined;
    this.select();
    artboard.node.classList.add("typing");
    artboard.frame.focus();
    this.board.tell(artboard, { do: "edit", at });
  }

  hear(artboard, data) {
    if (data.said === "picked" && artboard === this.asked?.artboard) this.select(artboard, data);
    if (data.said !== "edited") return;
    artboard.node.classList.remove("typing");
    if (data.text) this.host.change({ file: artboard.file, text: data.text, value: data.value });
  }

  // select marks an element and says what it is.
  select(artboard, is) {
    const { t, el } = this.host, there = Boolean(is?.line), spot = this.asked;
    this.board.outline(artboard, there ? is.box : undefined);
    this.card.hidden = !there;
    if (!there) return;
    const [, , width, height] = is.box.map(Math.round);
    this.card.replaceChildren(
      el("h2", {}, is.text && is.font ? `“${is.text}”` : `<${is.tag}>`),
      el("p", {}, [is.font, `${width} × ${height}`, `${artboard.file}:${is.line}`].filter(Boolean).join(" · ")),
      (is.editable || this.host.mention) && el("div", { className: "row" },
        this.host.mention && el("button", { type: "button", className: "button", onclick: () => this.host.mention(t(is.text ? "aboutText" : "about", { file: artboard.file, ...is })) }, t("ask")),
        is.editable && el("button", { type: "button", className: "button quiet", onclick: () => this.edit(spot) }, t("editText"))) || "");
  }

  // play shows one artboard as it is used.
  play(at) {
    this.stop();
    this.select();
    const { el } = this.host, stage = el("div", { className: "playing" }), { build } = this;
    this.stage.prepend(stage);
    this.board.root.hidden = true;
    this.player = new Player(stage, build.scene.parts, {
      load: (frame, board) => { frame.src = this.host.asset(build, board.asset); },
      moved: (board) => { for (const b of this.devices) b.hidden = !board.follows; },
    });
    addEventListener("message", this.settle = ({ source, data }) => {
      if (data.said === "ready" && source === this.player.frame.contentWindow) source.postMessage({ do: "set", variables: { "--canvas-vh": "1vh" } }, "*");
      if (data.said === "key" && data.key === "Escape") this.stop();
    });
    this.setWidth(this.width ?? 0);
    this.player.go(at);
    this.showPlaying(true);
  }

  setWidth(width) {
    this.width = this.player.width = width;
    this.player.fit();
    Object.values(widths).forEach((w, i) => this.devices[i].setAttribute("aria-pressed", String(w === width)));
  }

  stop() {
    if (!this.player) return;
    removeEventListener("message", this.settle);
    this.player.dispose();
    this.player.stage.remove();
    this.player = undefined;
    this.board.root.hidden = false;
    this.showPlaying(false);
  }

  showPlaying(on) {
    this.stage.classList.toggle("trying", on);
    this.playButton.setAttribute("aria-pressed", String(on));
    for (const b of this.zooms) b.hidden = on;
    if (!on) for (const b of this.devices) b.hidden = true;
  }

  leave() {
    if (this.player) this.stop();
    else this.select();
  }
}
