/* NeoAgent landing page. One set of gold dots forms every picture: the face, the memory graph, the clock.
   Uses anime.js v4 (MIT) for tweens and text splitting. */
(function () {
  'use strict';
  if (!window.anime || !window.NeoMascot) {
    document.documentElement.classList.add('rm');
    document.querySelectorAll('[data-odo]').forEach((el) => { el.textContent = el.dataset.odo; });
    return;
  }
  const A = window.anime, E = A.eases;
  const { Face, tileGrid, drawTile, SCREEN_GOLD, SCREEN_RED } = window.NeoMascot;
  const $ = (s, r = document) => r.querySelector(s);
  const $$ = (s, r = document) => Array.from(r.querySelectorAll(s));
  const clamp = (v, a, b) => Math.min(b, Math.max(a, v));
  const lerp = (a, b, t) => a + (b - a) * t;
  // progress of p inside [a, b], optionally eased
  const seg = (p, a, b, ease) => { const t = clamp((p - a) / (b - a), 0, 1); return ease ? ease(t) : t; };
  const reduced = matchMedia('(prefers-reduced-motion: reduce)').matches;
  if (reduced) document.documentElement.classList.add('rm');

  /* ---------- colours: the canvas reads the same tokens as the CSS ---------- */
  const lightMq = matchMedia('(prefers-color-scheme: light)');
  const T = {};
  function readTheme() {
    const cs = getComputedStyle(document.documentElement);
    const rgb = (n) => cs.getPropertyValue(n).trim().split(/\s+/).map(Number);
    T.ink = rgb('--ink-rgb').join(','); T.gold = rgb('--gold-rgb');
    T.light = lightMq.matches;
  }
  readTheme();

  /* =============== THE DOTS: hundreds of them, each sprung to a place in the current picture =============== */
  const cv = $('#dots'), cx = cv.getContext('2d');
  let W = 0, H = 0;
  const dots = [];
  const pointer = { x: -9999, y: -9999, on: false };
  const wave = { t: 9 };
  function layout() {
    const dpr = Math.min(devicePixelRatio || 1, 2);
    W = innerWidth; H = innerHeight;
    cv.width = W * dpr; cv.height = H * dpr;
    cx.setTransform(dpr, 0, 0, dpr, 0, 0);
  }
  layout();
  for (let i = 0, n = W < 700 ? 700 : 1500; i < n; i++) {
    dots.push({ x: Math.random() * W, y: Math.random() * H, vx: 0, vy: 0, r: 0, a: 0, key: '', k: 60 + Math.random() * 90, wait: 0, sx: Math.random(), sy: Math.random(), z: .3 + Math.random() * .7, ph: Math.random() * 6.28 });
  }
  const GOLDEN = Math.PI * (3 - Math.sqrt(5));
  let signature = '';
  // Hand every dot to a cell. Dots stay where they are when their cell still exists, so pictures flow into each other.
  function assign(cells, group) {
    const sig = group + cells.map((c) => c.key).join();
    if (sig === signature) return;
    const jump = !signature.startsWith(group);
    signature = sig;
    if (!cells.length) { dots.forEach((d) => { d.key = ''; d.wait = jump && !reduced ? Math.random() * .3 : 0; }); return; }
    const area = cells.reduce((a, c) => a + c.r * c.r, 0);
    let left = dots.length;
    cells.forEach((c) => { c.n = Math.max(1, Math.floor(c.r * c.r / area * dots.length)); left -= c.n; });
    const big = cells.slice().sort((a, b) => b.r - a.r);
    for (let i = 0; left !== 0; i++) { const c = big[i % big.length]; if (left > 0) { c.n++; left--; } else if (c.n > 1) { c.n--; left++; } }
    const byKey = new Map(cells.map((c) => [c.key, { c, got: 0 }]));
    const free = [];
    dots.forEach((d) => { const e = byKey.get(d.key); if (e && e.got < e.c.n) d.i = e.got++; else free.push(d); });
    cells.forEach((c) => {
      const e = byKey.get(c.key);
      while (e.got < c.n && free.length) {
        const d = free.splice(Math.floor(Math.random() * free.length), 1)[0];
        d.key = c.key; d.i = e.got++;
        d.wait = jump && !reduced ? Math.random() * .35 : 0;
      }
    });
    quota = new Map(cells.map((c) => [c.key, c.n]));
  }
  let quota = new Map();

  // pictures: each returns { cells:[{x,y,r,l,key,k}], screen (0..1 tile colours), tile, grid }
  const heroFace = new Face('idle'), jobFace = new Face('idle'), ctaFace = new Face('idle');
  const heroEl = $('#hero');
  const heroTile = $('#hero-tile');
  let heroP = 0, heroT = 0, born = reduced ? 1 : 0;

  /* ---- the night sky: star trails turning round the agent, as in a long exposure ---- */
  const sky = [];
  for (let i = 0, n = W < 700 ? 210 : 460; i < n; i++) {
    sky.push({ u: Math.pow((i + Math.random()) / n, .82), a: Math.random() * 6.2832, len: .22 + Math.pow(Math.random(), 2) * 1.25, b: .25 + Math.pow(Math.random(), 1.8) * .75, w: Math.random() < .22 ? 1 : 0, gold: Math.random() < .3 ? 1 : 0 });
  }
  const jobs = [];                       // stars on their way in
  let quiet = 0, busy = 0, cheer = 0;    // seconds: since the last job, left to work, left to smile
  function throwJob(x, y) {
    const c = skyCentre(), dx = x - c.x, dy = y - c.y;
    jobs.push({ t: 0, r: Math.hypot(dx, dy), a: Math.atan2(dy, dx), dur: 1.15 + Math.random() * .25 });
    quiet = 0;
  }
  function skyCentre() {
    const b = heroTile.getBoundingClientRect();
    return { x: b.left + b.width / 2, y: b.top + b.height / 2, s: b.width };
  }
  function jobAt(j, t, inner) { const e = t * t * (1.6 - .6 * t); return [lerp(j.r, inner, e), j.a + e * 1.9]; }
  function drawSky(dt) {
    const alpha = 1 - seg(heroP, .16, .52);
    if (alpha <= 0) return;
    const c = skyCentre(), far = Math.hypot(Math.max(c.x, W - c.x), Math.max(c.y, H - c.y)) + 20, near = c.s * .78;
    born = Math.min(1, born + dt / 3.4); wave.t += dt;
    const open = E.outCubic(born), spin = heroT * .045 + heroP * heroP * 7, zoom = 1 + heroP * .9, stretch = open * (1 + heroP * 2.2);
    const halo = cx.createRadialGradient(c.x, c.y, c.s * .3, c.x, c.y, c.s * 1.7), warm = (T.light ? .14 : .085) + (busy > 0 ? .05 : 0);
    halo.addColorStop(0, `rgba(${T.gold},${warm * alpha * open})`); halo.addColorStop(1, `rgba(${T.gold},0)`);
    cx.fillStyle = halo; cx.fillRect(0, 0, W, H);
    // each trail is four arcs, faint at the tail; strokes of one look are drawn together
    const strokes = new Map();
    for (const s of sky) {
      const r = lerp(near, far, s.u) * zoom;
      if (r > far * 1.02) continue;
      const lift = wave.t < 2 ? Math.exp(-Math.pow((r - near - wave.t * 620) / 90, 2)) * (1 - wave.t / 2) : 0;
      const head = s.a + spin, len = Math.max(.004, s.len * stretch), b = Math.min(1, s.b + lift * .9);
      for (let k = 0; k < 4; k++) {
        const q = Math.round(b * (k + 1) / 4 * 10); if (!q) continue;
        const key = (s.gold || lift > .25 ? 'g' : 'i') + s.w + q;
        if (!strokes.has(key)) strokes.set(key, new Path2D());
        const a0 = head - len * (1 - k / 4), path = strokes.get(key);
        path.moveTo(c.x + Math.cos(a0) * r, c.y + Math.sin(a0) * r); path.arc(c.x, c.y, r, a0, head - len * (1 - (k + 1) / 4) + .002);
      }
    }
    strokes.forEach((path, key) => {
      cx.strokeStyle = `rgba(${key[0] === 'g' ? T.gold : T.ink},${+key.slice(2) / 10 * alpha * (T.light ? .62 : .72)})`;
      cx.lineWidth = key[1] === '1' ? 1.9 : 1; cx.stroke(path);
    });
    // calm the sky behind the headline
    const hx = W < 900 ? W * .3 : W * .17, hy = H * .86, hr = W < 900 ? W * .95 : Math.max(W * .36, 420);
    cx.save(); cx.globalCompositeOperation = 'destination-out'; cx.translate(hx, hy); cx.scale(1, .62);
    const calm = cx.createRadialGradient(0, 0, 0, 0, 0, hr); calm.addColorStop(0, 'rgba(0,0,0,.94)'); calm.addColorStop(.5, 'rgba(0,0,0,.8)'); calm.addColorStop(1, 'rgba(0,0,0,0)');
    cx.fillStyle = calm; cx.fillRect(-hr, -hr, hr * 2, hr * 2); cx.restore();
    cx.save(); cx.globalCompositeOperation = 'destination-out'; // and behind the navigation
    const top = cx.createLinearGradient(0, 0, 0, 120); top.addColorStop(0, 'rgba(0,0,0,.92)'); top.addColorStop(.55, 'rgba(0,0,0,.8)'); top.addColorStop(1, 'rgba(0,0,0,0)');
    cx.fillStyle = top; cx.fillRect(0, 0, W, 120); cx.restore();
    // jobs falling in
    for (let i = jobs.length - 1; i >= 0; i--) {
      const j = jobs[i]; j.t += dt / j.dur;
      const t = Math.min(1, j.t), inner = c.s * .3;
      cx.lineCap = 'round';
      for (let k = 0; k < 26; k++) {
        const t1 = t - k * .011, t0 = t1 - .011; if (t0 < 0) break;
        const [r1, a1] = jobAt(j, t1, inner), [r0, a0] = jobAt(j, t0, inner), f = 1 - k / 26;
        cx.strokeStyle = `rgba(${T.gold},${f * f * alpha})`; cx.lineWidth = .8 + f * 3.4;
        cx.beginPath(); cx.moveTo(c.x + Math.cos(a0) * r0, c.y + Math.sin(a0) * r0); cx.lineTo(c.x + Math.cos(a1) * r1, c.y + Math.sin(a1) * r1); cx.stroke();
      }
      cx.lineCap = 'butt';
      const [r, a] = jobAt(j, t, inner), gx = c.x + Math.cos(a) * r, gy = c.y + Math.sin(a) * r;
      cx.globalAlpha = .8 * alpha; cx.drawImage(glowOf(T.gold), gx - 26, gy - 26, 52, 52); cx.globalAlpha = 1;
      if (j.t >= 1) { jobs.splice(i, 1); busy = 2.2; cheer = 0; }
    }
  }
  function pictureHero(dt) {
    heroT += dt; quiet += dt;
    if (busy > 0 && (busy -= dt) <= 0) { cheer = 1.9; wave.t = 0; }  // finished: a ring of light runs out through the sky
    else if (cheer > 0) cheer -= dt;
    if (!reduced && born > .75 && !jobs.length && busy <= 0 && cheer <= 0 && quiet > 4.6) { const a = Math.random() * 6.2832, c = skyCentre(), r = Math.min(W, H) * .62; throwJob(c.x + Math.cos(a) * r, c.y + Math.sin(a) * r); }
    heroFace.set(busy > 0 ? 'working' : cheer > 0 ? 'done' : 'idle');
    const c = skyCentre(), reach = c.s * .55;
    const eye = jobs.length ? jobAt(jobs[0], Math.min(1, jobs[0].t), 0) : null; // it watches a job come in, else the cursor
    const ex = eye ? Math.cos(eye[1]) * eye[0] : pointer.on ? pointer.x - c.x : Math.sin(heroT * .6) * reach * 1.1, ey = eye ? Math.sin(eye[1]) * eye[0] : pointer.on ? pointer.y - c.y : 0;
    heroFace.look = [clamp(Math.round(ex / reach), -2, 2), clamp(Math.round(ey / (reach * 1.3)), -1, 1)];
    return pictureTile(heroTile, heroFace, dt, 'hero');
  }
  function pictureTile(el, face, dt, group) {
    const b = el.getBoundingClientRect(), t = tileGrid(b.left, b.top, b.width);
    face.step(dt);
    const f = face.frame();
    return {
      group, screen: 1, alert: f.alert, tile: { x: b.left, y: b.top, size: b.width, rim: f.rim || 0, alert: f.alert },
      cells: face.cells().map(([x, y, l, key]) => ({ x: t.x0 + x * t.pitch, y: t.y0 + y * t.pitch, r: t.pitch * .4, l, key, k: 500 })),
    };
  }

  /* ---- memory graph: positions in the stage, 0..1 ---- */
  const NODES = [
    { id: 'you', x: .5, y: .46, r: 30, t: 0, big: 'You' },
    { id: 'ins', x: .2, y: .22, r: 19, t: .06, up: true, small: 'Insurance', big: 'Norda' },
    { id: 'den', x: .74, y: .2, r: 17, t: .12, up: true, small: 'Dentist', big: 'Dr. Lindner' },
    { id: 'mia', x: .88, y: .52, r: 21, t: .18, up: true, small: 'Sister', big: 'Mia' },
    { id: 'day', x: .72, y: .84, r: 15, t: .24, small: 'Her birthday', big: '4 March', from: 'mia' },
    { id: 'lng', x: .2, y: .78, r: 17, t: .3, small: 'Likes', big: 'Short answers' },
    { id: 'new', x: .12, y: .46, r: 23, t: .5, small: 'Insurance', big: 'Vela' },
  ];
  const graphEl = $('#graph');
  NODES.forEach((n) => {
    const s = document.createElement('span');
    if (n.small) { const k = document.createElement('small'); k.textContent = n.small; s.append(k); }
    const b = document.createElement('b'); b.textContent = n.big; s.append(b);
    graphEl.append(s); n.el = s;
  });
  let memP = 0;
  function pictureMemory() {
    const b = graphEl.getBoundingClientRect(), sc = W < 900 ? .66 : 1;
    const pos = {}, cells = [];
    const changed = seg(memP, .5, .62, E.inOutCubic);
    NODES.forEach((n) => {
      let { x, y } = n;
      if (n.id === 'ins') { x = lerp(x, .34, changed); y = lerp(y, .12, changed); }
      const wob = reduced ? 0 : 5;
      pos[n.id] = [b.left + x * b.width + Math.sin(clock * .7 + n.x * 9) * wob, b.top + y * b.height + Math.cos(clock * .6 + n.y * 9) * wob];
    });
    NODES.forEach((n) => {
      const on = seg(memP, n.t, n.t + .1, E.outCubic), old = n.id === 'ins' ? changed : 0;
      n.el.style.opacity = on * (1 - old * .35);
      n.el.style.left = (pos[n.id][0] - b.left) + 'px'; n.el.style.top = (pos[n.id][1] - b.top + (n.up ? -n.r * sc - 48 : n.r * sc + 9)) + 'px';
      n.el.classList.toggle('old', old > .5);
      if (on <= 0) return;
      cells.push({ x: pos[n.id][0], y: pos[n.id][1], r: n.r * sc * lerp(1, .6, old), l: lerp(1, .35, old), key: 'g' + n.id });
      if (n.id === 'you') return;
      const [ax, ay] = pos[n.from || 'you'], [bx, by] = pos[n.id], len = Math.hypot(bx - ax, by - ay);
      const m = NODES.find((q) => q.id === (n.from || 'you')), r0 = m.r * sc + 12, r1 = n.r * sc + 12, count = Math.floor((len - r0 - r1) / 13);
      for (let i = 0; i <= count * on; i++) { const t = (r0 + i * 13) / len; cells.push({ x: lerp(ax, bx, t), y: lerp(ay, by, t), r: 2, l: lerp(.7, .2, old), key: 'l' + n.id + i }); }
    });
    return { group: 'mem', cells };
  }

  /* ---- night clock: a 5x7 dot font ---- */
  const FONT = ['01110 10001 10011 10101 11001 10001 01110', '00100 01100 00100 00100 00100 00100 01110', '01110 10001 00001 00010 00100 01000 11111', '11111 00010 00100 00010 00001 10001 01110', '00010 00110 01010 10010 11111 00010 00010', '11111 10000 11110 00001 00001 10001 01110', '00110 01000 10000 11110 10001 10001 01110', '11111 00001 00010 00100 01000 01000 01000', '01110 10001 10001 01110 10001 10001 01110', '01110 10001 10001 01111 00001 00010 01100'].map((g) => g.split(' '));
  const clockEl = $('#clock');
  const STOPS = [23 * 60 + 10, 26 * 60 + 14, 29 * 60 + 40, 31 * 60];
  let nightP = 0;
  function nightMinutes() {
    const p = nightP;
    if (p < .12) return STOPS[0];
    if (p < .3) return lerp(STOPS[0], STOPS[1], seg(p, .12, .3, E.inOutQuad));
    if (p < .42) return STOPS[1];
    if (p < .58) return lerp(STOPS[1], STOPS[2], seg(p, .42, .58, E.inOutQuad));
    if (p < .7) return STOPS[2];
    return lerp(STOPS[2], STOPS[3], seg(p, .7, .84, E.inOutQuad));
  }
  function pictureClock() {
    const b = clockEl.getBoundingClientRect();
    const P = Math.min(b.width / 25, b.height / 7), x0 = b.left + P / 2, y0 = b.top + (b.height - P * 7) / 2 + P / 2;
    const m = Math.floor(nightMinutes()) % 1440;
    const text = String(Math.floor(m / 60)).padStart(2, '0') + String(m % 60).padStart(2, '0');
    const cells = [];
    [0, 6, 14, 20].forEach((col, d) => FONT[+text[d]].forEach((row, y) => { for (let x = 0; x < 5; x++) if (row[x] === '1') cells.push({ x: x0 + (col + x) * P, y: y0 + y * P, r: P * .4, l: 1, key: 'n' + d + y + x }); }));
    [2, 4].forEach((y) => cells.push({ x: x0 + 12 * P, y: y0 + y * P, r: P * .4, l: reduced || clock % 1.2 < .75 ? 1 : .3, key: 'nc' + y }));
    return { group: 'night', cells, matrix: { x0, y0, P } };
  }

  /* ---- which picture is up ---- */
  const tops = { job: $('#job'), mem: $('#memory'), night: $('#night'), cta: $('#cta') };
  const jobTile = $('#job-tile'), ctaTile = $('#cta-tile');
  function holds(el, lead, tail) { const r = el.getBoundingClientRect(); return r.top < H * lead && r.bottom > H * tail; }
  function picture(dt) {
    if (heroP < .5 && heroEl.getBoundingClientRect().bottom > H * .4) return pictureHero(dt);
    if (holds(tops.job, .55, .5)) return pictureTile(jobTile, jobFace, dt, 'job');
    if (holds(tops.mem, .55, .6)) return pictureMemory();
    if (holds(tops.night, .55, .6)) return pictureClock();
    if (holds(tops.cta, .75, 0)) { ctaFace.set(reduced || ctaSeen > 1.1 ? 'done' : 'idle'); ctaSeen += dt; return pictureTile(ctaTile, ctaFace, dt, 'cta'); }
    ctaSeen = 0;
    return { group: 'stars', cells: [] };
  }
  let ctaSeen = 0, clock = 0, screenMix = 0, tileA = 0, alertMix = 0, lastTile = null, matrixA = 0, lastMatrix = null;

  const dot = (x, y, r) => { cx.moveTo(x + r, y); cx.arc(x, y, r, 0, 6.2832); };
  let glowImg = null, glowKey = '';
  function glowOf(col) {
    const key = col.map((v) => v >> 3).join();
    if (key === glowKey) return glowImg;
    glowKey = key; glowImg = document.createElement('canvas'); glowImg.width = glowImg.height = 48;
    const g = glowImg.getContext('2d'), f = g.createRadialGradient(24, 24, 0, 24, 24, 24);
    f.addColorStop(0, `rgba(${col},1)`); f.addColorStop(.4, `rgba(${col},.35)`); f.addColorStop(1, `rgba(${col},0)`);
    g.fillStyle = f; g.fillRect(0, 0, 48, 48);
    return glowImg;
  }
  function drawDots(dt) {
    clock += dt;
    const pic = picture(dt);
    // scenes keep their names and labels in step even while another picture is up
    if (pic.group !== 'mem') NODES.forEach((n) => { if (n.el.style.opacity !== '0') n.el.style.opacity = 0; });
    assign(pic.cells, pic.group);
    const cell = new Map(pic.cells.map((c) => [c.key, c]));
    const ease = (v, to, sp) => (reduced ? to : v + (to - v) * Math.min(1, dt * sp));
    screenMix = ease(screenMix, pic.screen || 0, 6); alertMix = ease(alertMix, pic.alert ? 1 : 0, 14);
    cx.clearRect(0, 0, W, H);

    if (pic.group === 'hero' || heroP < .52) drawSky(dt);
    // unlit dots of the clock
    if (pic.matrix) lastMatrix = pic.matrix;
    matrixA = ease(matrixA, pic.matrix ? 1 : 0, 5);
    if (matrixA > .02 && pic.matrix) {
      cx.fillStyle = `rgba(${T.ink},${(T.light ? .13 : .09) * matrixA})`; cx.beginPath();
      for (let y = 0; y < 7; y++) for (let x = 0; x < 25; x++) dot(lastMatrix.x0 + x * lastMatrix.P, lastMatrix.y0 + y * lastMatrix.P, lastMatrix.P * .12);
      cx.fill();
    }
    // the dark tile under the face
    if (pic.tile) lastTile = { ...pic.tile, el: pic.group === 'hero' ? heroTile : pic.group === 'job' ? jobTile : ctaTile };
    tileA = ease(tileA, pic.tile ? 1 : 0, 7);
    if (lastTile && tileA > .02) {
      const b = lastTile.el.getBoundingClientRect(), s = b.width * lerp(.8, 1, tileA), o = (b.width - s) / 2;
      cx.globalAlpha = tileA; drawTile(cx, b.left + o, b.top + o, s, lastTile.rim, lastTile.alert); cx.globalAlpha = 1;
    }

    const col = [0, 1, 2].map((i) => Math.round(lerp(lerp(T.gold[i], SCREEN_GOLD[i], screenMix), SCREEN_RED[i], alertMix)));
    const glow = !T.light || pic.tile;
    const buckets = new Map();
    for (const d of dots) {
      const c = cell.get(d.key);
      let tx, ty, tr, ta, k = d.k;
      if (c) {
        const n = quota.get(d.key) || 1, rad = n === 1 ? 0 : c.r * Math.sqrt((d.i + .5) / n), an = d.i * GOLDEN;
        tx = c.x + Math.cos(an) * rad; ty = c.y + Math.sin(an) * rad;
        tr = n === 1 ? c.r : Math.max(.7, c.r / Math.sqrt(n) * .74); ta = c.l; k = c.k || k;
      } else {
        // between pictures the dots drift like stars, with depth
        ty = (((d.sy * H * 1.2 - scrollY * d.z * .25 + Math.cos(clock * .2 + d.ph) * 14) % (H * 1.2)) + H * 1.2) % (H * 1.2) - H * .1;
        tx = d.sx * W + Math.sin(clock * .25 + d.ph) * 18; tr = .5 + d.z * 1.1; ta = .1 + d.z * .28;
        if (Math.abs(ty - d.y) > H * .9) { d.y = ty; d.vy = 0; }
        k = 26 * d.z + 8;
      }
      if (reduced) { d.x = tx; d.y = ty; d.r = tr; d.a = ta; }
      else {
        if (d.wait > 0) { d.wait -= dt; tx = d.x; ty = d.y; }
        const dx = tx - d.x, dy = ty - d.y, damp = 2 * Math.sqrt(k) * .82, swirl = c && !c.k ? .22 * k : 0;
        d.vx += (dx * k - dy * swirl * .3 - d.vx * damp) * dt; d.vy += (dy * k + dx * swirl * .3 - d.vy * damp) * dt;
        if (pic.group === 'hero' && pointer.on) {
          const mx = d.x - pointer.x, my = d.y - pointer.y, m = Math.hypot(mx, my) || 1;
          if (m < 44) { const f = Math.pow(1 - m / 44, 2) * 5200 * dt; d.vx += mx / m * f; d.vy += my / m * f; }
        }
        d.x += d.vx * dt; d.y += d.vy * dt;
        d.r += (tr - d.r) * Math.min(1, dt * 9); d.a += (ta - d.a) * Math.min(1, dt * 14);
      }
      if (d.x < -50 || d.x > W + 50 || d.y < -50 || d.y > H + 50) continue;
      const q = Math.round(d.a * 20);
      if (!q) continue;
      if (!buckets.has(q)) buckets.set(q, new Path2D());
      const p = buckets.get(q); p.moveTo(d.x + d.r, d.y); p.arc(d.x, d.y, d.r, 0, 6.2832);
    }
    // the glow is a small soft picture under each dot; crowded cells share it so they stay crisp
    if (glow) {
      const R = pic.tile ? Math.max(7, pic.tile.size * .045) : 9, img = glowOf(col);
      for (const d of dots) if (d.key && d.a > .03) { cx.globalAlpha = Math.min(1, d.a) * Math.min(.14, 3.2 / (quota.get(d.key) || 1)); cx.drawImage(img, d.x - R, d.y - R, R * 2, R * 2); }
      cx.globalAlpha = 1;
    }
    buckets.forEach((p, q) => { cx.fillStyle = `rgba(${col},${q / 20})`; cx.fill(p); });
  }

  // a click hands it a job: a star falls from there into the face
  $('.hero-pin').addEventListener('pointerdown', (e) => { if (!reduced && !e.target.closest('a') && jobs.length < 6) throwJob(e.clientX, e.clientY); });
  addEventListener('pointermove', (e) => {
    if (e.pointerType !== 'mouse') return;
    pointer.x = e.clientX; pointer.y = e.clientY; pointer.on = true;
  }, { passive: true });
  document.addEventListener('pointerleave', () => { pointer.x = pointer.y = -9999; pointer.on = false; });

  /* =============== SCROLL SCENES =============== */
  function progressOf(el) {
    const r = el.getBoundingClientRect(), total = r.height - innerHeight;
    return total > 0 ? clamp(-r.top / total, 0, 1) : 1;
  }
  const scenes = $$('[data-scene]').map((el) => ({ el, name: el.dataset.scene, cur: 0, last: -1, caps: $$('.caps li', el), bar: $('[data-bar]', el) }));
  function caps(s, p, cuts) {
    let idx = 0; cuts.forEach((c, i) => { if (p >= c) idx = i + 1; });
    s.caps.forEach((li, i) => li.classList.toggle('on', i === idx));
    if (s.bar) s.bar.style.transform = 'scaleX(' + p + ')';
  }

  /* ---- the statement: words light up as you scroll ---- */
  const sayEl = $('#say'), sayActions = $('#say-actions'), introEl = $('#intro'), sayWords = [];
  (function wrap(node) {
    Array.from(node.childNodes).forEach((n) => {
      if (n.nodeType !== 3) { wrap(n); return; }
      const f = document.createDocumentFragment();
      n.textContent.split(/(\s+)/).forEach((t) => {
        if (!t.trim()) { f.append(t); return; }
        const w = document.createElement('span'); w.textContent = t; sayWords.push(w); f.append(w);
      });
      n.replaceWith(f);
    });
  })(sayEl);
  function renderSay(p) {
    sayWords.forEach((w, i) => { const a = .12 + i / sayWords.length * .5; w.style.opacity = lerp(.14, 1, seg(p, a, a + .06)); });
    const b = seg(p, .64, .74, E.outCubic);
    sayActions.style.opacity = b; sayActions.style.transform = `translateY(${lerp(16, 0, b)}px)`; sayActions.style.visibility = b > 0 ? 'visible' : 'hidden';
  }
  function introProgress() {
    const r = introEl.getBoundingClientRect(), lead = innerHeight * .6;
    return clamp((lead - r.top) / (r.height - innerHeight + lead), 0, 1);
  }
  if (!reduced) $('#down').addEventListener('click', (e) => { e.preventDefault(); scrollTo({ top: introEl.offsetTop + innerHeight * .65, behavior: 'smooth' }); });

  /* ---- one job ---- */
  const ORDER = 'Find a dentist who takes my insurance, and book it.';
  const win = $('#j-win'), ask = $('#j-ask'), cur = $('#j-cur'), itEl = $('#j-it'), slot = $('#j-slot'), fills = $$('[data-fill]');
  const yes = $('#j-yes'), no = $('#j-no');
  let answer = ''; // what the visitor pressed: '', 'yes' or 'no'
  const point = (el, fx = .5, fy = .6) => { let x = el.offsetWidth * fx, y = el.offsetHeight * fy; for (let n = el; n && n !== win; n = n.offsetParent) { x += n.offsetLeft; y += n.offsetTop; } return [x, y]; };
  function renderJob(p, s) {
    if (p < .5) answer = '';
    const allowed = answer === 'yes' || (answer === '' && p > .74), denied = answer === 'no';
    caps(s, p, [.14, .28, .56, .78]);
    const y = seg(p, 0, .03, E.outCubic);
    $('#j-you').style.opacity = y; $('#j-you').style.transform = `translateY(${lerp(14, 0, y)}px)`;
    $('#j-type').textContent = ORDER.slice(0, Math.round(seg(p, .01, .11) * ORDER.length));
    // its browser: fields fill, a slot gets picked
    const w = seg(p, .26, .34, E.outExpo);
    win.style.opacity = lerp(0, 1, w); win.style.transform = `translateY(${lerp(70, 0, w)}px) scale(${lerp(.95, 1, w)})`;
    fills.forEach((el, i) => {
      const a = .35 + i * .04, t = seg(p, a, a + .035), txt = el.dataset.fill;
      el.textContent = txt.slice(0, Math.round(t * txt.length)); el.classList.toggle('on', t > 0 && t < 1);
    });
    const pts = [[win.offsetWidth * .9, win.offsetHeight * .95], point(fills[0]), point(fills[1]), point(fills[2]), point(slot)];
    const at = [.31, .35, .39, .43, .52];
    let i = 0; while (i < 3 && p > at[i + 1]) i++;
    const t = seg(p, lerp(at[i], at[i + 1], .45), at[i + 1], E.inOutCubic);
    const press = p > .52 && p < .535 ? .8 : 1;
    cur.style.transform = `translate(${lerp(pts[i][0], pts[i + 1][0], t)}px,${lerp(pts[i][1], pts[i + 1][1], t)}px) scale(${press})`;
    slot.classList.toggle('picked', p > .525);
    // the question
    const open = seg(p, .56, .62, E.outBack(1.4)), shut = answer ? 1 : seg(p, .77, .8);
    const o = clamp(open, 0, 1) * (1 - shut);
    ask.style.opacity = o; ask.style.visibility = o > .02 ? 'visible' : 'hidden';
    ask.style.transform = `translateY(${lerp(40, 0, open) + shut * 20}px) scale(${lerp(.92, 1, open)})`;
    yes.classList.toggle('hit', p > .74 && !answer);
    const say = p < .13 ? '' : p < .28 ? 'You\'re with Norda. I\'ll look for a practice that takes it.'
      : p < .56 ? 'Praxis am Park does, and Tuesday still has a slot.'
        : denied ? 'Okay, I stopped. Nothing was booked.'
          : p < .78 && !allowed ? 'I need your login to book it.' : 'Booked: Tuesday, 10:20, with Dr. Lindner. It\'s in your calendar.';
    if (itEl.textContent !== say) { itEl.textContent = say; if (!reduced && say) A.animate(itEl, { opacity: [0, 1], y: [10, 0], duration: 600, ease: 'outExpo' }); }
    jobFace.set(p < .12 ? 'idle' : p < .28 ? 'thinking' : p < .56 ? 'working' : denied ? 'blocked' : p < .78 && !allowed ? 'waiting' : 'done');
  }
  const jobScene = scenes.find((s) => s.name === 'job');
  [[yes, 'yes'], [no, 'no']].forEach(([b, v]) => b.addEventListener('click', () => { answer = v; renderJob(jobScene.cur, jobScene); }));

  const hourEls = $$('.hours li');
  const renders = {
    say: renderSay, job: renderJob,
    mem: (p, s) => { memP = p; caps(s, p, [.48, .76]); },
    night: (p) => { nightP = p; const i = p < .28 ? 0 : p < .56 ? 1 : p < .82 ? 2 : 3; hourEls.forEach((li, k) => li.classList.toggle('on', k === i)); },
  };

  const heroUI = $('#hero-ui');
  function renderHero() {
    if (!reduced) heroP += (progressOf(heroEl) - heroP) * .14; // without motion the hero is one screen tall and simply scrolls away
    const u = seg(heroP, 0, .4);
    heroUI.style.opacity = 1 - u; heroUI.style.transform = `translateY(${-u * 120}px)`; heroUI.style.filter = u > 0 ? `blur(${u * 8}px)` : 'none';
    heroTile.style.transform = `scale(${1 - seg(heroP, 0, .5) * .35})`;
  }

  /* ---- setup track ---- */
  const track = $('#track'), trk = $('#trk'), sli = $$('.slist li');
  function renderTrack() {
    const r = track.getBoundingClientRect(), p = clamp((innerHeight * .75 - r.top) / (r.height + innerHeight * .2), 0, 1);
    trk.style.strokeDashoffset = 1000 - p * 1000;
    sli.forEach((li, i) => li.classList.toggle('on', p >= i * .4 + .02));
  }

  /* ---- marquee: drifts, speeds up and leans with scroll velocity ---- */
  const mqRows = $$('[data-mq]').map((el) => ({ el, dir: +el.dataset.mq, x: 0 }));
  let lastY = scrollY, vel = 0;
  function renderMarquee(dt) {
    vel += (scrollY - lastY - vel) * .1; lastY = scrollY;
    mqRows.forEach((r) => {
      const half = r.el.scrollWidth / 2;
      r.x -= r.dir * (40 + Math.abs(vel) * 18) * dt;
      if (r.x < -half) r.x += half; if (r.x > 0) r.x -= half;
      r.el.style.transform = `translate3d(${r.x}px,0,0) skewX(${clamp(-vel * .4, -12, 12)}deg)`;
    });
  }

  /* ---- numbers roll in ---- */
  function odometers() {
    $$('[data-odo]').forEach((el) => {
      const txt = el.dataset.odo, cols = []; el.setAttribute('aria-label', txt); el.textContent = '';
      for (const ch of txt) {
        const col = document.createElement('span'); col.className = 'col'; col.setAttribute('aria-hidden', 'true');
        const add = (v) => { const s = document.createElement('span'); s.textContent = v; col.append(s); };
        if (/\d/.test(ch)) { for (let k = 0; k < 30; k++) add(k % 10); col.dataset.to = 20 + +ch; cols.push(col); } else add(ch);
        el.append(col);
      }
      new IntersectionObserver((es, o) => {
        if (!es[0].isIntersecting) return; o.disconnect();
        cols.forEach((c, i) => A.animate(c, { y: ['0em', `-${c.dataset.to}em`], duration: 2200 + i * 250, ease: 'outExpo', delay: i * 90 }));
      }, { threshold: .6 }).observe(el);
    });
  }

  /* ---- headings rise in, letter by letter ---- */
  function headingReveals() {
    $$('main h2').forEach((h) => {
      h.setAttribute('aria-label', h.innerText.replace(/\s+/g, ' ').trim());
      const sp = A.splitText(h, { chars: { wrap: 'clip' } });
      A.utils.set(sp.chars, { y: '110%' });
      new IntersectionObserver((es, o) => {
        if (!es[0].isIntersecting) return; o.disconnect();
        A.animate(sp.chars, { y: ['110%', '0%'], duration: 1100, delay: A.stagger(14), ease: 'outExpo' })
          .then(() => sp.chars.forEach((c) => { c.parentElement.style.overflow = 'visible'; }));
      }, { threshold: .4 }).observe(h);
    });
  }

  function magnets() {
    if (!matchMedia('(hover: hover) and (pointer: fine)').matches) return;
    $$('.mag').forEach((b) => {
      b.addEventListener('pointermove', (e) => { const r = b.getBoundingClientRect(); b.style.transform = `translate(${(e.clientX - r.left - r.width / 2) * .25}px,${(e.clientY - r.top - r.height / 2) * .35}px)`; });
      b.addEventListener('pointerleave', () => { b.style.transform = ''; });
    });
  }

  /* ---- small looping pictures, played only while visible ---- */
  function whenVisible(el, anim) {
    anim.pause();
    new IntersectionObserver((es) => { es[0].isIntersecting ? anim.play() : anim.pause(); }, { threshold: .3 }).observe(el);
  }
  const rules = $$('.rule b');
  rules.forEach((b) => { b.dataset.v = b.textContent; });
  function vignettes() {
    const ring = A.createTimeline({ loop: true });
    ring.add('#viz-ring i', { scale: [1, 2.6], opacity: [.8, 0], duration: 1900, delay: A.stagger(420), ease: 'outCubic' }, 0)
      .add('#viz-ring canvas', { rotate: [0, -7, 7, -6, 6, -3, 0], duration: 700, ease: 'inOutSine' }, 0);
    whenVisible($('#viz-ring'), ring);

    const path = $('#t-path'), again = $('#t-again'), td = $('#t-dot'), len = path.getTotalLength(), boxes = $$('.t-box rect');
    [path, again].forEach((l) => { l.style.strokeDasharray = len; l.style.strokeDashoffset = len; });
    const run = { v: 0 }, hits = [0, .5, 1];
    const draw = (line) => () => {
      const pt = path.getPointAtLength(run.v * len);
      line.style.strokeDashoffset = len * (1 - run.v); td.setAttribute('cx', pt.x); td.setAttribute('cy', pt.y);
      td.style.fill = line === path ? 'var(--ink)' : 'var(--gold)';
      boxes.forEach((b, i) => { b.style.stroke = line === again && run.v >= hits[i] - .04 ? 'var(--gold)' : ''; });
    };
    const teach = A.createTimeline({ loop: true, loopDelay: 1000 });
    teach.call(() => { again.style.strokeDashoffset = len; }, 0)
      .add(run, { v: [0, 1], duration: 2600, ease: 'inOutSine', onUpdate: draw(path) }, 0)
      .add(run, { v: [0, 1], duration: 1300, ease: 'inOutQuart', onUpdate: draw(again) }, 3200);
    whenVisible($('#viz-teach'), teach);

    const NEXT = { 'Allow': 'Ask me', 'Ask me': 'Block', 'Block': 'Allow' };
    const rt = A.createTimeline({ loop: true });
    [1, 3, 0, 2].forEach((i, k) => rt.call(() => {
      const b = rules[i];
      A.animate(b, { opacity: [1, 0], y: [0, -8], duration: 180, ease: 'inQuad' }).then(() => { b.textContent = b.dataset.v = NEXT[b.dataset.v]; A.animate(b, { opacity: [0, 1], y: [8, 0], duration: 400, ease: 'outExpo' }); });
    }, 900 + k * 1500));
    rt.add({}, { duration: 1 }, 6500);
    whenVisible($('#viz-rules'), rt);

    const modes = $$('#modes span'), pill = $('#modes .pill'), mt = A.createTimeline({ loop: true });
    modes.forEach((m, i) => mt.call(() => {
      A.animate(pill, { x: m.offsetLeft - 4, width: m.offsetWidth, duration: 700, ease: 'outElastic(1, .7)' });
      modes.forEach((el) => el.classList.toggle('on', el === m));
    }, i * 1500));
    mt.add({}, { duration: 1 }, modes.length * 1500);
    whenVisible($('#modes'), mt);
  }

  const copyBtn = $('#copy');
  copyBtn.addEventListener('click', async () => {
    try { await navigator.clipboard.writeText($('#cmd').textContent); copyBtn.textContent = 'Copied'; }
    catch (e) { getSelection().selectAllChildren($('#cmd')); copyBtn.textContent = 'Selected'; }
    setTimeout(() => { copyBtn.textContent = 'Copy'; }, 1800);
  });

  function intro() {
    const split = A.splitText('#h1', { chars: { wrap: 'clip' } });
    A.createTimeline({ defaults: { ease: 'outExpo' } })
      .add(split.chars, { y: ['115%', '0%'], rotate: [6, 0], duration: 1200, delay: A.stagger(28) }, 700)
      .add('.intro-fade', { opacity: [0, 1], y: [18, 0], duration: 1100 }, 1300)
      .call(() => split.chars.forEach((c) => { c.parentElement.style.overflow = 'visible'; }), 2600);
  }

  /* =============== MAIN LOOP =============== */
  let lastT = performance.now();
  let rafId = 0;
  function frame(now) {
    rafId = 0;
    if (document.hidden) return;
    const dt = clamp((now - lastT) / 1000, 0, .04); lastT = now; // the first frame can carry a time from before this script ran
    renderHero();
    scenes.forEach((s) => {
      const tgt = s.name === 'say' ? introProgress() : progressOf(s.el);
      s.cur += (tgt - s.cur) * .14;
      if (Math.abs(tgt - s.cur) < .0005) s.cur = tgt;
      if (s.cur !== s.last) { renders[s.name](s.cur, s); s.last = s.cur; }
    });
    drawDots(dt);
    renderMarquee(dt); renderTrack();
    rafId = requestAnimationFrame(frame);
  }
  function syncFrame() {
    if (!document.hidden && !rafId) {
      lastT = performance.now();
      rafId = requestAnimationFrame(frame);
    } else if (document.hidden && rafId) {
      cancelAnimationFrame(rafId);
      rafId = 0;
    }
  }

  /* =============== BOOT =============== */
  addEventListener('resize', layout);
  lightMq.addEventListener('change', readTheme);
  if (reduced) {
    // every scene in its finished state; the dots are placed again on scroll, without moving
    scenes.forEach((s) => renders[s.name](1, s));
    trk.style.strokeDashoffset = 0; sli.forEach((li) => li.classList.add('on'));
    $$('[data-odo]').forEach((el) => { el.textContent = el.dataset.odo; });
    $('#modes span').classList.add('on'); $('#modes .pill').style.width = $('#modes span').offsetWidth + 'px';
    const still = () => { renderHero(); drawDots(0); };
    still();
    addEventListener('scroll', still, { passive: true }); addEventListener('resize', still); lightMq.addEventListener('change', still);
    return;
  }
  intro(); vignettes(); odometers(); headingReveals(); magnets();
  document.addEventListener('visibilitychange', syncFrame);
  syncFrame();
})();
