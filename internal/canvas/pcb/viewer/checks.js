// What the checks of the board found, and the voltages they saw.
import { line, svg } from "./sheet.js";

const count = (report, levels) => (report.findings ?? []).filter((f) => levels.includes(f.level) && !f.waived).length;

export class Checks {
  // open is called with a finding that was tapped, turned when the list opens or closes.
  constructor(stage, host, { open, turned }) {
    Object.assign(this, { host, open, turned });
    const { el } = host;
    this.chip = el("button", { type: "button", className: "chip checks", "aria-expanded": "false", onclick: () => this.toggle() });
    this.card = el("section", { className: "card checks", hidden: true, "aria-label": host.t("checks") });
    host.tray.prepend(this.chip);
    stage.append(this.card);
  }

  toggle(on = this.card.hidden) {
    this.card.hidden = !on;
    this.chip.setAttribute("aria-expanded", String(on));
    this.turned(on);
  }

  show({ reports, curves }) {
    const { t, el, iconButton } = this.host, all = reports ?? [];
    const total = (...levels) => all.reduce((sum, r) => sum + count(r, levels), 0);
    const totals = { fault: total("fault"), gap: total("gap"), warning: total("warning", "look") };
    const says = Object.entries(totals).filter(([, n]) => n).map(([level, n]) => (n === 1 ? t(`one ${level}`) : t(`count ${level}`, { count: n })));
    const state = totals.fault ? "fault" : totals.gap ? "gap" : "fine";
    if (state === "fine") says.unshift(t(all.every((r) => r.verdict === "passed") ? "allPassed" : "checks"));
    this.chip.hidden = !all.length;
    this.chip.dataset.state = state;
    this.chip.replaceChildren(el("span", { className: "light" }), says.join(", "));
    this.card.replaceChildren(
      el("header", {}, el("h2", {}, t("checks")), iconButton("close", t("close"), () => this.toggle(false))),
      ...all.map((r) => this.stage(r)), ...(curves?.length ? [this.curves(curves)] : []));
  }

  stage(report) {
    const { t, el } = this.host, { verdict } = report, findings = report.findings ?? [];
    const order = ["fault", "gap", "look", "warning"], list = (some) => el("ul", {}, some.map((f) => this.finding(f)));
    const active = findings.filter((f) => !f.waived && f.level !== "note").sort((a, b) => order.indexOf(a.level) - order.indexOf(b.level));
    const folded = (word, some) => some.length > 0 && el("details", {}, el("summary", {}, t(word, { count: some.length })), list(some));
    return el("article", {},
      el("h3", { "data-state": { failed: "fault", incomplete: "gap", passed: "fine" }[verdict] ?? "" }, el("span", { className: "light" }), t(`stage ${report.stage}`),
        el("small", {}, `${t(`verdict ${verdict}`)}, ${t("judged", { count: report.judged })}`)),
      active.length > 0 && list(active), folded("accepted", findings.filter((f) => f.waived)), folded("notes", findings.filter((f) => !f.waived && f.level === "note")));
  }

  finding(f) {
    const { t, el } = this.host;
    const says = [el("small", { "data-state": f.level }, `${t(`level ${f.level}`)}${f.at ? ` · ${f.at}` : ""}`), el("span", {}, f.text), f.waived && el("small", {}, f.waived)];
    return el("li", {}, f.spot || f.at ? el("button", { type: "button", onclick: () => this.open(f) }, says) : el("div", {}, says));
  }

  curves(curves) {
    const { t, el } = this.host;
    return el("article", {}, el("h3", {}, t("curves")), el("div", { className: "curves" }, curves.map((c) => this.curve(c))));
  }

  // curve draws one voltage over time, with the range that is allowed.
  curve({ name, net, t: times, v, low, high }) {
    const { t, el } = this.host, width = 150, height = 54;
    const from = times[0], to = times.at(-1), top = 1.08 * Math.max(...v, high ?? 0), bottom = Math.min(0, ...v);
    const x = (at) => ((at - from) / (to - from || 1)) * width, y = (volts) => height - ((volts - bottom) / (top - bottom || 1)) * height;
    const number = (value) => new Intl.NumberFormat(document.documentElement.lang, { maximumSignificantDigits: 3 }).format(value);
    const span = to - from, time = span < 1e-3 ? `${number(1e6 * span)} µs` : span < 1 ? `${number(1e3 * span)} ms` : `${number(span)} s`;
    const says = el("small", {}, `${number(Math.min(...v))} – ${number(Math.max(...v))} V`), rest = says.textContent;
    const dot = svg("circle", { r: 3, class: "dot", visibility: "hidden" });
    const box = svg("svg", { viewBox: `0 -4 ${width} ${height + 8}`, role: "img", "aria-label": `${net}: ${rest}` },
      svg("path", { class: "zero", d: `M0 ${y(0)}H${width}` }),
      ...[low, high].filter(Boolean).map((limit) => svg("path", { class: "limit", d: `M0 ${y(limit)}H${width}` })),
      svg("path", { class: "volts", d: line(times.flatMap((at, i) => [x(at).toFixed(1), y(v[i]).toFixed(1)])) }), dot);
    box.addEventListener("pointermove", (e) => {
      const area = box.getBoundingClientRect(), at = from + ((e.clientX - area.left) / area.width) * span, i = Math.max(0, times.findLastIndex((other) => other <= at));
      dot.setAttribute("cx", x(times[i]));
      dot.setAttribute("cy", y(v[i]));
      dot.setAttribute("visibility", "visible");
      const passed = times[i] - from;
      says.textContent = `${number(v[i])} V, ${passed < 1e-3 ? `${number(1e6 * passed)} µs` : `${number(1e3 * passed)} ms`}`;
    });
    box.addEventListener("pointerleave", () => { dot.setAttribute("visibility", "hidden"); says.textContent = rest; });
    return el("figure", {}, el("figcaption", {}, el("b", {}, net), ` ${t(`curve ${name}`)}`), box, el("div", { className: "ends" }, says, el("small", {}, time)));
  }
}
