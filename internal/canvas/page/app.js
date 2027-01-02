// The page of one canvas. It knows versions, controls and files; how a kind of
// canvas looks is up to its viewer.js, whose default export is
//
//   mount(stage, host) -> { show(build), render() }
//
// show can take its time. When the files of the build do not come, it clears the stage,
// so that nothing old is taken for the new build, and fails. render says how a picture
// looks like the stage now, in the words of the guide; it may be missing.
//
// host = { t, theme, el, icon, iconButton, menu, closeMenu, say, tray, asset(build, name),
// mention(text), change(hand) }; mention is missing when there is no chat around the page.
// It can also export words, by language, and showsFindings = true when it shows the
// findings of a build itself.
import { closeMenu, el, icon, iconButton, menu, say } from "./dom.js";
import { Controls } from "./controls.js";
import { Renders } from "./renders.js";
import { addWords, language, t, when } from "./strings.js";

const query = new URLSearchParams(location.search);
const theme = query.get("theme") ?? (matchMedia("(prefers-color-scheme: dark)").matches ? "dark" : "light");
document.documentElement.dataset.theme = theme;
document.documentElement.lang = language;

const bar = document.getElementById("bar"), stage = document.getElementById("stage"), panel = document.getElementById("controls");
const embedded = query.has("embedded");
const beside = query.get("embedded") === "beside"; // of the chat, which can have the room back

let state; // what the server last told
let viewer, viewing = 0; // the version the user went back to, 0 for the newest
let shown; // the key of the build on the stage

// unfinished says that an agent is still at work on what is on the stage. Until it is
// done there is only an impression of it, and nothing to do with it.
const unfinished = () => Boolean(state.making) && !viewing;

// tell passes something to the app around the page.
function tell(message) {
  const text = JSON.stringify({ canvas: state?.canvas.id, ...message });
  if (window.CanvasHost) window.CanvasHost.postMessage(text);
  else parent.postMessage(text, location.origin);
}

async function call(path, body, method = body ? "POST" : "GET") {
  const response = await fetch(path, { method, headers: { "Content-Type": "application/json" }, body: body && JSON.stringify(body) });
  const answer = await response.json().catch(() => ({}));
  if (response.status === 401 && embedded) tell({ type: "expired" }); // the app opens the page anew
  if (!response.ok) throw Object.assign(new Error(answer.problem ?? answer.error ?? t("failed")), { status: response.status });
  return answer;
}

const working = el("div", { className: "working", hidden: true });
let jobs = 0;

// waiting shows that something is under way. A canvas may have to be built again
// first, which takes some seconds.
async function waiting(job) {
  const late = setTimeout(() => { working.hidden = false; if (!state) empty.hidden = false; }, 250);
  jobs++;
  try {
    return await job();
  } finally {
    clearTimeout(late);
    if (--jobs === 0) working.hidden = true;
  }
}

const busy = (job) => waiting(job).catch((error) => { say(error.message); });

async function load() {
  const next = await call(viewing ? `state?version=${viewing}` : "state");
  await render(next);
}

// refresh loads what is new. What changes meanwhile is loaded after that, once.
let loading = false, outdated = false;

async function refresh() {
  outdated = true;
  if (loading) return;
  loading = true;
  try {
    while (outdated && !viewing) {
      outdated = false;
      await load();
    }
  } finally {
    loading = false;
  }
}

async function render(next) {
  state = next;
  document.title = state.canvas.title;
  drawBar();
  drawBanner();
  const { build } = state;
  empty.hidden = Boolean(build);
  empty.replaceChildren(...(unfinished() ? coming(t("emptyText")) : [el("b", {}, t("nothingTitle")), el("p", {}, t("nothingText"))]));
  drawControls(build?.controls ?? []);
  if (unfinished()) veil(true);
  if (build) {
    viewer ??= await mountViewer(state.canvas.kind);
    if (build.key !== shown) await display(build);
  }
  veil(unfinished());
}

function veil(on) {
  stage.classList.toggle("making", on);
  stage.inert = on;
  sign.hidden = !on || !state.build;
  // A render is finished for itself, so it stays within reach.
  const place = on ? sign : tray;
  if (renders.node.parentNode !== place) place.append(renders.node);
}

// display puts a build on the stage.
async function display(build) {
  try {
    shown = build.key;
    await viewer.show(build);
  } catch {
    shown = undefined;
    if (!unfinished()) say(t("failed")); // the next draft is on its way
  }
}

