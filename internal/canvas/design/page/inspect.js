// Looks through a drawn artboard for what a careful designer would notice. It
// only measures; whether something is meant that way is for the author to say.
globalThis.inspect = ({ errors, fonts, height, marked }) => {
  const findings = errors.map(({ text, line }) => ({ kind: "script", text: `the script fails: ${text}`, line }));
  const wide = innerWidth, high = height || Infinity;
  const quote = (text) => `"${text.trim().replace(/\s+/g, " ").slice(0, 40)}"`;
  const add = (kind, node, text) => findings.push({ kind, text, line: Number(marked(node)?.dataset.at) || 0 });

  const paint = document.createElement("canvas").getContext("2d", { willReadFrequently: true });
  const colors = new Map();
  const color = (css) => {
    if (!colors.has(css)) {
      paint.clearRect(0, 0, 1, 1);
      paint.fillStyle = css;
      paint.fillRect(0, 0, 1, 1);
      const [r, g, b, a] = paint.getImageData(0, 0, 1, 1).data;
      colors.set(css, [r, g, b, a / 255]);
    }
    return colors.get(css);
  };
  const light = ([r, g, b]) => [r, g, b].map((v) => (v / 255 <= 0.04045 ? v / 255 / 12.92 : ((v / 255 + 0.055) / 1.055) ** 2.4)).reduce((sum, v, i) => sum + v * [0.2126, 0.7152, 0.0722][i], 0);

  // Every text with the lines it is set in. A line counts as high as its capital
  // letters, since the boxes of tight lines overlap without touching.
  const texts = [];
  const walk = document.createTreeWalker(document.body, NodeFilter.SHOW_TEXT);
  while (walk.nextNode()) {
    const node = walk.currentNode, holder = node.parentElement;
    if (!node.data.trim() || /^(script|style|noscript|template|title)$/.test(holder.localName) || !holder.checkVisibility({ opacityProperty: true, visibilityProperty: true })) continue;
    const range = document.createRange(), style = getComputedStyle(holder), size = parseFloat(style.fontSize);
    range.selectNodeContents(node);
    const lines = [...range.getClientRects()].filter((r) => r.width > 1 && r.height > 1).map((r) => {
      const middle = (r.top + r.bottom) / 2, half = Math.min(r.height / 2, 0.36 * size);
      return { left: r.left, right: r.right, top: middle - half, bottom: middle + half };
    });
    if (lines.length) texts.push({ node, holder, style, size, lines, words: node.data });
  }

  const known = new Set(fonts.map((f) => f.toLowerCase()));
  const generic = /^(serif|sans-serif|monospace|cursive|fantasy|system-ui|ui-.*|-apple-system|blinkmacsystemfont|emoji|math)$/;
  const missing = new Set();
  for (const text of texts) {
    const { holder, style, size, lines, words } = text;
    const family = style.fontFamily.split(",")[0].replace(/["']/g, "").trim();
    if (!known.has(family.toLowerCase()) && !generic.test(family.toLowerCase()) && !missing.has(family)) {
      missing.add(family);
      add("font", holder, `the font ${family} is not there, so another one is shown. There are: ${fonts.join(", ")}`);
    }
    if (size < 9) add("small", holder, `${quote(words)} is only ${Math.round(size * 10) / 10} pixels high`);

    if (lines.some((l) => (l.right > wide + 2 && l.left < wide) || (l.bottom > high + 2) || (l.left < -2 && l.right > 0) || (l.top < -2 && l.bottom > 0))) {
      add("outside", holder, `${quote(words)} runs over the edge of the artboard`);
      continue;
    }
    for (let box = holder; box && box !== document.body; box = box.parentElement) {
      const s = getComputedStyle(box);
      if (!/hidden|clip/.test(s.overflowX + s.overflowY)) continue;
      const r = box.getBoundingClientRect();
      if (s.textOverflow !== "ellipsis" && r.width > 2 && lines.some((l) => l.right > r.right + 2 || l.bottom > r.bottom + 2 || l.left < r.left - 2 || l.top < r.top - 2)) {
        add("cut", holder, `${quote(words)} is cut off by <${box.localName}> in line ${marked(box)?.dataset.at ?? "?"}`);
      }
      break;
    }

    // What lies over and under the middle of the first line.
    const x = (lines[0].left + lines[0].right) / 2, y = (lines[0].top + lines[0].bottom) / 2;
    const stack = document.elementsFromPoint(x, y), own = stack.findIndex((e) => e === holder || holder.contains(e));
    if (own < 0) continue;
    const solid = (e) => { const s = getComputedStyle(e); return /^(img|video|canvas)$/.test(e.localName) || s.backgroundImage !== "none" || color(s.backgroundColor)[3] > 0.6; };
    const over = stack.slice(0, own).find((e) => !e.contains(holder) && solid(e));
    if (over) {
      add("covered", holder, `${quote(words)} lies under <${over.localName}> in line ${marked(over)?.dataset.at ?? "?"}`);
      continue;
    }
    let ground = [255, 255, 255, 1];
    for (const e of stack.slice(own)) {
      const s = getComputedStyle(e);
      if (/^(img|video|canvas|svg)$/.test(e.localName) || s.backgroundImage !== "none") { ground = undefined; break; }
      const c = color(s.backgroundColor);
      if (c[3] > 0.95) { ground = c; break; }
      if (c[3] > 0.05) { ground = undefined; break; } // see-through colors are left to the eye
    }
    let shown = 1;
    for (let e = holder; e; e = e.parentElement) shown *= Number(getComputedStyle(e).opacity);
    const ink = color(style.webkitTextFillColor || style.color);
    if (!ground || ink[3] * shown < 0.05) continue;
    const seen = ink.slice(0, 3).map((v, i) => v * ink[3] * shown + ground[i] * (1 - ink[3] * shown));
    const [a, b] = [light(seen), light(ground)].sort((p, q) => q - p), contrast = (a + 0.05) / (b + 0.05);
    const wanted = size >= 24 || (size >= 18.6 && Number(style.fontWeight) >= 700) ? 3 : 4.5;
    if (contrast < wanted - 0.1) add("contrast", holder, `${quote(words)} is hard to read: contrast ${contrast.toFixed(1)}, ${wanted} is the least`);
  }

  for (let i = 0; i < texts.length; i++) {
    for (let k = i + 1; k < texts.length; k++) {
      const hit = texts[i].lines.some((a) => texts[k].lines.some((b) => {
        const w = Math.min(a.right, b.right) - Math.max(a.left, b.left), h = Math.min(a.bottom, b.bottom) - Math.max(a.top, b.top);
        return w > 4 && h > 0.25 * Math.min(a.bottom - a.top, b.bottom - b.top);
      }));
      if (hit) add("overlap", texts[k].holder, `${quote(texts[k].words)} lies on ${quote(texts[i].words)}`);
    }
  }

  for (const img of document.images) {
    const r = img.getBoundingClientRect();
    if (!img.src.startsWith("data:") || !img.complete) continue;
    if (!img.naturalWidth) add("picture", img, "this picture cannot be read");
    else if (r.width > 8 && r.height > 8 && getComputedStyle(img).objectFit === "fill" && Math.abs(r.width / r.height / (img.naturalWidth / img.naturalHeight) - 1) > 0.03) {
      add("picture", img, `this picture is stretched: it has ${img.naturalWidth} x ${img.naturalHeight} and is shown as ${Math.round(r.width)} x ${Math.round(r.height)}`);
    }
  }
  return findings;
};
