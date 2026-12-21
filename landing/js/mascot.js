/* The NeoAgent mascot: a dark tile with a 9x9 dot-matrix face. Same faces and timing as the app
   (flutter_app/lib/src/mascot/mascot_frames.dart). Every <canvas class="face" data-face="mood"> on the
   page comes alive here; data-face="look" idles and follows the pointer. home.js draws its own big
   faces with the parts in window.NeoMascot. */
(function () {
  'use strict';
  const reduced = matchMedia('(prefers-reduced-motion: reduce)').matches;
  const SCREEN_GOLD = [225, 176, 82], SCREEN_RED = [222, 138, 120]; // on the dark tile, in both schemes

  const F = (rows, hold = 400, o = {}) => ({ rows: rows.split('/'), hold, ...o });
  const EYES = '........./........./..##.##../..##.##../..##.##../........./........./........./.........';
  const X_FACE = '........./........./.#.#.#.#./..#...#../.#.#.#.#./........./....#..../...#.#.../.........';
  const CLIPS = {
    idle: [F(EYES)],
    blink: [F('........./........./........./..##.##../..##.##../........./........./........./.........', 60),
      F('........./........./........./........./..##.##../........./........./........./.........', 90),
      F('........./........./........./..##.##../..##.##../........./........./........./.........', 60)],
    listening: ['...#.#.../..#####..', '..#.#.#../..#####..', '...###.../..#####..', '....#..../..#####..', '..##.##../..#####..', '....#..../...###...']
      .map((m) => F('........./........./..##.##../..##.##../..##.##../........./' + m + '/.........', 120)),
    thinking: ['...#++...', '...+#+...', '...++#...', '...+++...']
      .map((d) => F('........./...##.##./...##.##./...##.##./........./........./' + d + '/........./.........', 280)),
    working: [F('........./........./........./........./.###.###./........./........./........./.........', 1000, { comet: true })],
    waiting: [F('........./..##.##../..##.##../..##.##../..##.##../........./........./...###.../.........', 530, { rim: 1 }),
      F('........./..##.##../..##.##../..##.##../..##.##../........./........./........./.........', 530, { rim: .35 })],
    done: [F('........./........./..#...#../.#.#.#.#./........./........./..#...#../...###.../.........')],
    blocked: [F(X_FACE, 60, { alert: true, shift: -.6, rim: .6 }), F(X_FACE, 60, { alert: true, shift: .6, rim: .6 }),
      F(X_FACE, 60, { alert: true, shift: -.4, rim: .6 }), F(X_FACE, 2200, { alert: true, rim: .6 })],
    searching: [F('........./........./.##.##.../.##.##.../.##.##.../........./........./........./.........', 900),
      F('........./........./...##.##./...##.##./...##.##./........./........./........./.........', 900),
      F('........./........./..##.##../..##.##../..##.##../........./........./...###.../.........', 1200)],
    asleep: [F('......---/.......-./......---/........./..--.--../........./........./........./.........', 1600),
      F('........./........./........./........./..--.--../........./........./........./.........', 1600)],
  };
  const LEVEL = { '#': 1, '-': .5, '+': .25 };
  const N9 = 9;
  // position on the edge of a cols x rows grid, walking clockwise from the top left
  function onRing(step, cols, rows) {
    const w = cols - 1, h = rows - 1, len = 2 * (w + h);
    let s = ((step % len) + len) % len;
    if (s <= w) return [s, 0]; s -= w;
    if (s <= h) return [w, s]; s -= h;
    if (s <= w) return [w - s, h]; s -= w;
    return [0, h - s];
  }
  class Face {
    constructor(mood) { this.mood = mood; this.t = 0; this.next = 2 + Math.random() * 2; this.blinkT = -1; this.look = [0, 0]; }
    set(mood) { if (mood !== this.mood) { this.mood = mood; this.t = 0; this.blinkT = -1; } }
    step(dt) {
      this.t += dt * 1000;
      if (this.mood !== 'idle') return;
      if (this.blinkT >= 0) { this.blinkT += dt * 1000; if (this.blinkT > 210) { this.blinkT = -1; this.next = 2.6 + Math.random() * 3.8; } }
      else if ((this.next -= dt) < 0) this.blinkT = 0;
    }
    frame() {
      const clip = this.blinkT >= 0 ? CLIPS.blink : CLIPS[this.mood];
      let t = this.blinkT >= 0 ? this.blinkT : this.t % clip.reduce((a, f) => a + f.hold, 0);
      for (const f of clip) { if (t < f.hold) return f; t -= f.hold; }
      return clip[clip.length - 1];
    }
    // the lit cells as [column, row, level, key]
    cells() {
      const f = this.frame(), out = [];
      const [lx, ly] = this.mood === 'idle' ? this.look : [0, 0];
      f.rows.forEach((row, y) => { for (let x = 0; x < N9; x++) if (LEVEL[row[x]]) out.push([x + lx + (f.shift || 0), y + ly, LEVEL[row[x]], 'f' + (y * N9 + x)]); });
      if (f.comet) {
        const head = reduced ? 4 : this.t / 45;
        for (let i = 0; i < 3; i++) { const [cx, cy] = onRing(head - i, N9, N9); out.push([cx, cy, 1 - i / 3, 'c' + i]); }
      }
      return out;
    }
  }

  // The dark tile the face lives on. Returns where its 9x9 dots sit.
  function tileGrid(x, y, size) {
    const inset = size * .06, screen = size - inset * 2;
    return { x0: x + inset + screen * 11 / 102, y0: y + inset + screen * 11 / 102, pitch: screen * 10 / 102 };
  }
  function drawTile(c, x, y, size, rim, alert) {
    const r = size * .33, inset = size * .06, screen = size - inset * 2;
    const rr = (X, Y, S, R) => { c.beginPath(); c.roundRect(X, Y, S, S, R); };
    c.fillStyle = '#070b09'; rr(x, y + size * .026, size, r); c.fill();
    const g = c.createLinearGradient(0, y, 0, y + size); g.addColorStop(0, '#243029'); g.addColorStop(1, '#0c120e');
    c.fillStyle = g; rr(x, y, size, r); c.fill();
    c.strokeStyle = 'rgba(236,239,229,.14)'; c.lineWidth = size * .011; rr(x + .5, y + .5, size - 1, r); c.stroke();
    if (rim > 0) { c.strokeStyle = `rgba(${alert ? SCREEN_RED : SCREEN_GOLD},${rim * .85})`; c.lineWidth = size * .022; rr(x + 1, y + 1, size - 2, r - 1); c.stroke(); }
    c.fillStyle = '#030504'; rr(x + inset, y + inset, screen, size * .267); c.fill();
    const t = tileGrid(x, y, size);
    c.fillStyle = '#17201a'; c.beginPath();
    for (let i = 0; i < 81; i++) { const px = t.x0 + (i % 9) * t.pitch, py = t.y0 + Math.floor(i / 9) * t.pitch; c.moveTo(px + t.pitch * .21, py); c.arc(px, py, t.pitch * .21, 0, 7); }
    c.fill();
    return t;
  }

  /* ---------- the faces on the page ---------- */
  const minis = Array.from(document.querySelectorAll('canvas.face')).map((el) => {
    const look = el.dataset.face === 'look';
    return { el, c: el.getContext('2d'), look, face: new Face(look ? 'idle' : el.dataset.face), lv: new Float32Array(81), seen: false, drawn: null };
  });
  function draw(m, dt) {
    m.face.step(dt);
    const size = m.el.width, f = m.face.frame(), want = new Float32Array(81);
    m.face.cells().forEach(([x, y, l]) => { const cx = Math.round(x), cy = Math.round(y); if (cx >= 0 && cx < 9 && cy >= 0 && cy < 9) want[cy * 9 + cx] = Math.max(want[cy * 9 + cx], l); });
    // at rest nothing changes, so nothing is drawn
    if (m.drawn === f && want.every((v, i) => Math.abs(v - m.lv[i]) < .01)) return;
    m.drawn = f;
    m.c.clearRect(0, 0, size, size);
    const s = size * .95, t = drawTile(m.c, size * .025, 0, s, f.rim || 0, f.alert);
    for (let i = 0; i < 81; i++) {
      m.lv[i] += (want[i] - m.lv[i]) * (reduced ? 1 : Math.min(1, dt * 16));
      if (m.lv[i] < .02) continue;
      m.c.fillStyle = `rgba(${f.alert ? SCREEN_RED : SCREEN_GOLD},${m.lv[i]})`;
      m.c.beginPath(); m.c.arc(t.x0 + (i % 9) * t.pitch + (f.shift || 0) * t.pitch, t.y0 + Math.floor(i / 9) * t.pitch, t.pitch * .38, 0, 7); m.c.fill();
    }
  }
  // gives a face on the page a new mood
  function setMood(el, mood) {
    const m = minis.find((q) => q.el === el);
    m.face.set(mood);
    if (reduced) draw(m, 0);
  }
  window.NeoMascot = { Face, tileGrid, drawTile, setMood, SCREEN_GOLD, SCREEN_RED };

  minis.forEach((m) => draw(m, 0));
  if (reduced) return;
  let rafId = 0;
  let last = performance.now();
  function syncLoop() {
    const active = !document.hidden && minis.some((m) => m.seen);
    if (active && !rafId) {
      last = performance.now();
      rafId = requestAnimationFrame(tick);
    } else if (!active && rafId) {
      cancelAnimationFrame(rafId);
      rafId = 0;
    }
  }
  const io = new IntersectionObserver((es) => {
    es.forEach((e) => { minis.find((m) => m.el === e.target).seen = e.isIntersecting; });
    syncLoop();
  });
  minis.forEach((m) => io.observe(m.el));
  document.addEventListener('visibilitychange', syncLoop);
  addEventListener('pointermove', (e) => {
    if (e.pointerType !== 'mouse') return;
    minis.filter((m) => m.look).forEach((m) => { const b = m.el.getBoundingClientRect(); m.face.look = [Math.sign(Math.round((e.clientX - b.left - b.width / 2) / 60)), Math.sign(Math.round((e.clientY - b.top - b.height / 2) / 90))]; });
  }, { passive: true });
  function tick(now) {
    rafId = 0;
    if (document.hidden || !minis.some((m) => m.seen)) return;
    const dt = Math.min(.04, Math.max(0, (now - last) / 1000)); last = now;
    minis.forEach((m) => { if (m.seen) draw(m, dt); });
    rafId = requestAnimationFrame(tick);
  }
  syncLoop();
})();
