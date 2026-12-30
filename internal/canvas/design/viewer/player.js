// Player shows one artboard at a time, the way it is meant to be used: a page
// fills the window and scrolls, everything else is fitted into it. It runs in
// the canvas and in saved HTML files alike.
export class Player {
  // load(frame, board) fills a frame, outside(address) follows a link that is no
  // artboard, and moved(board) hears which one is shown; each may be missing.
  constructor(stage, boards, { load, outside, moved }) {
    Object.assign(this, { stage, boards, load, outside, moved, width: 0 });
    this.hear = this.hear.bind(this);
    this.press = this.press.bind(this);
    addEventListener("message", this.hear);
    addEventListener("keydown", this.press);
    this.sizes = new ResizeObserver(() => this.fit());
    this.sizes.observe(stage);
    this.buttons();
  }

  buttons() {
    const make = (tag, text) => Object.assign(document.createElement(tag), { textContent: text });
    const back = make("button", "‹"), next = make("button", "›");
    this.count = make("span", "");
    this.nav = make("nav", "");
    this.nav.className = "player";
    this.nav.hidden = this.boards.length < 2;
    back.type = next.type = "button";
    back.ariaLabel = "Back";
    next.ariaLabel = "Next";
    back.onclick = () => this.step(-1);
    next.onclick = () => this.step(1);
    this.nav.append(back, this.count, next);
    this.stage.append(this.nav);
  }

  get board() { return this.boards[this.at]; }

  go(at) {
    if (!this.boards[at] || at === this.at) return;
    this.at = at;
    const before = this.frame, frame = document.createElement("iframe");
    frame.setAttribute("sandbox", "allow-scripts allow-popups allow-forms");
    frame.title = this.board.name;
    frame.style.opacity = before ? 0 : 1;
    frame.addEventListener("load", () => {
      frame.style.opacity = 1;
      before?.remove();
      frame.focus();
    });
    this.frame = frame;
    this.load(frame, this.board);
    this.stage.prepend(frame);
    this.count.textContent = `${at + 1} / ${this.boards.length}`;
    this.fit();
    this.moved?.(this.board);
  }

  step(by) { this.go(this.at + by); }

  fit() {
    if (!this.frame) return;
    const { clientWidth: wide, clientHeight: all } = this.stage, { follows } = this.board;
    const beside = (wide - (this.board.width * all) / this.board.height) / 2; // room for the buttons next to the artboard
    const high = follows || this.nav.hidden || beside > this.nav.offsetWidth + 20 ? all : all - 56;
    const width = follows ? this.width || wide : this.board.width;
    const scale = follows ? Math.min(1, wide / width) : Math.min(wide / width, high / this.board.height);
    const height = follows ? high / scale : this.board.height;
    Object.assign(this.frame.style, {
      width: `${width}px`, height: `${height}px`, transform: `scale(${scale})`,
      left: `${(wide - width * scale) / 2}px`, top: `${(high - height * scale) / 2}px`,
    });
  }

  hear({ source, data }) {
    if (source !== this.frame?.contentWindow) return;
    if (data.said === "key") this.press(data);
    if (data.said !== "go") return;
    const at = this.boards.findIndex((b) => b.file === data.to.replace(/^\.\//, "").replace(/[?#].*/, ""));
    if (at >= 0) this.go(at);
    else if (/^https?:/.test(data.to)) this.outside?.(data.to);
  }

  press({ key }) {
    const by = { ArrowRight: 1, PageDown: 1, ArrowLeft: -1, PageUp: -1, Home: -this.at, End: this.boards.length - 1 - this.at }[key];
    if (by) this.step(by);
  }

  dispose() {
    removeEventListener("message", this.hear);
    removeEventListener("keydown", this.press);
    this.sizes.disconnect();
  }
}
