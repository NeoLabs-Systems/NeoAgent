// Runs first in every artboard on the stage and in pictures. The page around it
// asks with { do: ... } and gets answers with { said: ... }.
(() => {
  const root = document.documentElement;
  const errors = [];
  const tell = (said, more) => parent.postMessage({ said, ...more }, "*");

  addEventListener("error", (e) => { if (e.message) errors.push({ text: e.message, line: e.lineno }); });
  addEventListener("unhandledrejection", (e) => errors.push({ text: String(e.reason), line: 0 }));

  const place = (box) => [box.left, box.top, box.width, box.height];
  const marked = (node) => (node?.nodeType === Node.ELEMENT_NODE ? node : node?.parentElement)?.closest("[data-at]");

  // textAt is the text under a point, if it comes from the source.
  function textAt(x, y) {
    const spot = document.caretPositionFromPoint?.(x, y), range = !spot && document.caretRangeFromPoint?.(x, y);
    const node = spot?.offsetNode ?? range?.startContainer;
    if (node?.nodeType !== Node.TEXT_NODE || !node.data.trim()) return undefined;
    const all = document.createRange();
    all.selectNodeContents(node);
    if (![...all.getClientRects()].some((r) => x >= r.left - 2 && x <= r.right + 2 && y >= r.top - 2 && y <= r.bottom + 2)) return undefined;
    const mark = node.previousSibling, number = mark?.nodeType === Node.COMMENT_NODE && /^text (\d+)$/.exec(mark.data)?.[1];
    return { node, number: Number(number) || 0 };
  }

  function describe(x, y) {
    const text = textAt(x, y), node = marked(text?.node ?? document.elementFromPoint(x, y));
    if (!node || node === document.body) return {};
    const style = getComputedStyle(node), words = node.textContent.trim().replace(/\s+/g, " ");
    return {
      line: Number(node.dataset.at), tag: node.localName, box: place(node.getBoundingClientRect()), text: words.slice(0, 80), editable: Boolean(text?.number),
      font: text && `${style.fontFamily.split(",")[0].replace(/["']/g, "")} ${Math.round(parseFloat(style.fontSize) * 10) / 10}`,
    };
  }

  // edit lets the user type into one text; it ends with Enter or a click elsewhere.
  function edit(x, y) {
    const text = textAt(x, y);
    if (!text?.number) return tell("edited", {});
    const before = text.node.data, field = document.createElement("span");
    field.contentEditable = "plaintext-only";
    field.spellcheck = false;
    field.style.cssText = "outline:2px solid currentColor;outline-offset:.12em;border-radius:2px;white-space:pre-wrap;cursor:text";
    field.textContent = before.trim();
    text.node.replaceWith(field);
    field.focus();
    getSelection().selectAllChildren(field);
    let done = false;
    const finish = (keep) => {
      if (done) return;
      done = true;
      const value = field.innerText.trim();
      const changed = keep && value && value !== before.trim();
      text.node.data = changed ? before.replace(before.trim(), () => value) : before;
      field.replaceWith(text.node);
      tell("edited", changed ? { text: text.number, value } : {});
    };
    field.addEventListener("blur", () => finish(true));
    field.addEventListener("keydown", (e) => {
      if (e.key === "Enter" && !e.shiftKey) { e.preventDefault(); finish(true); }
      if (e.key === "Escape") finish(false);
      e.stopPropagation();
    }, true);
    return undefined;
  }

  const answers = {
    set({ variables = {}, attributes = {} }) {
      for (const [name, value] of Object.entries(variables)) root.style.setProperty(name, value);
      for (const [name, value] of Object.entries(attributes)) root.setAttribute(name, value);
    },
    pick: ({ at }) => tell("picked", describe(...at)),
    edit: ({ at }) => edit(...at),
    click({ selector }) {
      const target = document.querySelector(selector);
      target?.click();
      tell("clicked", { selector, found: Boolean(target) });
    },
    inspect: ({ fonts, height }) => tell("inspected", { findings: globalThis.inspect({ errors, fonts, height, marked }) }),
  };
  addEventListener("message", (e) => { if (e.source === parent) answers[e.data?.do]?.(e.data); });

  // Links lead to other artboards; the page around decides how to get there.
  addEventListener("click", (e) => {
    const to = e.target.closest?.("a[href]")?.getAttribute("href");
    if (!to || to.startsWith("#")) return;
    e.preventDefault();
    tell("go", { to });
  });
  addEventListener("keydown", (e) => {
    if (!e.defaultPrevented && !e.target.closest?.("input,textarea,select,[contenteditable]")) tell("key", { key: e.key });
  });

  addEventListener("load", async () => {
    await document.fonts.ready;
    new ResizeObserver(() => tell("height", { height: Math.ceil(root.getBoundingClientRect().height) })).observe(root);
    tell("ready", { height: Math.ceil(root.getBoundingClientRect().height) });
  });
})();