async function mountViewer(kind) {
  const module = await import(`/canvas-app/${kind}/viewer.js`);
  if (module.words) addWords(module.words);
  if (module.showsFindings) hints.remove();
  return module.default(stage, {
    t, theme, el, icon, iconButton, menu, closeMenu, say, tray,
    asset: (build, name) => `build/${build.key}/${name}`,
    mention: embedded ? (text) => { tell({ type: "mention", text: `${state.canvas.title}, ${text}` }); say(t("mentioned")); } : undefined,
    change: (hand) => set({ hand }),
  });
}

// The bar on top.
const title = el("h1", { title: t("rename"), contentEditable: "plaintext-only", spellcheck: false });
title.addEventListener("keydown", (event) => { if (event.key === "Enter" || event.key === "Escape") { event.preventDefault(); title.blur(); } });
title.addEventListener("blur", () => {
  const name = title.textContent.trim();
  if (name && name !== state.canvas.title) busy(async () => render(await call("change", { title: name })));
  else title.textContent = state.canvas.title;
});
const versionsButton = iconButton("history", t("versions"), () => menu(versionsButton, versionList()), { text: "" });
const saveButton = iconButton("save", t("save"), () => menu(saveButton, formatList()));
const controlsButton = iconButton("sliders", t("controls"), () => showControls(panel.hidden), { pressed: true });
controlsButton.hidden = true;

function drawBar() {
  if (!bar.firstChild) {
    bar.append(el("div", { className: "title" }, title), versionsButton, saveButton, controlsButton);
    if (beside) bar.append(iconButton("minimize", t("minimize"), () => tell({ type: "minimize" })));
    if (embedded) bar.append(iconButton("close", t("close"), () => tell({ type: "close" })));
  }
  if (document.activeElement !== title) title.textContent = state.canvas.title;
  versionsButton.hidden = !state.versions?.length;
  versionsButton.lastChild.textContent = `v${state.version.version}`;
  saveButton.hidden = !state.build || unfinished();
}

function versionList() {
  return state.versions.map((v, i) => el("button", {
    type: "button", role: "menuitem", "aria-current": String(v.version === state.version.version),
    onclick: () => { closeMenu(); visit(i === 0 ? 0 : v.version); },
  }, el("span", {}, v.note || t(v.author === "user" ? "adjusted" : "viewing", { n: v.version })),
  el("small", { className: v.problem ? "bad" : "" }, v.problem ? t("broken") : i === 0 ? t("newest") : `v${v.version}`),
  el("small", {}, `${v.author === "user" ? t("byUser") : t("byAgent")}, ${when(v.createdAt)}`)));
}

function visit(version) {
  viewing = version;
  busy(load);
}

// formatList offers the whole and, when there are few, every part beside it. A prop is
// only there to look at.
function formatList() {
  const parts = (state.build.scene?.parts ?? []).filter((p) => !p.prop), byPart = parts.length > 1 ? state.exports.filter((e) => e.byPart) : [];
  const { version } = state.version;
  const file = ({ format }, part) => () => save(`export/${format}?version=${version}${part ? `&part=${encodeURIComponent(part)}` : ""}`);
  const rendered = ({ format }) => () => busy(() => renders.start({ version, format, render: viewer?.render?.() }));
  const one = (p) => byPart.map((e) => formatButton(e.label, p.name, file(e, p.name)));
  const whole = state.exports.map((e) => formatButton(e.label, byPart.includes(e) ? t("whole") : "", e.rendered ? rendered(e) : file(e)));
  if (parts.length * byPart.length <= 8) return [...whole, ...parts.flatMap(one)];
  const pick = (p) => el("button", { type: "button", role: "menuitem", onclick: () => { closeMenu(); menu(saveButton, one(p)); } }, el("span", {}, p.name));
  return [...whole, el("button", { type: "button", role: "menuitem", onclick: () => { closeMenu(); menu(saveButton, parts.map(pick)); } }, el("span", {}, t("onePart")), el("small", {}, "›"))];
}

function formatButton(label, what, onclick) {
  return el("button", { type: "button", role: "menuitem", onclick: () => { closeMenu(); onclick(); } }, el("span", {}, t(label)), el("small", {}, what));
}

