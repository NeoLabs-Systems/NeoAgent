// Runs around the artboards of a picture or a PDF, after layout.js. The plan
// says what is wanted; what came out is left in #found.
const plan = JSON.parse(document.getElementById("plan").textContent);
const sleep = (ms) => new Promise((done) => setTimeout(done, ms));

const size = (node, width, height) => Object.assign(node.style, { width: `${width}px`, height: `${height}px` });
const place = (node, x, y) => Object.assign(node.style, { position: "absolute", left: `${x}px`, top: `${y}px` });

// Every artboard gets a box right away: a frame that is moved loads again.
const boards = plan.boards.map((board) => {
  const box = document.createElement("div"), frame = document.createElement("iframe");
  frame.setAttribute("sandbox", "allow-scripts");
  frame.src = board.page;
  size(frame, board.width, board.height);
  box.append(frame);
  document.body.append(box);
  return { ...board, box, frame, waiting: new Map() };
});

addEventListener("message", ({ source, data }) => {
  const board = boards.find((b) => b.frame.contentWindow === source);
  if (!board) return;
  if (board.follows && data.height) {
    board.height = data.height;
    size(board.frame, board.width, board.height);
  }
  board.waiting.get(data.said)?.(data);
});

const answer = (board, said) => new Promise((done) => { board.waiting.set(said, done); });
function ask(board, message, said) {
  const answered = answer(board, said);
  board.frame.contentWindow.postMessage(message, "*");
  return Promise.race([answered, sleep(1000)]);
}

// show scales an artboard into its box; x and y are the corner it starts at.
function show(board, scale, x = 0, y = 0, width = board.width, height = board.height) {
  size(board.box, width * scale, height * scale);
  board.frame.style.transform = `scale(${scale}) translate(${-x}px, ${-y}px)`;
}

// Each way returns how much of the window it used.
const ways = {
  // overview shows all artboards at once, with their file names.
  overview() {
    const [wide, high] = plan.window, label = 30, pad = 24, set = layout(boards, wide, high, 64);
    const rows = [...new Set(set.spots.map((s) => s.y))];
    const scale = Math.min((wide - 2 * pad) / set.width, (high - 2 * pad - rows.length * label) / set.height, 1);
    boards.forEach((board, i) => {
      const spot = set.spots[i], x = pad + spot.x * scale, y = pad + spot.y * scale + (rows.indexOf(spot.y) + 1) * label;
      show(board, scale);
      place(board.box, x, y);
      const name = document.createElement("p");
      name.textContent = board.file;
      place(name, x, y - 24);
      document.body.append(name);
    });
    return [set.width * scale + 2 * pad, set.height * scale + 2 * pad + rows.length * label];
  },
  // one shows one artboard or a piece of it.
  one() {
    const [board] = boards, [x, y, w, h] = plan.area ?? [0, 0, board.width, board.height];
    const scale = Math.min(plan.window[0] / w, plan.window[1] / h, plan.area ? 3 : 1);
    show(board, scale, x, y, w, h);
    return [w * scale, h * scale];
  },
  // exact shows one artboard pixel by pixel.
  exact() {
    show(boards[0], 1);
    return [boards[0].width, boards[0].height];
  },
  // pages gives every artboard a page of its size.
  pages() {
    const sizes = document.createElement("style");
    boards.forEach((board, i) => {
      sizes.textContent += `@page p${i} { size: ${board.width}px ${board.height}px; margin: 0 }\n`;
      size(board.box, board.width, board.height - 0.5); // a hair more would start another page
      board.box.style.page = `p${i}`;
    });
    document.head.append(sizes);
    return [0, 0];
  },
};

await Promise.race([Promise.all(boards.map((board) => answer(board, "ready"))), sleep(2500)]);
const missed = [];
for (const selector of plan.click ?? []) {
  const clicked = await ask(boards[0], { do: "click", selector }, "clicked");
  if (!clicked?.found) missed.push(selector);
  await sleep(500);
}
await sleep(1000);
const parts = await Promise.all(boards.map(async (board) => {
  const seen = plan.fonts && await ask(board, { do: "inspect", fonts: plan.fonts, height: board.follows ? 0 : board.height }, "inspected");
  return { height: board.height, findings: seen?.findings ?? [] };
}));
const used = ways[plan.way]();
document.getElementById("found").textContent = JSON.stringify({ used, missed, boards: parts }).replaceAll("<", "\\u003c");
