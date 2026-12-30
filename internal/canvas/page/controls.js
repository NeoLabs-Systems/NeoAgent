// The controls of a canvas: a slider, switch, choice, color or text for every
// setting its author offers.
import { el, iconButton } from "./dom.js";
import { t } from "./strings.js";

// Controls keeps the elements in place while values change, so that a slider
// can be dragged through any number of builds.
export class Controls {
  // onTry gets a value while it moves, onSet when it stays.
  constructor(box, { onTry, onSet }) {
    this.box = box;
    this.onTry = onTry;
    this.onSet = onSet;
    this.shape = "";
    this.rows = new Map();
  }

  show(controls) {
    const shape = JSON.stringify(controls.map(({ value, ...rest }) => rest));
    if (shape !== this.shape) this.build(controls, shape);
    for (const c of controls) this.rows.get(c.name)?.(c.value);
    this.reset.hidden = controls.every((c) => c.value === c.default);
  }

  build(controls, shape) {
    this.shape = shape;
    this.rows.clear();
    this.reset = iconButton("reset", t("reset"), () => this.onSet(Object.fromEntries(controls.map((c) => [c.name, null]))), { text: t("reset") });
    this.reset.querySelector(".label").classList.remove("label");
    const groups = new Map();
    for (const c of controls) groups.set(c.group ?? "", [...(groups.get(c.group ?? "") ?? []), c]);
    this.box.replaceChildren(...[...groups].flatMap(([name, list]) => [name && el("h2", {}, name), ...list.map((c) => this.row(c))]).filter(Boolean), this.reset);
  }

  row(c) {
    const make = { number, switch: toggle, choice, color, text }[c.type] ?? text;
    const { nodes, set, wide } = make(c, (value) => this.onTry({ [c.name]: value }), (value) => this.onSet({ [c.name]: value }));
    this.rows.set(c.name, set);
    return el("div", { className: wide ? "control wide" : "control" }, el("label", { for: id(c) }, c.label), nodes);
  }
}

const id = (c) => `control-${c.name}`;

// quiet leaves a field alone that the user is typing into.
const quiet = (input, value) => { if (document.activeElement !== input) input.value = value; };

function number(c, onTry, onSet) {
  const decimals = Math.min(4, (String(c.step).split(".")[1] ?? "").length);
  const range = el("input", { type: "range", min: c.min, max: c.max, step: c.step, "aria-label": c.label });
  const field = el("input", { id: id(c), type: "number", className: "field", min: c.min, max: c.max, step: "any" });
  const fill = () => range.style.setProperty("--at", `${(100 * (range.value - c.min)) / (c.max - c.min)}%`);
  let held = false;
  range.addEventListener("input", () => {
    held = true;
    field.value = range.value;
    fill();
    onTry(Number(range.value));
  });
  range.addEventListener("change", () => {
    held = false;
    onSet(Number(range.value));
  });
  field.addEventListener("change", () => {
    const value = Math.min(c.max, Math.max(c.min, Number(field.value)));
    if (field.value !== "" && Number.isFinite(value)) onSet(value);
  });
  return {
    nodes: [el("span", { className: "number" }, field, c.unit ?? ""), range],
    set(value) {
      if (held) return;
      range.value = value;
      quiet(field, Number(value.toFixed(decimals)));
      fill();
    },
  };
}

function toggle(c, _, onSet) {
  const input = el("input", { id: id(c), type: "checkbox", role: "switch", className: "switch", onchange: () => onSet(input.checked) });
  return { nodes: input, set: (value) => { input.checked = value; } };
}

function choice(c, _, onSet) {
  const short = c.options.length <= 4 && c.options.join("").length <= 26;
  if (!short) {
    const select = el("select", { id: id(c), className: "field", onchange: () => onSet(c.options[select.selectedIndex]) },
      c.options.map((o) => el("option", {}, String(o))));
    return { nodes: select, wide: true, set: (value) => { select.selectedIndex = c.options.indexOf(value); } };
  }
  const buttons = c.options.map((o) => el("button", { type: "button", onclick: () => onSet(o) }, String(o)));
  return {
    nodes: el("div", { id: id(c), className: "segments", role: "group", "aria-label": c.label }, buttons), wide: true,
    set: (value) => buttons.forEach((b, i) => b.setAttribute("aria-pressed", String(c.options[i] === value))),
  };
}

function color(c, onTry, onSet) {
  const input = el("input", { id: id(c), type: "color", oninput: () => onTry(input.value), onchange: () => onSet(input.value) });
  return { nodes: input, set: (value) => quiet(input, value) };
}

function text(c, onTry, onSet) {
  const input = el("input", { id: id(c), type: "text", className: "field", oninput: () => onTry(input.value), onchange: () => onSet(input.value) });
  return { nodes: input, wide: true, set: (value) => quiet(input, value) };
}