// save fetches first, so that a failure can be told instead of saved.
function save(path) {
  if (window.CanvasHost) return tell({ type: "save", path });
  return busy(async () => {
    const response = await fetch(path);
    if (!response.ok) throw new Error((await response.json().catch(() => ({}))).problem ?? t("failed"));
    const name = /filename\*?=(?:utf-8'')?"?([^";]+)/i.exec(response.headers.get("Content-Disposition") ?? "")?.[1] ?? "canvas";
    const url = URL.createObjectURL(await response.blob());
    el("a", { href: url, download: decodeURIComponent(name) }).click();
    setTimeout(() => URL.revokeObjectURL(url), 60_000);
  });
}

// What the user should know about the version on the stage.
const banner = el("div", { className: "banner", hidden: true });
const hints = el("button", { type: "button", className: "chip warn", hidden: true, onclick: () => menu(hints, hintList()) });

function drawBanner() {
  const newest = state.versions?.[0], { version } = state.version;
  if (viewing && newest) {
    banner.replaceChildren(el("span", {}, t("viewing", { n: version })),
      el("button", { type: "button", className: "button quiet", onclick: () => visit(0) }, t("back")),
      el("button", { type: "button", className: "button", onclick: () => restore(version) }, t("restore")));
  } else if (newest?.problem) {
    banner.replaceChildren(el("span", { title: newest.problem }, t("behind")), el("span"));
  }
  banner.hidden = !(viewing || newest?.problem) || unfinished();
  const found = state.build?.findings ?? [];
  hints.hidden = !found.length;
  hints.replaceChildren(icon("hint"), found.length === 1 ? t("one hint") : t("hints", { n: found.length }));
}

function hintList() {
  return state.build.findings.map((f) => el("div", { className: "says" }, f.text, f.where && el("small", {}, f.where)));
}

function restore(version) {
  viewing = 0;
  busy(async () => {
    await render(await call("change", { restore: version }));
    say(t("restored", { n: version }));
  });
}

// The controls. While one moves, only the latest value is worth building.
const controls = new Controls(panel, { onTry: preview, onSet: (values) => set({ values }) });
let wanted, trying = false, panelWanted = true;

// set changes what is on the stage, also when that is not the newest version.
function set(change) {
  const { version } = state.version;
  const from = version === state.versions[0].version ? {} : { restore: version };
  viewing = 0;
  return busy(async () => render(await call("change", { ...from, ...change })));
}

function drawControls(list) {
  const none = !list.length || unfinished();
  controlsButton.hidden = none;
  if (!none) controls.show(list);
  panel.hidden = none || !panelWanted;
}

function showControls(on) {
  panelWanted = on;
  panel.hidden = !on;
  controlsButton.setAttribute("aria-pressed", String(on));
}

async function preview(values) {
  wanted = { ...wanted, ...values };
  if (trying) return;
  trying = true;
  while (wanted) {
    const values = wanted;
    wanted = undefined;
    const build = await call("preview", { version: state.version.version, values }).catch(() => undefined);
    if (build && !wanted) display(build);
  }
  trying = false;
}

// Live: the server says when something changed.
let lost = false;

function listen() {
  const events = new EventSource("events");
  events.onopen = () => { if (lost) refresh().catch(() => {}); lost = false; };
  events.onmessage = () => { refresh().catch(() => {}); };
  events.addEventListener("renders", (event) => renders.show(JSON.parse(event.data)));
  events.onerror = () => {
    if (!lost) say(t("offline"));
    lost = true;
    // The browser tries again by itself, but not after an answer such as 502.
    if (events.readyState === EventSource.CLOSED) setTimeout(reconnect, 3000);
  };
}

function reconnect() {
  load().then(listen, (error) => { if (error.status !== 401 && error.status !== 404) setTimeout(reconnect, 3000); });
}

const coming = (text = "") => [el("div", { className: "pulse" }), el("b", {}, t("emptyTitle")), el("p", {}, text)];
const empty = el("div", { className: "empty", hidden: true }, coming()); // until it is known what there is
const renders = new Renders({ call, save, format: (name) => state.exports.find((e) => e.format === name) });
const tray = el("div", { className: "tray" }, renders.node, hints);
const sign = el("div", { className: "signs", hidden: true }, el("div", { className: "sign" }, el("div", { className: "pulse" }), t("making")));
stage.append(empty, banner, working, tray);
stage.after(sign);

waiting(load).then(listen, (error) => {
  empty.replaceChildren(el("b", {}, error.status === 401 || error.status === 404 ? t("gone") : error.message));
  empty.hidden = false;
});
