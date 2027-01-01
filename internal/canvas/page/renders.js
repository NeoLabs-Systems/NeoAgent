// The pictures and films of a canvas that are in the making: how far they are, and a
// button to stop each.
import { el, iconButton, say } from "./dom.js";
import { t } from "./strings.js";

export class Renders {
  mine = new Set(); // what the user asked for on this page, and wants saved
  list = [];
  chips = new Map(); // by the id of the render

  // call talks to the server, save saves a file, and label names a format.
  constructor({ call, save, label }) {
    Object.assign(this, { call, save, label });
    this.node = el("div", { style: "display:contents" });
  }

  async start(request) {
    const { id } = await this.call("renders", request);
    this.mine.add(id);
    this.show(this.list); // it may have been told of already
  }

  // show takes the list of the server.
  show(list) {
    this.list = list;
    const going = list.filter((r) => !r.ready && !r.problem);
    for (const [id, chip] of this.chips) {
      if (going.some((r) => r.id === id)) continue;
      chip.node.remove();
      this.chips.delete(id);
    }
    for (const { id, format, done } of going) {
      if (!this.chips.has(id)) this.chips.set(id, this.chip(id));
      const { node, text } = this.chips.get(id), far = `${Math.floor(100 * done)}%`;
      text.textContent = t("rendering", { what: this.label(format), far });
      node.style.setProperty("--done", far);
    }
    for (const { id, format, ready, problem } of list) {
      if (!(ready || problem) || !this.mine.delete(id)) continue;
      if (ready) this.save(`export/${format}?render=${id}`);
      else say(problem);
    }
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
