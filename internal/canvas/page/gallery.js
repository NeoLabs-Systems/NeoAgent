// The gallery lies over the page and shows one picture or film at a time, as large as
// there is room.
import { el, iconButton } from "./dom.js";
import { t, when } from "./strings.js";

// openGallery starts with the first of the items, which is the newest. An item is
// { address, film, version, at, save }.
export function openGallery(items) {
  let shown = 0;
  const about = el("span"), frame = el("div", { className: "frame" });
  const older = iconButton("before", t("older"), () => show(shown + 1)), newer = iconButton("after", t("newer"), () => show(shown - 1));
  const box = el("dialog", { className: "gallery", "aria-label": t("openRender"), onclose: () => box.remove(), onkeydown: (event) => {
    const by = { ArrowLeft: 1, ArrowRight: -1 }[event.key];
    if (by && event.target.tagName !== "VIDEO") show(shown + by); // in a film they go back and forth
  } }, el("header", {}, older, newer, about, iconButton("save", t("save"), () => items[shown].save()), iconButton("close", t("close"), () => box.close())), frame);
  older.hidden = newer.hidden = items.length < 2;

  function show(index) {
    const item = items[index];
    if (!item) return;
    shown = index;
    // Really disabled, the button would lose the focus, and the arrow keys with it.
    older.setAttribute("aria-disabled", String(index === items.length - 1));
    newer.setAttribute("aria-disabled", String(index === 0));
    about.textContent = `${t("viewing", { n: item.version })}, ${when(item.at)}`;
    const common = { src: item.address, onerror: () => frame.replaceChildren(el("p", {}, t("failed"))) };
    frame.replaceChildren(item.film
      ? el("video", { ...common, controls: true, autoplay: true, loop: true, muted: true, playsInline: true })
      : el("img", { ...common, alt: about.textContent }));
  }

  show(0);
  document.body.append(box);
  box.showModal();
}
