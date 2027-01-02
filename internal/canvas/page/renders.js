// The pictures and films of a canvas: a button that opens the finished ones, and how far
// those in the making are, with a button to stop each.
import { el, icon, iconButton, say } from "./dom.js";
import { openGallery } from "./gallery.js";
import { t } from "./strings.js";

const address = ({ id, format }) => `export/${format}?render=${id}`;

export class Renders {
  mine = new Set(); // what the user asked for on this page, and wants saved
  list = []; // the finished ones come first, the newest of them at the front
  chips = new Map(); // by the id of the render

  // call talks to the server, save saves a file, and format knows a format by its name.
  constructor({ call, save, format }) {
    Object.assign(this, { call, format, save: (render) => save(`${address(render)}&download=1`) });
    this.opener = el("button", { type: "button", className: "chip opener", hidden: true, onclick: () => this.open() }, icon("picture"), t("openRender"));
    this.node = el("div", { style: "display:contents" }, this.opener);
  }

  async start(request) {
    const { id } = await this.call("renders", request);
    this.mine.add(id);
    this.show(this.list); // it may have been told of already
  }

  // show takes the list of the server.
  show(list) {
    this.list = list;
    this.opener.hidden = !list.some((r) => r.ready);
    const going = list.filter((r) => !r.ready && !r.problem);
    for (const [id, chip] of this.chips) {
      if (going.some((r) => r.id === id)) continue;
      chip.node.remove();
      this.chips.delete(id);
    }
    for (const { id, format, done } of going) {
      if (!this.chips.has(id)) this.chips.set(id, this.chip(id));
      const { node, text } = this.chips.get(id), far = `${Math.floor(100 * done)}%`;
      text.textContent = t("rendering", { what: t(this.format(format).label), far });
      node.style.setProperty("--done", far);
    }
    for (const render of list) {
      if (!(render.ready || render.problem) || !this.mine.delete(render.id)) continue;
      if (render.ready) this.save(render);
      else say(render.problem);
    }
  }

  open() {
    openGallery(this.list.filter((r) => r.ready).map((r) => ({
      address: address(r), film: this.format(r.format).contentType.startsWith("video/"), version: r.version, at: r.createdAt, save: () => this.save(r),
    })));
  }

  // chip stays the same one while the render goes on, or its button would be gone under
  // the finger.
  chip(id) {
    const text = el("span");
    const node = el("div", { className: "chip render", role: "status" }, text,
      iconButton("close", t("stopRender"), () => this.call(`renders/${id}`, undefined, "DELETE").catch((error) => say(error.message))));
    this.node.append(node);
    return { node, text };
  }
}
