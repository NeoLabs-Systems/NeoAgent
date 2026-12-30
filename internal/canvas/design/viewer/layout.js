// layout puts boxes into rows, in their order, so that all of them together are
// seen as large as possible in a window of the given shape. It returns where
// each one goes and the size of the whole.
export function layout(boxes, width, height, gap, label = 0) {
  let best;
  for (let across = 1; across <= boxes.length; across++) {
    const spots = [];
    let x = 0, y = 0, wide = 0, row = 0;
    boxes.forEach((box, i) => {
      if (i && i % across === 0) { x = 0; y += row + gap; row = 0; }
      spots.push({ x, y: y + label });
      x += box.width + gap;
      wide = Math.max(wide, x - gap);
      row = Math.max(row, box.height + label);
    });
    const size = { spots, width: wide, height: y + row };
    size.scale = Math.min(width / size.width, height / size.height);
    if (!best || size.scale > best.scale) best = size;
  }
  return best;
}
