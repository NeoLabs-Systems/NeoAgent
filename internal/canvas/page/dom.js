// Small helpers for building the page.

const paths = {
  close: "M6 6l12 12M18 6L6 18",
  minimize: "M6 4.5h12A1.5 1.5 0 0 1 19.5 6v12a1.5 1.5 0 0 1-1.5 1.5H6A1.5 1.5 0 0 1 4.5 18V6A1.5 1.5 0 0 1 6 4.5M15 4.5v15M8.5 9.5 11 12l-2.5 2.5",
  sliders: "M4 7h9M17 7h3M4 17h3M11 17h9M15 4.5v5M9 14.5v5",
  history: "M4 12a8 8 0 1 0 2.6-5.9M4 4v4h4M12 8v4.5l3 1.8",
  save: "M12 4v11M7.5 11 12 15.5 16.5 11M5 19.5h14",
  hint: "M12 4a6 6 0 0 0-3.5 10.9V17h7v-2.1A6 6 0 0 0 12 4M9.5 20h5",
  reset: "M5 12a7 7 0 1 1 2.2 5.1M5 19v-4.5h4.5",
  fit: "M4 9V5.5A1.5 1.5 0 0 1 5.5 4H9M15 4h3.5A1.5 1.5 0 0 1 20 5.5V9M20 15v3.5a1.5 1.5 0 0 1-1.5 1.5H15M9 20H5.5A1.5 1.5 0 0 1 4 18.5V15M9.5 9.5h5v5h-5z",
  picture: "M5.5 4.5h13A1.5 1.5 0 0 1 20 6v12a1.5 1.5 0 0 1-1.5 1.5h-13A1.5 1.5 0 0 1 4 18V6a1.5 1.5 0 0 1 1.5-1.5M4.5 17l4.5-4.500 3.500 3.500 2.500-2.500 4.500 4M15 9h.01",
  before: "M14.5 6l-6 6 6 6",
  after: "M9.5 6l6 6-6 6",
  open: "M14 5h5v5M19 5l-8 8M17 14v4.5H5.5V7H10",
};

// icon draws one of the names above, or a path a viewer brings along.
export function icon(name) {
  const svg = document.createElementNS("http://www.w3.org/2000/svg", "svg");
  svg.setAttribute("viewBox", "0 0 24 24");
  svg.setAttribute("aria-hidden", "true");
  const path = document.createElementNS(svg.namespaceURI, "path");
  path.setAttribute("d", paths[name] ?? name);
  path.setAttribute("fill", "none");
  path.setAttribute("stroke", "currentColor");
  path.setAttribute("stroke-width", "1.8");
  path.setAttribute("stroke-linecap", "round");
  path.setAttribute("stroke-linejoin", "round");
  svg.append(path);
  return svg;
}

// el makes an element: properties that start with "on" are listeners, those
// with a dash and role are attributes, the rest is set as it is.
export function el(tag, props = {}, ...children) {
  const node = document.createElement(tag);
  for (const [key, value] of Object.entries(props)) {
    if (value === undefined || value === null) continue;
    if (key.startsWith("on")) node.addEventListener(key.slice(2), value);
    else if (key.includes("-") || key === "role" || key === "for") node.setAttribute(key, value);
    else node[key] = value;
  }
  node.append(...children.flat(Infinity).filter((c) => c !== null && c !== undefined && c !== false));
  return node;
}

// iconButton is a button with an icon and a tooltip; text shows beside it.
export function iconButton(name, label, onclick, { pressed, text } = {}) {
  return el("button", {
    type: "button", className: "icon", title: label, "aria-label": label, onclick,
    "aria-pressed": pressed === undefined ? undefined : String(pressed),
  }, icon(name), text && el("span", { className: "label" }, text));
}

let open;

// menu opens under a button and closes at the next click elsewhere.
export function menu(button, ...content) {
  if (open) {
    const again = open.button === button;
    open.close();
    if (again) return;
  }
  const box = el("div", { className: "menu", role: "menu" }, content);
  document.body.append(box);
  const at = button.getBoundingClientRect(), size = box.getBoundingClientRect();
  box.style.left = `${Math.max(8, Math.min(at.left, innerWidth - size.width - 8))}px`;
  box.style.top = at.bottom + size.height + 8 < innerHeight ? `${at.bottom + 6}px` : `${Math.max(8, at.top - size.height - 6)}px`;
  button.setAttribute("aria-expanded", "true");
  const leave = (event) => {
    if (event.type === "keydown" ? event.key !== "Escape" : box.contains(event.target) || button.contains(event.target)) return;
    close();
  };
  const close = () => {
    box.remove();
    button.removeAttribute("aria-expanded");
    removeEventListener("pointerdown", leave, true);
    removeEventListener("keydown", leave, true);
    removeEventListener("blur", close);
    open = undefined;
  };
  addEventListener("pointerdown", leave, true);
  addEventListener("keydown", leave, true);
  addEventListener("blur", close); // a click into a frame of the stage
  open = { button, close };
  box.querySelector("button")?.focus({ preventScroll: true });
}

export function closeMenu() { open?.close(); }

const status = document.getElementById("status");
let hiding;

// say shows a short message for a moment, also over an open dialog.
export function say(text) {
  const top = document.querySelector("dialog[open]") ?? document.body;
  if (status.parentNode !== top) top.append(status);
  status.textContent = text;
  status.classList.add("shown");
  clearTimeout(hiding);
  hiding = setTimeout(() => status.classList.remove("shown"), 3200);
}
